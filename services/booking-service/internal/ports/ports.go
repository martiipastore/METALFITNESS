package ports

import (
	"context"
	"errors"
	"time"

	"github.com/GuadiViti/Arquitectura-de-Software/services/booking-service/internal/domain"
)

// ErrNoDisponible indica que una dependencia (base o members-service) no pudo
// confirmar la operación. Las validaciones de membresía fallan cerradas (ADR-005 v2).
var ErrNoDisponible = errors.New("dependencia no disponible")

// Operacion identifica una escritura idempotente (RN-15): misma clave y misma
// huella devuelven el resultado original; otra huella es un conflicto.
type Operacion struct {
	Actor  string
	Clave  string
	Tipo   string
	Huella string
}

// Reloj permite fijar el tiempo en los tests (RN-35).
type Reloj interface {
	Ahora() time.Time
}

// Members es el puerto hacia members-service (users.v1, APIs internas).
type Members interface {
	Vigencia(ctx context.Context, alumnoID string, fechas []string) (domain.Vigencia, error)
	AlumnoPorDNI(ctx context.Context, dni string) (domain.Persona, error)
	Alumnos(ctx context.Context, ids []string) (map[string]domain.Persona, error)
	Profesores(ctx context.Context, ids []string) (map[string]domain.Persona, error)
}

// Catalogo persiste actividades, horarios y clases (HU-06 a HU-08).
type Catalogo interface {
	Actividades(ctx context.Context) ([]domain.Actividad, error)
	Actividad(ctx context.Context, id string) (domain.Actividad, error)
	CrearActividad(ctx context.Context, actor string, a domain.Actividad) (domain.Actividad, error)
	// EliminarActividad bloquea la actividad y sus clases, llama a validar con
	// si tuvo alguna reserva y, si lo permite, la borra con sus horarios y clases
	// en la misma transacción, publicando cada clase como ELIMINADA (D-107).
	EliminarActividad(ctx context.Context, actor, id string, validar func(actual domain.Actividad, conHistorial bool) error) error
	// ModificarActividad bloquea la actividad y le pasa a cambiar el resumen de
	// sus clases futuras (CA-06.3, CA-06.5). Si el tope baja, deja horarios y
	// clases futuras programadas con capacidad como máximo igual al tope nuevo.
	ModificarActividad(ctx context.Context, actor, id string, cambiar func(actual domain.Actividad, futuras domain.ClasesFuturas) (domain.Actividad, error)) (domain.Actividad, error)
	Horarios(ctx context.Context, actividadID string) ([]domain.Horario, error)
	// CrearHorario rechaza con domain.ErrSuperposicionProfesor si el profesor ya
	// tiene un horario que se pisa (RN-08, CA-07.4).
	CrearHorario(ctx context.Context, actor string, h domain.Horario) (domain.Horario, error)
	// GuardarClases inserta sin duplicar por actividad e inicio (CA-07.5) y
	// devuelve cuántas creó.
	GuardarClases(ctx context.Context, actor string, clases []domain.Clase) (int, error)
	BuscarClases(ctx context.Context, f domain.FiltroClases, alumnoID string) (domain.PaginaClases, error)
	Clase(ctx context.Context, id, alumnoID string) (domain.Clase, error)
	ClasesDeProfesor(ctx context.Context, profesorID string, desde time.Time) ([]domain.Clase, error)
	ReservasDeClase(ctx context.Context, claseID string) ([]domain.Reserva, error)
	// ModificarClase bloquea la clase, aplica validar y guarda la nueva capacidad o
	// la cancelación con sus reservas (CA-08.1 a CA-08.4, RN-32).
	CambiarCapacidad(ctx context.Context, actor, id string, capacidad int, validar func(domain.Clase, domain.Actividad) error) (domain.Clase, error)
	CancelarClase(ctx context.Context, actor, id, motivo string, validar func(domain.Clase) error) (domain.Clase, error)
}

// CacheActividades guarda una copia no autoritativa del catálogo (etapa 9,
// ADR-007, D-88). encontrado=false es un miss; un error significa que la caché
// no respondió y el caso de uso lee la fuente.
type CacheActividades interface {
	Leer(ctx context.Context) (items []domain.Actividad, encontrado bool, err error)
	Guardar(ctx context.Context, items []domain.Actividad) error
	Invalidar(ctx context.Context) error
}

// CacheClases guarda copias no autoritativas de páginas de búsqueda de clases
// (corrección de búsqueda del 13/11/2026, ADR-007 v2). La copia no lleva
// ReservadaPorMi: la clave no depende del alumno. generacion identifica la
// versión vigente de la caché; una invalidación la cambia y vuelve
// inalcanzables todas las copias anteriores.
type CacheClases interface {
	LeerClases(ctx context.Context, clave string) (copia domain.PaginaClases, generacion string, encontrado bool, err error)
	GuardarClases(ctx context.Context, generacion, clave string, copia domain.PaginaClases) error
	// LeerUltimaClases devuelve la última copia guardada para la clave, de
	// cualquier generación. Solo se usa si la fuente no responde: una escritura
	// cambia la generación y deja inalcanzable la copia vigente, pero la última
	// conocida sigue siendo mejor que un error (hallazgo de la jornada, D-95).
	LeerUltimaClases(ctx context.Context, clave string) (copia domain.PaginaClases, encontrado bool, err error)
	InvalidacionClases
}

// InvalidacionClases vuelve inalcanzables las copias de búsquedas de clases. La
// usan Booking al confirmar escrituras y el indexer al aplicar una versión.
type InvalidacionClases interface {
	InvalidarClases(ctx context.Context) error
}

// IndiceClases es el modelo de lectura de búsqueda (etapa 8, ADR-014). Devuelve
// las clases sin ReservadaPorMi: ese dato del alumno sale de PostgreSQL.
type IndiceClases interface {
	Buscar(ctx context.Context, f domain.FiltroClases, now time.Time) (domain.PaginaClases, error)
}

// ReservasDelAlumno marca qué clases de una página reservó el alumno (CA-13.4).
type ReservasDelAlumno interface {
	ReservadasPor(ctx context.Context, alumnoID string, claseIDs []string) (map[string]bool, error)
}

// IndiceEscritura aplica una versión de la clase. aplicado es false cuando el
// índice ya tenía esa versión o una más nueva (reentrega o evento fuera de orden).
type IndiceEscritura interface {
	Indexar(ctx context.Context, c domain.Clase) (aplicado bool, err error)
	// EliminarClase quita la clase con versionado externo: una versión vieja no borra.
	EliminarClase(ctx context.Context, claseID string, version int64) (aplicado bool, err error)
}

// Reindexado es el lado OpenSearch de la reconstrucción con alias (ADR-014).
type Reindexado interface {
	CrearIndice(ctx context.Context, nombre string) error
	Cargar(ctx context.Context, indice string, clases []domain.Clase) error
	// Apuntar mueve el alias de lectura/escritura al índice nuevo y devuelve el anterior.
	Apuntar(ctx context.Context, nuevo string) (anterior string, err error)
	Resumen(ctx context.Context, indice string) (cantidad, sumaVersiones int64, err error)
	Eliminar(ctx context.Context, indice string) error
}

// FuenteClases lee booking_db para reconstruir el índice.
type FuenteClases interface {
	RecorrerClases(ctx context.Context, lote int, fn func([]domain.Clase) error) error
	ResumenClases(ctx context.Context) (cantidad, sumaVersiones int64, err error)
}

// Reservas persiste reservas, ingresos y cierres con sus invariantes (RN-13,
// RN-14, RN-39, RN-40, RN-21), las claves de idempotencia y el outbox.
type Reservas interface {
	// Previa devuelve el resultado guardado de una operación ya hecha con la misma
	// clave; destino debe ser un puntero al tipo de resultado.
	Previa(ctx context.Context, op Operacion, destino any) (bool, error)
	// Reservar bloquea la clase, aplica validar sobre su estado actual y verifica
	// duplicado, turno diario de Musculación y superposición en la misma transacción.
	// validadoEn es cuándo se confirmó la vigencia con members: si después llegó una
	// revocación del alumno, la reserva se rechaza (CL-19).
	Reservar(ctx context.Context, op Operacion, claseID string, validadoEn time.Time, validar func(domain.Clase) error) (domain.Reserva, bool, error)
	// Revocar registra una baja informada por members y cancela, con el mismo
	// bloqueo por alumno que Reservar, las reservas futuras confirmadas que elegir
	// devuelva (RN-04, RN-34). Una reentrega del mismo evento no tiene efecto y
	// devuelve repetido=true.
	Revocar(ctx context.Context, r domain.Revocacion, ahora time.Time, elegir func([]domain.Reserva) ([]string, error)) (canceladas int, repetido bool, err error)
	// CancelarReserva bloquea la reserva y su clase y aplica validar, que devuelve
	// sinCambios cuando ya estaba cancelada.
	CancelarReserva(ctx context.Context, op Operacion, reservaID, motivo string, validar func(domain.Reserva) (bool, error)) (domain.Reserva, bool, error)
	MisReservas(ctx context.Context, alumnoID, estado string, pagina, tamano int) (domain.PaginaReservas, error)
	// RegistrarIngreso bloquea las reservas del alumno cercanas a now, aplica
	// elegir y, si no es reingreso, la pasa a ASISTIDA con su asistencia y el
	// evento asistencia.registrada en el outbox (RN-19 a RN-21).
	RegistrarIngreso(ctx context.Context, op Operacion, alumnoID string, now time.Time, completar func([]domain.Reserva) (domain.Ingreso, error)) (domain.Ingreso, bool, error)
	// CerrarClases finaliza las clases terminadas, pasa a AUSENTE sus reservas
	// confirmadas y escribe inasistencia.registrada en el outbox (RN-38, CA-22.8).
	CerrarClases(ctx context.Context, now time.Time) (clases int, ausentes int, err error)
}
