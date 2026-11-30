import { FormEvent, useCallback, useEffect, useRef, useState } from 'react';
import { useSession } from '../../auth/session';
import { useConfirm } from '../../components/ConfirmDialog';
import { fullName, Person } from '../admin/types';
import { Actividad, DAYS, errorText, Horario, OPENING_HOURS, SATURDAY, SATURDAY_CLOSE, SUNDAY, todayPlus } from './types';

// Actividades, horarios recurrentes y generación de clases (booking.v1, HU-06 y
// HU-07). Topes, franjas de Musculación, responsable PROFESOR y superposiciones
// los valida el backend (RN-07, RN-08, CA-07.3/4/6).
const MUSCLE_SLOTS = ['08:00', '10:00', '12:00', '14:00', '16:00', '18:00', '20:00'];
const EMPTY_SCHEDULE = { dia: '1', inicio: '09:00', duracion: '60', profesor: '', capacidad: '' };

export function ActivitiesPage() {
  const { authRequest } = useSession();
  const [dialog, confirm] = useConfirm();
  const [activities, setActivities] = useState<Actividad[]>([]);
  const [selected, setSelected] = useState('');
  const [schedules, setSchedules] = useState<Horario[]>([]);
  const [teachers, setTeachers] = useState<Person[]>([]);
  const [newActivity, setNewActivity] = useState({ nombre: '', capacidad: '30' });
  const [schedule, setSchedule] = useState(EMPTY_SCHEDULE);
  const [period, setPeriod] = useState({ desde: todayPlus(), hasta: todayPlus(13) });
  const [message, setMessage] = useState('');
  const [busy, setBusy] = useState(false);
  const schedulesRef = useRef<HTMLElement>(null);

  const current = activities.find((a) => a.id === selected);

  const loadActivities = useCallback(async () => {
    try {
      const res = await authRequest<{ items: Actividad[] }>('/api/v1/activities');
      setActivities(res.data.items);
      setSelected((prev) => prev || res.data.items[0]?.id || '');
    } catch (error) {
      setMessage(errorText(error, 'No se pudieron cargar las actividades.'));
    }
  }, [authRequest]);

  const loadSchedules = useCallback(async () => {
    if (!selected) return;
    try {
      const res = await authRequest<{ items: Horario[] }>(`/api/v1/activities/${selected}/schedules`);
      setSchedules(res.data.items);
    } catch (error) {
      setMessage(errorText(error, 'No se pudieron cargar los horarios.'));
    }
  }, [authRequest, selected]);

  useEffect(() => {
    void loadActivities();
    authRequest<{ items: Person[] }>('/api/v1/users?rol=PROFESOR&estado=ACTIVO&tamano=100')
      .then((res) => setTeachers(res.data.items))
      .catch(() => setTeachers([]));
  }, [authRequest, loadActivities]);

  useEffect(() => {
    void loadSchedules();
  }, [loadSchedules]);

  useEffect(() => {
    if (current) {
      setSchedule((s) => ({ ...s, inicio: current.musculacion ? '08:00' : s.inicio, duracion: current.musculacion ? '120' : s.duracion, capacidad: String(current.capacidad_maxima) }));
    }
  }, [current]);

  async function run(action: () => Promise<unknown>, done: string) {
    setBusy(true);
    setMessage('');
    try {
      await action();
      setMessage(done);
    } catch (error) {
      setMessage(errorText(error, 'No se pudo completar la operación.'));
    } finally {
      // También tras un error: si el horario se creó y falló la generación, se ve.
      await loadActivities();
      await loadSchedules();
      setBusy(false);
    }
  }

  const send = (path: string, method: string, body: object) =>
    authRequest(path, { method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });

  // La actividad nueva queda elegida y se baja a sus horarios: sin horario no
  // hay clases que el alumno pueda ver.
  async function createActivity(event: FormEvent) {
    event.preventDefault();
    setBusy(true);
    setMessage('');
    try {
      const res = await authRequest<Actividad>('/api/v1/activities', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ nombre: newActivity.nombre, capacidad_maxima: Number(newActivity.capacidad) }),
      });
      setNewActivity({ nombre: '', capacidad: '30' });
      await loadActivities();
      setSelected(res.data.id);
      setMessage(`Actividad ${res.data.nombre} creada. Ahora agregale un horario: sus clases se generan solas.`);
      window.setTimeout(() => schedulesRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' }), 50);
    } catch (error) {
      setMessage(errorText(error, 'No se pudo crear la actividad.'));
    } finally {
      setBusy(false);
    }
  }

  function selectActivity(id: string) {
    setSelected(id);
    window.setTimeout(() => schedulesRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' }), 50);
  }

  function toggle(a: Actividad) {
    void run(() => send(`/api/v1/activities/${a.id}`, 'PUT', { activa: !a.activa }), a.activa ? 'Actividad inactivada.' : 'Actividad activada.');
  }

  async function changeMax(a: Actividad) {
    const value = await confirm({
      title: `Tope por clase de ${a.nombre}`,
      message: `Es el máximo de personas que puede tener cada clase de ${a.nombre} (hasta ${a.musculacion ? 50 : 30}). Si lo bajás, sus horarios y clases futuras quedan con ese cupo como máximo; no puede ser menor que las reservas que ya tiene una clase (CA-06.5).`,
      confirmLabel: 'Guardar tope',
      input: { label: 'Tope por clase', type: 'number', initial: String(a.capacidad_maxima), min: 1, max: a.musculacion ? 50 : 30 },
    });
    if (value === null) return;
    void run(() => send(`/api/v1/activities/${a.id}`, 'PUT', { capacidad_maxima: Number(value) }), 'Tope actualizado. Las clases futuras ya muestran el cupo nuevo.');
  }

  // Borrar (CA-06.6, D-107): solo una actividad sin reservas ni asistencias, por
  // ejemplo creada por error. Con historial el backend responde
  // ACTIVIDAD_CON_HISTORIAL y se muestra su mensaje: hay que inactivarla.
  async function remove(a: Actividad) {
    const ok = await confirm({
      title: `Eliminar ${a.nombre}`,
      message: `Se borran la actividad, sus horarios y sus clases. Solo se puede si nunca tuvo reservas ni asistencias; si las tuvo, inactivala. No se puede deshacer.`,
      confirmLabel: 'Eliminar',
      danger: true,
    });
    if (ok === null) return;
    void run(async () => {
      await authRequest(`/api/v1/activities/${a.id}`, { method: 'DELETE' });
      setSelected((prev) => (prev === a.id ? '' : prev));
    }, `Actividad ${a.nombre} eliminada.`);
  }

  // Crear el horario y generar sus clases del período elegido abajo en un solo
  // paso: es lo que hace que el alumno las vea. Regenerar no duplica (CA-07.5).
  function createSchedule(event: FormEvent) {
    event.preventDefault();
    void run(async () => {
      await send(`/api/v1/activities/${selected}/schedules`, 'POST', {
        dia_semana: Number(schedule.dia),
        inicio: schedule.inicio,
        duracion_minutos: Number(schedule.duracion),
        profesor_id: schedule.profesor,
        capacidad: Number(schedule.capacidad),
      });
      const res = await authRequest<{ creadas: number }>('/api/v1/classes/generate', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(period),
      });
      return res.data.creadas;
    }, `Horario creado. Sus clases se generaron hasta el ${period.hasta} y los alumnos ya pueden verlas y reservarlas.`);
  }

  async function generate(event: FormEvent) {
    event.preventDefault();
    setBusy(true);
    setMessage('');
    try {
      const res = await authRequest<{ creadas: number }>('/api/v1/classes/generate', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(period),
      });
      setMessage(`Se generaron ${res.data.creadas} clases nuevas; las existentes no se duplican.`);
    } catch (error) {
      setMessage(errorText(error, 'No se pudieron generar las clases.'));
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="page admin-page">
      {dialog}
      <header className="admin-page-heading">
        <div>
          <p className="admin-eyebrow">Programación del gimnasio</p>
          <h1>Actividades y horarios</h1>
          <p>Configurá capacidades, profesores y franjas horarias antes de generar las clases.</p>
        </div>
        <span className="admin-page-index" aria-hidden="true">02</span>
      </header>
      {message && <p role="status">{message}</p>}

      <table className="data-table">
        <thead>
          <tr><th>Actividad</th><th>Tope por clase</th><th>Puntos por asistencia</th><th>Estado</th><th /></tr>
        </thead>
        <tbody>
          {activities.map((a) => (
            <tr key={a.id} aria-selected={a.id === selected}>
              <td><button type="button" className="link" onClick={() => selectActivity(a.id)}>{a.nombre}</button>{a.id === selected && <span className="muted"> · elegida</span>}</td>
              <td>{a.capacidad_maxima}</td>
              <td>{a.puntos_asistencia}</td>
              <td>{a.activa ? 'Activa' : 'Inactiva'}</td>
              <td>
                <button type="button" disabled={busy} onClick={() => selectActivity(a.id)}>Horarios</button>{' '}
                <button type="button" disabled={busy} onClick={() => void changeMax(a)}>Tope</button>{' '}
                <button type="button" disabled={busy} onClick={() => toggle(a)}>{a.activa ? 'Inactivar' : 'Activar'}</button>
                {!a.musculacion && <>{' '}<button type="button" className="button-danger" disabled={busy} onClick={() => void remove(a)}>Eliminar</button></>}
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      <form className="inline-form admin-toolbar-panel" onSubmit={createActivity}>
        <label>Nueva actividad <input value={newActivity.nombre} onChange={(e) => setNewActivity({ ...newActivity, nombre: e.target.value })} maxLength={60} required /></label>
        <label>Tope por clase <input type="number" min={1} max={30} value={newActivity.capacidad} onChange={(e) => setNewActivity({ ...newActivity, capacidad: e.target.value })} required /></label>
        <button type="submit" disabled={busy}>Crear</button>
      </form>

      {current && (
        <section className="admin-section" ref={schedulesRef}>
          <div className="admin-section-heading">
            <span aria-hidden="true">03</span>
            <div><p>Actividad seleccionada</p><h2>Horarios de {current.nombre}</h2></div>
          </div>
          <p className="muted">Al agregar un horario se generan sus clases desde el {period.desde} hasta el {period.hasta} (período de la sección 04). Para ponerle horario a otra actividad, tocá «Horarios» en la tabla. {OPENING_HOURS}</p>
          {schedules.length === 0 ? (
            <p>Sin horarios.</p>
          ) : (
            <table className="data-table">
              <thead><tr><th>Día</th><th>Horario</th><th>Profesor</th><th>Capacidad</th></tr></thead>
              <tbody>
                {schedules.map((h) => (
                  <tr key={h.id}><td>{DAYS[h.dia_semana]}</td><td>{h.inicio}–{h.fin}</td><td>{h.profesor.nombre}</td><td>{h.capacidad}</td></tr>
                ))}
              </tbody>
            </table>
          )}
          <form className="inline-form" onSubmit={createSchedule}>
            <label>Día
              <select value={schedule.dia} onChange={(e) => setSchedule({ ...schedule, dia: e.target.value })}>
                {DAYS.slice(1, SUNDAY).map((d, i) => <option key={d} value={i + 1}>{d === 'Sábado' ? `Sábado (hasta las ${SATURDAY_CLOSE})` : d}</option>)}
              </select>
            </label>
            <label>Inicio
              {current.musculacion ? (
                <select value={schedule.inicio} onChange={(e) => setSchedule({ ...schedule, inicio: e.target.value })}>
                  {MUSCLE_SLOTS.filter((s) => Number(schedule.dia) !== SATURDAY || s < '13:00').map((s) => <option key={s} value={s}>{s}</option>)}
                </select>
              ) : (
                <input type="time" value={schedule.inicio} onChange={(e) => setSchedule({ ...schedule, inicio: e.target.value })} required />
              )}
            </label>
            {!current.musculacion && (
              <label>Duración (min) <input type="number" min={15} max={240} value={schedule.duracion} onChange={(e) => setSchedule({ ...schedule, duracion: e.target.value })} required /></label>
            )}
            <label>Profesor
              <select value={schedule.profesor} onChange={(e) => setSchedule({ ...schedule, profesor: e.target.value })} required>
                <option value="">Elegir…</option>
                {teachers.map((t) => <option key={t.id} value={t.id}>{fullName(t)}</option>)}
              </select>
            </label>
            <label>Capacidad <input type="number" min={1} max={current.capacidad_maxima} value={schedule.capacidad} onChange={(e) => setSchedule({ ...schedule, capacidad: e.target.value })} required /></label>
            <button type="submit" disabled={busy || !current.activa}>Agregar horario</button>
          </form>
        </section>
      )}

      <section className="admin-section">
        <div className="admin-section-heading">
          <span aria-hidden="true">04</span>
          <div><p>Período</p><h2>Generar clases</h2></div>
        </div>
        <form className="inline-form" onSubmit={generate}>
          <label>Desde <input type="date" value={period.desde} onChange={(e) => setPeriod({ ...period, desde: e.target.value })} required /></label>
          <label>Hasta <input type="date" value={period.hasta} onChange={(e) => setPeriod({ ...period, hasta: e.target.value })} required /></label>
          <button type="submit" disabled={busy}>Generar</button>
        </form>
        <p className="muted">Se generan las clases futuras de todas las actividades activas; regenerar un período no duplica clases. Usalo para extender el período: al agregar un horario sus clases ya se generan solas.</p>
      </section>
    </main>
  );
}
