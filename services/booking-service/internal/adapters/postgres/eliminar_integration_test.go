// CA-06.6 y D-107 con PostgreSQL real: una actividad sin reservas se borra con
// sus horarios y clases, y cada clase queda en el outbox como ELIMINADA para el
// índice. Con historial o si es Musculación, se rechaza sin cambios.
package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/GuadiViti/Arquitectura-de-Software/services/booking-service/internal/domain"
)

func TestCA06_6EliminarActividad(t *testing.T) {
	db := nuevaBase(t)
	ctx := context.Background()
	admin, profesor := uuidN(1), uuidN(970)
	validar := func(a domain.Actividad, conHistorial bool) error { return a.PuedeEliminarse(conHistorial) }
	contar := func(q string, args ...any) int {
		t.Helper()
		var n int
		require.NoError(t, db.pool.QueryRow(ctx, q, args...).Scan(&n))
		return n
	}
	nueva := func(nombre string) (domain.Actividad, domain.Clase) {
		t.Helper()
		a, err := db.CrearActividad(ctx, admin, domain.Actividad{Nombre: nombre, CapacidadMaxima: 20, Activa: true})
		require.NoError(t, err)
		_, err = db.CrearHorario(ctx, admin, domain.Horario{ActividadID: a.ID, DiaSemana: 2, InicioMinutos: 8 * 60, DuracionMinutos: 60, ProfesorID: profesor, ProfesorNombre: "P", Capacidad: 20})
		require.NoError(t, err)
		return a, clase(t, db, a, profesor, time.Now().Add(96*time.Hour).Truncate(time.Minute), 60, 20)
	}

	t.Run("sin_reservas_se_borra_y_avisa_al_indice", func(t *testing.T) {
		a, c := nueva("Borrable")
		require.NoError(t, db.EliminarActividad(ctx, admin, a.ID, validar))
		require.Zero(t, contar(`SELECT count(*) FROM actividades WHERE id=$1`, a.ID))
		require.Zero(t, contar(`SELECT count(*) FROM horarios WHERE actividad_id=$1`, a.ID))
		require.Zero(t, contar(`SELECT count(*) FROM clases WHERE actividad_id=$1`, a.ID))
		var estado string
		var version int64
		require.NoError(t, db.pool.QueryRow(ctx, `SELECT data->>'estado', (data->>'version')::bigint FROM outbox
			WHERE event_type='clase.actualizada' AND agregado_id=$1 ORDER BY occurred_at DESC LIMIT 1`, c.ID).Scan(&estado, &version))
		require.Equal(t, domain.ClaseEliminada, estado)
		require.Greater(t, version, c.Version, "versión nueva: el índice no la descarta por vieja")
		require.Equal(t, 1, contar(`SELECT count(*) FROM auditoria WHERE accion='ELIMINAR' AND entidad_id=$1`, a.ID))
	})

	t.Run("con_reservas_se_rechaza_sin_cambios", func(t *testing.T) {
		a, c := nueva("Con historial")
		_, _, err := reservar(db, uuidN(971), "eliminar-reserva", c.ID)
		require.NoError(t, err)
		require.ErrorIs(t, db.EliminarActividad(ctx, admin, a.ID, validar), domain.ErrActividadConHistorial)
		require.Equal(t, 1, contar(`SELECT count(*) FROM actividades WHERE id=$1`, a.ID))
		require.Equal(t, 1, contar(`SELECT count(*) FROM clases WHERE id=$1`, c.ID))
	})

	t.Run("musculacion_no_se_borra", func(t *testing.T) {
		m := actividadPorNombre(t, db, "Musculación")
		require.ErrorIs(t, db.EliminarActividad(ctx, admin, m.ID, validar), domain.ErrTransicionInvalida)
		require.Equal(t, 1, contar(`SELECT count(*) FROM actividades WHERE id=$1`, m.ID))
	})

	t.Run("inexistente", func(t *testing.T) {
		require.ErrorIs(t, db.EliminarActividad(ctx, admin, uuidN(979), validar), domain.ErrNoEncontrado)
	})
}
