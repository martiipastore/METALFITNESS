import { PointerEvent, useEffect, useState } from 'react';
import { request } from '../api/client';
import { HeroBarbell } from '../components/HeroBarbell';

// D-106: la portada muestra las actividades activas que carga el administrador
// (GET /api/v1/activities/public, sin login). Las de siempre conservan su
// frase; las nuevas llevan una genérica. Si la consulta falla, queda esta lista.
const details: Record<string, string> = {
  musculacion: 'Fuerza, técnica y progreso con turnos organizados.',
  funcional: 'Entrenamiento dinámico para moverte mejor cada día.',
  gap: 'Trabajo localizado con intensidad y control.',
  'strong nation': 'Música, potencia y movimientos sincronizados.',
  zumba: 'Energía grupal para entrenar disfrutando.',
};
const GENERIC_DETAIL = 'Consultá horarios y cupos al ingresar.';
const FALLBACK = ['Musculación', 'Funcional', 'GAP', 'Strong Nation', 'Zumba'];
const NUMBER_WORDS = ['', 'Una', 'Dos', 'Tres', 'Cuatro', 'Cinco', 'Seis', 'Siete', 'Ocho', 'Nueve', 'Diez', 'Once', 'Doce'];

const key = (name: string) => name.normalize('NFD').replace(/[̀-ͯ]/g, '').trim().toLowerCase();

function toActivities(names: string[]) {
  return names.map((name, i) => ({
    code: String(i + 1).padStart(2, '0'),
    name,
    detail: details[key(name)] ?? GENERIC_DETAIL,
  }));
}

// «Cinco formas de», «Una forma de», «15 formas de».
function formsTitle(n: number) {
  return `${NUMBER_WORDS[n] ?? n} ${n === 1 ? 'forma' : 'formas'} de`;
}

// Firma visual §3.3, momento 3: la tarjeta se inclina levemente hacia el cursor.
// Solo actualiza dos variables CSS que alimentan un transform; sin efecto con
// movimiento reducido o con entrada táctil.
function tilt(event: PointerEvent<HTMLAnchorElement>) {
  if (event.pointerType !== 'mouse' || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
  const box = event.currentTarget.getBoundingClientRect();
  const x = (event.clientX - box.left) / box.width - 0.5;
  const y = (event.clientY - box.top) / box.height - 0.5;
  event.currentTarget.style.setProperty('--tilt-x', `${(-y * 6).toFixed(2)}deg`);
  event.currentTarget.style.setProperty('--tilt-y', `${(x * 5).toFixed(2)}deg`);
}

function resetTilt(event: PointerEvent<HTMLAnchorElement>) {
  event.currentTarget.style.removeProperty('--tilt-x');
  event.currentTarget.style.removeProperty('--tilt-y');
}

export function PublicHomePage() {
  const [activities, setActivities] = useState(() => toActivities(FALLBACK));

  useEffect(() => {
    let active = true;
    request<{ items: { nombre: string }[] }>('/api/v1/activities/public')
      .then(({ data }) => {
        const names = (data?.items ?? []).map((item) => item.nombre).filter(Boolean);
        if (active && names.length > 0) setActivities(toActivities(names));
      })
      .catch(() => { /* sin conexión: queda la lista de siempre */ });
    return () => { active = false; };
  }, []);

  useEffect(() => {
    document.documentElement.classList.add('motion-ready');
    const elements = document.querySelectorAll<HTMLElement>('[data-reveal]');
    if (!('IntersectionObserver' in window)) {
      elements.forEach((element) => element.classList.add('is-visible'));
      return () => document.documentElement.classList.remove('motion-ready');
    }

    const observer = new IntersectionObserver((entries) => {
      entries.forEach((entry) => {
        if (!entry.isIntersecting) return;
        entry.target.classList.add('is-visible');
        observer.unobserve(entry.target);
      });
    }, { threshold: 0.18 });

    elements.forEach((element) => observer.observe(element));
    return () => {
      observer.disconnect();
      document.documentElement.classList.remove('motion-ready');
    };
  }, []);

  return (
    <main className="public-home">
      <section className="hero" aria-labelledby="hero-title">
        <div className="hero-copy">
          <h1 id="hero-title">
            <span>Construí</span>
            <span>tu fuerza.</span>
            <em>Superate.</em>
          </h1>
          <p className="hero-lead">Un gimnasio donde cada reserva, cada entrenamiento y cada punto muestran tu progreso.</p>
          <div className="hero-actions">
            <a className="button button-primary" href="#/login">Ingresar al gimnasio <span aria-hidden="true">↗</span></a>
            <a className="button button-quiet" href="#actividades">Conocer actividades</a>
          </div>
          <dl className="hero-facts" aria-label="Características de Metal Fitness">
            <div><dt>{activities.length}</dt><dd>{activities.length === 1 ? 'actividad' : 'actividades'}</dd></div>
            <div><dt>1</dt><dd>equipo</dd></div>
            <div><dt>∞</dt><dd>progreso</dd></div>
          </dl>
        </div>

        <HeroBarbell />
      </section>

      <div className="ticker" aria-hidden="true">
        <div>
          <strong>FUERZA</strong><span>◆</span>
          <strong>CONSTANCIA</strong><span>◆</span>
          <strong>COMUNIDAD</strong><span>◆</span>
          <strong>MOVIMIENTO</strong>
        </div>
      </div>

      <section className="public-section activities-section reveal-section" id="actividades" aria-labelledby="activities-title" data-reveal>
        <header className="section-heading">
          <p className="eyebrow">Entrená a tu manera</p>
          <h2 id="activities-title">{formsTitle(activities.length)}<br /><em>superarte.</em></h2>
        </header>
        <ol className="activity-list">
          {activities.map((activity) => (
            <li key={activity.code}>
              <a className="activity-link" href="#/login" aria-label={`Ingresar para consultar ${activity.name}`} onPointerMove={tilt} onPointerLeave={resetTilt}>
                <span className="activity-code">{activity.code}</span>
                <h3>{activity.name}</h3>
                <p>{activity.detail}</p>
                <span className="activity-arrow" aria-hidden="true">↗</span>
              </a>
            </li>
          ))}
        </ol>
      </section>

      <section className="public-section progress-section reveal-section reveal-section-reverse" aria-labelledby="progress-title" data-reveal>
        <div className="progress-graphic" aria-hidden="true">
          <span className="progress-line" />
          <span className="progress-number">500</span>
          <span className="progress-unit">puntos por asistencia</span>
        </div>
        <div className="progress-copy">
          <p className="eyebrow">Tu recorrido, conectado</p>
          <h2 id="progress-title">Reservá. Entrená.<br /><em>Volvé más fuerte.</em></h2>
          <p>Consultá tus clases, membresía, planes y puntos desde un mismo lugar. Tu actividad queda organizada para que vos te concentres en entrenar.</p>
          <a className="text-link" href="#/login">Ver mi cuenta <span aria-hidden="true">→</span></a>
        </div>
      </section>

      <section className="public-section club-section reveal-section" aria-labelledby="club-title" data-reveal>
        <div>
          <p className="eyebrow eyebrow-dark">Club de Beneficios</p>
          <h2 id="club-title">Tu constancia<br />también suma.</h2>
        </div>
        <div className="club-public-copy">
          <p>Acumulá puntos con tus asistencias y consultá todos tus movimientos. Tus puntos permanecen en tu cuenta aunque no tengas una membresía activa.</p>
          <a className="button button-dark" href="#/login">Consultar mis puntos</a>
        </div>
      </section>

      <footer className="public-footer">
        <div className="footer-brand"><strong>METAL</strong><strong>FITNESS</strong></div>
        <p>Entrenamiento, constancia y comunidad.</p>
        <a href="#/estado">Estado del sistema</a>
      </footer>
    </main>
  );
}
