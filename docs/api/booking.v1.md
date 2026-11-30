# API de clases y reservas — v1

Servicio: booking-service (Hexagonal + CQRS de lectura). Base: `<gateway>/api/v1`.
Historias: HU-06 a HU-08, HU-13 a HU-16, HU-21, HU-22 y HU-35. Reglas: RN-07 a RN-21,
RN-32, RN-38 a RN-40 y D-35 a D-39. Convenciones comunes en [README.md](README.md).
Implementado en la etapa 4 de la entrega final
([ETAPA_4_BOOKING.md](../entrega-final/ETAPA_4_BOOKING.md)); se activa con
`BOOKING_ENABLED=true`.

**Búsqueda en OpenSearch (etapa 8, ADR-014, D-87).** Con `BOOKING_SEARCH_ENABLED=true`,
`GET /classes` lee el índice `clases-read` con los mismos parámetros, filtros, orden y
formato de respuesta. Cambian tres cosas:

- `pagina × tamano` no puede superar 10.000: si lo supera responde `400 VALIDACION`.
- Si OpenSearch no responde, la búsqueda devuelve `503 DEPENDENCIA_NO_DISPONIBLE`, sin
  respaldo en PostgreSQL, salvo que haya una copia de esa búsqueda en la caché
  (ADR-007 v2). El detalle de clase, las reservas y los ingresos siguen.
- El listado puede mostrar un cambio con un atraso de alrededor de 1 s. Reservar valida
  siempre contra PostgreSQL. `reservada_por_mi` también sale de PostgreSQL; si la base no
  responde, la búsqueda sigue y lo informa con `marcas_disponibles: false`.

Ver [ETAPA_8_BUSQUEDA.md](../entrega-final/ETAPA_8_BUSQUEDA.md).

## Actividades y horarios

| Método y ruta | Quién | Qué hace |
|---|---|---|
| GET /activities | Cualquier rol | Catálogo: 5 actividades iniciales (CA-06.1) |
| GET /activities/public | Sin login (portada, D-106) | Solo los nombres de las actividades activas, en el orden del catálogo: `{"items":[{"nombre":"Musculación"}, …]}`. Sin id, cupos ni datos personales; no admite parámetros (`400 VALIDACION`) |
| POST /activities | ADMINISTRADOR | Alta de actividad: `nombre` único, `capacidad_maxima` 1 a 30 (RN-08) |
| PUT /activities/{id} | ADMINISTRADOR | Cambia `nombre`, `capacidad_maxima` (tope 50 Musculación / 30 resto, CA-06.2) o `activa`; no inactiva con clases futuras reservadas (CA-06.3) |
| DELETE /activities/{id} | ADMINISTRADOR | Borra una actividad que nunca tuvo reservas ni asistencias, con sus horarios y clases; responde `204`. Cada clase se publica como `clase.actualizada` con estado `ELIMINADA` y sale de la búsqueda. Musculación no se borra (`409 TRANSICION_INVALIDA`) (CA-06.6, D-107) |
| GET /activities/{id}/schedules | ADMINISTRADOR | Horarios recurrentes |
| POST /activities/{id}/schedules | ADMINISTRADOR | Horario: `dia_semana` (1–7), `inicio` (HH:MM), `duracion_minutos`, `profesor_id`, `capacidad`. Musculación solo en sus 7 franjas (CA-07.3); responsable PROFESOR activo y sin superposición (CA-07.4, CA-07.6) |
| POST /classes/generate | ADMINISTRADOR | Genera las clases futuras de todas las actividades activas entre `desde` y `hasta` (fechas, hasta 62 días); responde `{"creadas": n}`; regenerar no duplica (CA-07.5) |

Los puntos por asistencia son fijos en 500 y no se configuran por actividad (RN-20, CA-06.4).

`Actividad`: `{"id","nombre","capacidad_maxima","musculacion","activa","puntos_asistencia":500}`.
`Horario`: `{"id","actividad_id","dia_semana","inicio":"19:00","fin":"20:00","duracion_minutos","profesor":{"id","nombre"},"capacidad"}`.
En Musculación la duración es siempre 120 minutos y se puede omitir. El responsable se
confirma con members-service (`/internal/v1/profesores`): debe ser un PROFESOR activo.

| HTTP | `code` | Cuándo |
|---|---|---|
| 400 | `VALIDACION` | Capacidad fuera de tope, franja de Musculación inválida o responsable que no es un PROFESOR activo |
| 409 | `SUPERPOSICION_PROFESOR` | El profesor ya es responsable de una clase superpuesta (RN-08, CA-07.4) |
| 409 | `ACTIVIDAD_CON_HISTORIAL` | Eliminar una actividad que ya tuvo reservas o asistencias: hay que inactivarla (CA-06.6, D-107) |
| 409 | `TOPE_MENOR_A_RESERVAS` | El tope nuevo de la actividad es menor que las reservas de una clase futura (CA-06.5, D-105) |
| 422 | `GIMNASIO_CERRADO` | El horario cae en domingo o un sábado termina después de las 14:00 (S-02, CA-07.1b, D-104) |
| 409 | `TRANSICION_INVALIDA` | Inactivar una actividad con clases futuras reservadas (CA-06.3) |

## Clases

| Método y ruta | Quién | Qué hace |
|---|---|---|
| GET /classes | ALUMNO, PROFESOR, ADMINISTRADOR | Búsqueda (HU-13): `q` (texto parcial, hasta 60 caracteres y 5 palabras), `fecha_desde` y `fecha_hasta` inclusivas (por defecto hoy y 14 días más, hasta 62), `actividad_id`, `franja` (hora de inicio `HH:MM`), `solo_disponibles`, paginación; orden por `inicio` ascendente e `id` como desempate (ADR-014) |
| GET /classes/{id} | ALUMNO, PROFESOR, ADMINISTRADOR | `{"clase": Clase}`; para ADMINISTRADOR y el profesor responsable agrega `reservas` no canceladas: `{id, alumno_id, alumno_nombre, estado, creada_en, ingreso_en}` (CA-21.1, CA-35.1/2). Si members no responde, `alumno_nombre` es `null` (D-22) |
| GET /classes/mine | PROFESOR | Mis clases con ocupación (HU-21) |
| PUT /classes/{id}/capacity | ADMINISTRADOR | `capacidad` ≥ ocupación y ≤ tope; solo PROGRAMADA (CA-08.1/2/4) |
| POST /classes/{id}/cancel | ADMINISTRADOR | `motivo`; cancela la clase y sus reservas activas (CA-08.3, RN-32) |

**Texto parcial y caché (ADR-007 v2, D-95).** Con `q`, cada palabra, sin distinguir
mayúsculas ni tildes, debe ser el comienzo de alguna palabra del nombre de la actividad o
del profesor: `q=zum` encuentra Zumba y `q=str gom` encuentra Strong Nation con Lucía Gómez.
Además de `items`, `total`, `pagina` y `tamano`, la respuesta agrega tres campos
compatibles con la versión anterior:

| Campo | Significado |
|---|---|
| `consultado_en` | Cuándo se consultó la fuente (RFC 3339 UTC). En una copia guardada, su antigüedad |
| `origen` | `fuente`, `cache` (copia de menos de 30 s) o `cache_vencida` (copia vieja servida porque la fuente no responde) |
| `marcas_disponibles` | `false` si no se pudo confirmar `reservada_por_mi` (PostgreSQL no responde): las marcas salen en `false` y no deben leerse como «no reservada» |

La cabecera `X-Cache` repite el origen: `MISS`, `HIT` o `STALE`.

`Clase` en listados:

```json
{"id":"…","actividad":{"id":"…","nombre":"Funcional"},"inicio":"2026-11-10T12:00:00Z","fin":"2026-11-10T13:00:00Z","franja":null,"profesor":{"id":"…","nombre":"Lucía Gómez"},"capacidad":30,"ocupacion":21,"disponibles":9,"estado":"PROGRAMADA","reservable":true,"reservada_por_mi":false}
```

El frontend muestra `21/30 ocupados - 9 disponibles` (CA-13.1). `reservable` es falso si
la clase está completa, cancelada o ya iniciada (CA-13.2/3); `reservada_por_mi` marca
"ya reservada" (CA-13.4). La ocupación del listado puede estar levemente atrasada
(CQRS, L-03): la reserva siempre se valida contra PostgreSQL. `ocupacion` cuenta las
reservas que tomaron cupo; antes del inicio coincide con las CONFIRMADA (RN-11) y una
asistencia o ausencia posterior no libera el lugar. `estado` se deriva del reloj: una
clase con inicio ≤ ahora figura EN_CURSO aunque el cierre automático no haya corrido.

## Reservas

| Método y ruta | Quién | Qué hace |
|---|---|---|
| POST /bookings | ALUMNO | Reserva `{"clase_id":"…"}` con `Idempotency-Key` obligatoria (HU-14); 201 `{"reserva": Reserva, "clase": Clase}` con la ocupación actualizada (CU-01 paso 7) |
| GET /bookings/me | ALUMNO | Futuras y historial; filtro `estado`; paginación (HU-16) |
| POST /bookings/{id}/cancel | ALUMNO (propia) o ADMINISTRADOR | Cancela con `Idempotency-Key`; hasta 1 hora antes (HU-15, D-02, D-15) |

`Reserva`:

```json
{"id":"…","clase":{"id":"…","actividad":"Funcional","inicio":"2026-11-10T12:00:00Z","fin":"2026-11-10T13:00:00Z"},"estado":"CONFIRMADA","creada_en":"…","ingreso_en":null,"cancelada_en":null,"motivo_cancelacion":null}
```

Errores de reservar y cancelar (catálogo de ARCHITECTURE §12.1):

| HTTP | `code` | Regla |
|---|---|---|
| 422 | `MEMBRESIA_NO_VIGENTE` | Sin membresía vigente hoy o en la fecha de la clase (CA-14.2/3) |
| 422 | `USUARIO_INACTIVO` | El alumno está dado de baja (RN-12 a) |
| 403 | `SIN_PERMISO` | Cancelar la reserva de otro alumno (CA-15.4) o reservar con otro rol (D-15) |
| 409 | `TRANSICION_INVALIDA` | Cancelar una reserva ASISTIDA o AUSENTE (CU-02 3c) |
| 422 | `CLASE_NO_FUTURA` / `CLASE_CANCELADA` | CA-14.4 |
| 409 | `SIN_CUPO` | CA-14.5, CA-14.8 |
| 409 | `RESERVA_DUPLICADA` | CA-14.6 |
| 409 | `TURNO_MUSCULACION_DIARIO` | CA-14.9 (D-17) |
| 409 | `SUPERPOSICION_RESERVA` | CA-14.11 (D-18) |
| 422 | `PLAZO_CANCELACION_VENCIDO` | CA-15.3 |
| 200 | — | Cancelar una reserva ya cancelada informa `estado: CANCELADA` sin cambios (CA-15.2) |
| 503 | `DEPENDENCIA_NO_DISPONIBLE` | Members no confirma la membresía: falla cerrada, no se reserva (ADR-005 v2) |

### Cupos en vivo (D-103, ADR-023)

`GET /classes/stream`, cualquier rol autenticado, sin parámetros. Responde
`text/event-stream` y mantiene la conexión abierta:

```text
retry: 3000
: conectado

event: ocupacion
data: {"clase_id":"…","ocupacion":12,"capacidad":20,"estado":"PROGRAMADA","version":57}

: latido
```

- Un evento `ocupacion` por cada cambio de una clase (reserva, cancelación, cupos, cancelación de la clase, bajas, cierre). Sin datos de personas. `version` crece por clase: el cliente ignora un evento con versión menor o igual a la que ya tiene.
- Un comentario `: latido` cada 15 s mantiene viva la conexión.
- A los 10 minutos el servidor envía `event: fin` y cierra; el cliente se reconecta.
- Con 500 conexiones abiertas en la instancia responde `503 DEPENDENCIA_NO_DISPONIBLE` con `Retry-After: 30`.
- Requiere `BOOKING_MESSAGING_ENABLED`. El navegador no puede usar `EventSource` porque necesita enviar el JWT: usa `fetch` y lee el cuerpo.
- El stream solo informa; reservar sigue validando el cupo en PostgreSQL.

### Agenda de un profesor (interno, D-99)

`GET /internal/v1/profesores/{id}/agenda` con `X-Internal-Service-Key`, sin identidad de
usuario: `{"clases_programadas": n}`, las clases futuras PROGRAMADA del profesor. La usa
members antes de darlo de baja (CA-02.3). El gateway no expone rutas `internal`.

La generación de clases (`POST /classes/generate`) saltea los horarios cuyo profesor ya
no está activo en members; si members no responde, la generación falla con 503.

### Bajas que llegan desde Members (D-98)

Booking consume `membresia.cancelada` (cola `booking.membresia-cancelada`) y
`usuario.desactivado` (cola `booking.usuario-desactivado`), con `BOOKING_MESSAGING_ENABLED`.
No hay endpoint nuevo: el efecto se ve en las reservas.

| Evento | Efecto en las reservas futuras CONFIRMADA del alumno | `motivo_cancelacion` |
|---|---|---|
| `membresia.cancelada` | Pasan a CANCELADA las que ya no cubre otra membresía vigente, según members consultado sin caché (RN-04, CA-05.1, CL-12) | `membresía cancelada` |
| `usuario.desactivado` con rol ALUMNO | Pasan a CANCELADA todas (RN-34, CA-01.3) | `alumno dado de baja` |

Cada cancelación libera el cupo una vez y no tiene plazo de 1 hora: lo hace el sistema,
no el alumno. Una reentrega del mismo evento no tiene efecto. Una reserva que validó la
membresía con members antes de que llegara la baja se rechaza con `MEMBRESIA_NO_VIGENTE`
o `USUARIO_INACTIVO` aunque members la hubiera confirmado (CL-19); si el alumno tiene
otra membresía vigente, puede reintentar enseguida.

## Ingreso por DNI (HU-22, D-36 a D-39)

`POST /check-ins` con `{"dni":"40123456"}` y `Idempotency-Key`, desde la pantalla de
recepción. Lo usa el ADMINISTRADOR (D-82); no hay credencial de terminal ni rol propio.

| Resultado | HTTP | Cuerpo |
|---|---|---|
| Ingreso válido en la ventana de una reserva (D-37) | 201 | `{"resultado":"VERDE","mensaje":"Bienvenido","nombre":"Martina Pastore","membresia":{"estado":"VIGENTE","vence":"2026-12-09"},"clase":{"id","actividad","inicio","fin"},"reserva_id":"…","puntos":500}`; la reserva pasa a ASISTIDA y se escribe `asistencia.registrada` en el outbox |
| Reingreso a una clase ya asistida (D-38) | 200 | Igual, con `"mensaje":"Bienvenido de nuevo"` y `"puntos":0` |
| Sin membresía vigente hoy (vencida, cancelada o inexistente) | 422 `MEMBRESIA_NO_VIGENTE` | Problema con `"resultado":"ROJO"` y `nombre` (D-36) |
| Sin reserva con ventana abierta (D-39) | 422 `SIN_RESERVA_PARA_HORARIO` | Problema con `resultado` y `nombre` |
| Persona inactiva | 422 `USUARIO_INACTIVO` | Problema con `resultado` y `nombre` |
| DNI inexistente | 404 `NO_ENCONTRADO` | Sin datos de nadie (CA-22.7) |

La ventana de asistencia va desde 15 minutos antes del inicio hasta 30 minutos antes del
fin (D-37). La fecha en que venció la membresía no se informa en el rojo: members solo
expone la vigencia, y agregarla queda para una versión posterior del contrato interno.

En la terminal, el frontend muestra el nombre en verde o en rojo con el motivo. Al
terminar la clase, un proceso periódico (`BOOKING_CLOSE_INTERVAL`, 30 s por defecto) la
pasa a FINALIZADA, sus reservas sin ingreso pasan a AUSENTE y se escribe un
`inasistencia.registrada` por reserva en el outbox (CA-22.8). El publicador a RabbitMQ
llega con la etapa de mensajería; hasta entonces los eventos quedan pendientes en la
tabla `outbox` de booking_db.
