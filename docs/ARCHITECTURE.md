# Arquitectura — METALFITNESS

> Documento de referencia de la arquitectura del proyecto. La funcionalidad está definida en [SPEC.md](../SPEC.md); las decisiones estructurales están en [docs/adr/](adr/).
>
> - Versión: 1.13 (estado de la entrega final: etapas 0 a 14, correcciones de búsqueda y balanceo)
> - Fecha: 2026-11-15
> - Incluye tres decisiones agregadas y aprobadas por el equipo (2026-10-07) para cubrir huecos con el SPEC: eventos `membresia.cancelada` y `usuario.desactivado`, consulta de asignaciones training → members y consulta de datos de alumnos booking → members. Registro completo en [Registro_de_Decisiones_Gimnasio.docx](../Registro_de_Decisiones_Gimnasio.docx) (D-20 a D-23).

## Estado de implementación al 15/11/2026

Todo lo siguiente corre en el stack local (`make demo`). Cada fila se validó con
tests y con el recorrido desde el frontend; el detalle y la evidencia están en el
documento de cada etapa.

| Pieza | Estado | Evidencia |
|---|---|---|
| **Gateway**: JWT RS256, roles, routing por prefijo, borrado de cabeceras de identidad, `/api/v1/status` | Implementado | [Etapa 2](entrega-final/ETAPA_2_IDENTIDAD.md) |
| **Control de tráfico**: token bucket en Redis, `429` con `Retry-After`; el login falla cerrado y el resto abierto | Implementado | [Etapa 12A](entrega-final/ETAPA_12_BORDE.md), D-91 |
| **Members** (Capas): identidad, activación por correo, roles, membresías con historial, asignaciones | Implementado | [Etapa 3](entrega-final/ETAPA_3_MEMBERS.md) |
| **Booking** (Hexagonal + CQRS de lectura): actividades, clases con cupo, reservas, cancelación, ingreso, asistencia y ausencias automáticas | Implementado | [Etapa 4](entrega-final/ETAPA_4_BOOKING.md) |
| **Mensajería**: outbox con relay, `gym.events`, consumidores idempotentes, reintentos 10 s/1 min/10 min y DLQ | Implementado para `membresia.activada`, `asistencia.registrada`, `inasistencia.registrada` y `clase.actualizada` | [Etapa 5](entrega-final/ETAPA_5_MENSAJERIA.md), [etapa 6](entrega-final/ETAPA_6_BOOKING_BENEFITS.md) |
| **Benefits** (Hexagonal): ledger, +500 por asistencia y −100 por ausencia, API de partners v2, integraciones y reversiones | Implementado | [Etapa 6](entrega-final/ETAPA_6_BOOKING_BENEFITS.md), [etapa 7](entrega-final/ETAPA_7_CLUB.md) |
| **Notificaciones**: notification-worker con MongoDB y SMTP (Mailpit) | Implementado | [Etapa 5](entrega-final/ETAPA_5_MENSAJERIA.md) |
| **Búsqueda**: OpenSearch con alias `clases-read`, indexer versionado y `-reindex` sin pausa; texto parcial `q` («zum» → Zumba) con la misma regla en OpenSearch y PostgreSQL | Implementado (perfil `search`); texto parcial el 14/11/2026 | [Etapa 8](entrega-final/ETAPA_8_BUSQUEDA.md), D-87, [corrección](entrega-final/CORRECCION_BUSQUEDA.md) |
| **Caché**: catálogo de actividades en Redis (cache-aside, TTL 10 min, invalidación) y páginas de `GET /classes` (fresca 30 s, copia vencida hasta 30 min solo si la fuente cae, invalidación por generación) | Implementado y medido; la búsqueda responde con PostgreSQL apagado | [Etapa 9](entrega-final/ETAPA_9_CACHE.md), D-88, [ADR-007 v2](adr/ADR-007-v2-cache-busqueda-clases.md), D-95 (propuesta) |
| **Training** (Capas, MongoDB): planes, mediciones y consultas, con autorización por asignación | Implementado | [Etapa 10](entrega-final/ETAPA_10_TRAINING.md) |
| **Frontend**: pantallas de los cuatro roles con la identidad visual | Implementado | [Etapa 11](entrega-final/ETAPA_11_FRONTEND.md) |
| **Capacidad externa (D9)**: 100 puntos en MELT por asistencia, entrega en segundo plano con referencia estable | Implementado y validado contra MELT real | [Etapa 13](entrega-final/ETAPA_13_MELT.md), [ADR-009 v2](adr/ADR-009-v2-acreditacion-melt.md) |
| **Observabilidad**: logs JSON con `correlation_id`; trazas de gateway, Booking, Members y Benefits en Jaeger, incluida la que cruza RabbitMQ por el outbox; Prometheus, tablero de Grafana y cuatro alertas | Implementado; Loki pendiente | [Etapa 14](entrega-final/ETAPA_14_OBSERVABILIDAD.md), D-93, [trazas](entrega-final/TRAZAS.md) (D-101) |
| **Nube**: gateway, Members, Benefits y web en Vercel con PostgreSQL gestionado; la API de partners es pública | Publicado; Booking, training y mensajería solo locales (L-19) | [ADR-021](adr/ADR-021-despliegue-vercel.md), D-75 |
| **Balanceo de Booking** (2 instancias, balanceadas por el gateway) | Implementado el 15/11/2026 (etapa 12B): round-robin, política 3/2, métricas y tablero | [ADR-012 v3](adr/ADR-012-v3-balanceo-en-gateway.md), D-96, [etapa 12B](entrega-final/ETAPA_12_BORDE.md) |
| **Arranque desde cero**: healthchecks que no dan sano durante el init, `make down`/`make clean` con perfiles, datos de prueba | Verificado con arranques limpios | [ARRANQUE_DOCKER.md](entrega-final/ARRANQUE_DOCKER.md) |
| **Bajas → reservas**: `membresia.cancelada` y `usuario.desactivado` publicados por Members y consumidos por Booking, que cancela las reservas futuras y libera los cupos; un profesor con clases futuras no se da de baja (Members consulta su agenda a Booking) | Implementado el 15/11/2026 | [BAJAS_RESERVAS.md](entrega-final/BAJAS_RESERVAS.md), D-98, D-99 |
| **Cupos en vivo** (bonus D-40): `GET /api/v1/classes/stream` con Server-Sent Events por el gateway; cada instancia de Booking escucha `clase.actualizada` en una cola temporal y la pantalla de Clases actualiza la ocupación sin recargar | Implementado el 16/11/2026 | [ADR-023](adr/ADR-023-cupos-en-vivo-sse.md), D-103 |
| Evento `alumno.creado` | Diseño objetivo; no publicado | §7 |

Los diagramas y las demás secciones describen el **diseño objetivo** salvo que digan
lo contrario. Detalle de la ampliación en el [plan del Club](PLAN_CLUB_BENEFICIOS.md);
revisión de la Entrega 2 en [ETAPA_8_REVISION_ENTREGA.md](ETAPA_8_REVISION_ENTREGA.md).

---

## Índice

1. [Visión general](#1-visión-general)
2. [Diagrama C4 — Contexto](#2-diagrama-c4--contexto)
3. [Diagrama C4 — Contenedores](#3-diagrama-c4--contenedores)
4. [Servicios](#4-servicios)
5. [API Gateway](#5-api-gateway)
6. [Comunicaciones síncronas y asíncronas](#6-comunicaciones-síncronas-y-asíncronas)
7. [Catálogo inicial de eventos](#7-catálogo-inicial-de-eventos)
8. [Mensajería: topología, outbox e idempotencia](#8-mensajería-topología-outbox-e-idempotencia)
9. [Datos, caché y búsqueda](#9-datos-caché-y-búsqueda)
10. [Seguridad](#10-seguridad)
11. [Observabilidad](#11-observabilidad)
12. [Convenciones transversales](#12-convenciones-transversales)
13. [Estructura del monorepo](#13-estructura-del-monorepo)
14. [Distribución de componentes](#14-distribución-de-componentes)
15. [Limitaciones conocidas y deuda técnica](#15-limitaciones-conocidas-y-deuda-técnica)
16. [Índice de ADR](#16-índice-de-adr)

---

## 1. Visión general

El sistema se construye como un conjunto de **microservicios** organizados por **capacidad de negocio**, cada uno dueño de sus datos, detrás de un **API Gateway** propio que es el único punto de entrada del frontend y de los partners.

Este documento describe la **arquitectura objetivo** del sistema. Las tablas de responsabilidades, los diagramas y las secciones de seguridad, comunicación, datos y observabilidad expresan el estado que debe alcanzar el proyecto. La tabla siguiente separa ese diseño del esqueleto implementado hasta la entrega inicial.

| Estado | Componentes y comportamiento |
|---|---|
| **Implementado** | Módulos Go y ejecutables iniciales; health checks y readiness contra PostgreSQL/MongoDB; gateway con routing por prefijo, correlación, CORS, timeouts, errores y estado agregado; frontend de estado; bases y usuarios separados por servicio; contrato OpenAPI, guía y mock de partners. |
| **Implementado en Benefits** | API de partners v2 (`/partner-api/v2`; v1 conservada por compatibilidad) con registro externo, créditos, saldo y movimientos; autenticación por API key sin caché; permisos, límites de puntos, identidad de evento y cuota por minuto por integración; dominio, puertos y adaptador PostgreSQL; migraciones y restricciones para saldo, secuencia e idempotencia; tests de concurrencia y rollback contra base real. [Persistencia](entrega-2/ETAPA_2_BENEFITS.md), [API](entrega-2/ETAPA_3_API_BENEFITS.md) y [CB-02](CB02_VALIDACION.md). |
| **Implementado en Members** | Identidad, registro externo, activación de un solo uso por correo, login JWT RS256 (15 min), roles, bcrypt 12 y membresías mensual/trimestral/anual/por clases con historial inmutable, idempotencia y outbox. Padrón de alumnos y profesionales, asignaciones y vigencia por fecha para booking (etapa 3 de la entrega final). [CB-03](CB03_VALIDACION.md), [ADR-020](adr/ADR-020-membresias-independientes.md), [API de membresías](api/memberships.v1.md) y [API de usuarios](api/users.v1.md). |
| **Implementado en Booking** | Etapa 4 de la entrega final, detrás de `BOOKING_ENABLED`: actividades, horarios y generación de clases; reservas y cancelación con idempotencia; cupo, unicidad, turno diario de Musculación y superposición garantizados también por PostgreSQL (CHECK, índices únicos parciales y exclusión con `btree_gist`); vigencia validada con members y falla cerrada; ingreso por DNI con ventana de asistencia; cierre automático con ausencias; outbox de `asistencia.registrada` e `inasistencia.registrada` publicado por el relay desde la etapa 6. Desde la etapa 8, con `BOOKING_SEARCH_ENABLED`, la búsqueda lee OpenSearch (alias `clases-read`) que mantiene `booking-indexer` con `clase.actualizada` versionado ([etapa 8](entrega-final/ETAPA_8_BUSQUEDA.md), D-87); desde el 14/11/2026 guarda cada página en Redis y acepta texto parcial ([corrección](entrega-final/CORRECCION_BUSQUEDA.md)). Desde el 15/11/2026 corre en dos instancias balanceadas por el gateway (ADR-012 v3). [API](api/booking.v1.md) y [etapa 4](entrega-final/ETAPA_4_BOOKING.md). |
| **Publicado en la nube** | Gateway, Benefits, Members (con su worker) y web en Vercel, con PostgreSQL gestionado y SMTP externo: `https://metalfitness-club.vercel.app`. Sin RabbitMQ, Redis ni observabilidad en la nube. [ADR-021](adr/ADR-021-despliegue-vercel.md). |
| **Validado en resiliencia** | Caída controlada 502/503/504 antes/después de commit, recuperación por misma clave y rollback previo al commit; proxy exclusivo de pruebas retirado al terminar. [Etapa 6](entrega-2/ETAPA_6_RESILIENCIA.md) y [postmortem](POSTMORTEM.md). |
| **Implementado en observabilidad** | Primera traza Gateway → Benefits → PostgreSQL y logs correlacionados; Collector y Jaeger en memoria. [Evidencia](entrega-2/ETAPA_4_OBSERVABILIDAD.md). |
| **Implementado en el resto de la entrega final** | Relay de outbox, `gym.events`, consumidores idempotentes, reintentos y DLQ (etapas 5 y 6); notification-worker; training (etapa 10); caché de actividades y de búsqueda de clases en Redis (etapa 9, D-95); rate limiting en Redis (etapa 12A, D-91); OpenSearch/CQRS (etapa 8); balanceo de Booking en el gateway (etapa 12B, D-96); Prometheus, Grafana y alertas (etapa 14); cuponera interna del Club (D-94). Ver la tabla de estado al comienzo. |
| **Pendiente de implementación** | Loki; publicación de `alumno.creado`; recompensas y panel administrativo restantes (CB-05 y resto de CB-07); revisión de ADR-013 v3 (D13, medido el 15/11/2026). |
| **Pendiente de corrección externa** | La capacidad consumida (D9) es MELT, implementada y validada en la etapa 13; el grupo proveedor debe enviar una versión corregida y hasta entonces no se cambia el adaptador ni se simula su caída en el postmortem. |

Salvo que una sección indique expresamente el estado actual, sus descripciones deben leerse como decisiones y comportamiento **objetivo**, no como funcionalidad ya disponible.

| Aspecto | Decisión |
|---|---|
| Backend | Go 1.22+ con Gin |
| Frontend | React + Vite + TypeScript (SPA) |
| Entrada | `api-gateway` en Go: JWT, identidad, rate limiting, routing semántico, correlation ID, timeouts |
| Servicios de negocio | `members-service`, `booking-service` (×2, balanceado por el gateway), `benefits-service`, `training-service` |
| Procesos de soporte | `booking-indexer` (CQRS de lectura), `notification-worker` (emails) |
| Persistencia | PostgreSQL (una instancia, una base por servicio) y MongoDB (training y notificaciones) |
| Mensajería | RabbitMQ, exchange topic `gym.events`, Transactional Outbox, consumidores idempotentes |
| Caché / búsqueda | Redis (cache-aside y rate limiting) / OpenSearch (lectura de clases) |
| Observabilidad | OpenTelemetry → OTel Collector → Jaeger (trazas), Prometheus (métricas), Loki (logs), Grafana |
| Ejecución | Docker Compose + Makefile (`make up`); CI con GitHub Actions |
| Pruebas | `go test` + testify + testcontainers-go; carga con k6 |

**Principios que guían el diseño**

1. **Un servicio, una capacidad, una base.** Ningún servicio lee ni escribe la base de otro (ADR-001, ADR-003).
2. **Las invariantes fuertes viven dentro de un servicio.** Cupo y reserva están juntos en `booking-service`; saldo y movimientos juntos en `benefits-service`. No hay transacciones distribuidas.
3. **Síncrono solo cuando la respuesta lo necesita** (verificar membresía vigente antes de reservar). La consulta es fresca, pero no forma una transacción distribuida; los cambios concurrentes convergen mediante eventos ([ADR-005 v2](adr/ADR-005-v2-comunicacion.md)).
4. **Entrega al menos una vez + consumo idempotente.** Outbox para publicar y deduplicación para lograr un único efecto durable en la base del consumidor. Los efectos externos no transaccionales, como SMTP, conservan sus propias limitaciones.
5. **El gateway autentica toda entrada pública.** Limpia e inyecta `X-User-Id` / `X-User-Role`; cada servicio aplica autorización fina. En producción, los servicios solo son alcanzables desde la red privada y la confianza en cabeceras internas constituye el riesgo aceptado de ADR-006.

---

## 2. Diagrama C4 — Contexto

El diagrama representa el contexto objetivo. La capacidad externa que consumirá METALFITNESS se incorporará cuando se conozcan el proveedor y el flujo correspondiente.

```mermaid
flowchart TB
    admin["👤 Administrador<br/><i>Gestiona alumnos, profesionales,<br/>membresías, clases y beneficios</i>"]
    prof["👤 Profesional<br/><i>Profesor: clases, entrenamiento<br/>Nutricionista: planes, mediciones, consultas</i>"]
    alumno["👤 Alumno<br/><i>Reserva clases, consulta planes,<br/>membresía y Club de Beneficios</i>"]
    partner["🖥️ Partner externo<br/><i>Sistema de otro grupo que usa<br/>la API pública de puntos</i>"]

    gym["<b>METALFITNESS</b><br/><i>Membresías, clases y reservas, asistencia,<br/>entrenamiento, nutrición y Club de Beneficios</i>"]

    smtp["📧 Servidor de email (SMTP)<br/><i>Mailpit en local</i>"]

    admin -- "Usa (HTTPS, navegador)" --> gym
    prof -- "Usa (HTTPS, navegador)" --> gym
    alumno -- "Usa (HTTPS, navegador)" --> gym
    partner -- "Acredita, debita, canjea y consulta puntos<br/>(HTTPS, API v1 + API key)" --> gym
    gym -- "Envía emails de membresía<br/>(confirmación, recordatorio y advertencia)" --> smtp
    smtp -. "Entrega" .-> alumno

    classDef person fill:#08427b,stroke:#052e56,color:#fff
    classDef system fill:#1168bd,stroke:#0b4884,color:#fff
    classDef external fill:#999,stroke:#6b6b6b,color:#fff
    class admin,prof,alumno person
    class gym system
    class partner,smtp external
```

---

## 3. Diagrama C4 — Contenedores

El diagrama representa la distribución objetivo de contenedores; la tabla de §1 indica qué partes están implementadas actualmente.

```mermaid
flowchart LR
    subgraph clients["Clientes"]
        web["<b>web</b><br/>React + Vite + TS<br/>:5173"]
        partner["Partner externo"]
    end

    subgraph edge["Borde"]
        gw["<b>api-gateway</b><br/>Go + Gin · :8080<br/>JWT · rate limit · routing"]
    end

    subgraph services["Servicios de negocio"]
        members["<b>members-service</b><br/>Go · Capas · :8081"]
        booking1["<b>booking-service #1</b><br/>Go · Hexagonal · :8082"]
        booking2["<b>booking-service #2</b><br/>Go · Hexagonal · :8082"]
        benefits["<b>benefits-service</b><br/>Go · Hexagonal · :8083"]
        training["<b>training-service</b><br/>Go · Capas · :8084"]
    end

    subgraph workers["Procesos asíncronos"]
        indexer["<b>booking-indexer</b><br/>Go"]
        notif["<b>notification-worker</b><br/>Go · :8085"]
    end

    subgraph data["Datos"]
        pg[("<b>PostgreSQL</b><br/>members_db · booking_db<br/>benefits_db")]
        mongo[("<b>MongoDB</b><br/>training_db<br/>notifications_db")]
        redis[("<b>Redis</b><br/>rate limit · caché")]
        os[("<b>OpenSearch</b><br/>índice clases")]
    end

    mq{{"<b>RabbitMQ</b><br/>exchange gym.events"}}
    smtp["SMTP / Mailpit"]

    web -->|"HTTPS/JSON + JWT"| gw
    partner -->|"HTTPS/JSON + API key<br/>+ Idempotency-Key"| gw
    gw -->|"HTTP"| members
    gw -->|"HTTP · round-robin<br/>chequeo 3/2"| booking1
    gw -->|"HTTP"| booking2
    gw -->|"HTTP"| benefits
    gw -->|"HTTP"| training
    gw -.->|"token bucket"| redis

    booking1 & booking2 -->|"HTTP síncrono<br/>membresía vigente"| members
    training -->|"HTTP síncrono<br/>asignaciones"| members

    members --> pg
    booking1 & booking2 --> pg
    benefits --> pg
    training --> mongo
    notif --> mongo
    booking1 & booking2 -->|"consultas de clases"| os
    booking1 & booking2 & benefits & members -.->|"cache-aside"| redis

    members -->|"outbox relay → publica"| mq
    booking1 & booking2 -->|"outbox relay → publica"| mq
    mq -->|"alumno.creado"| benefits
    mq -->|"membresia.activada"| notif
    mq -->|"asistencia.registrada / inasistencia.registrada"| benefits
    mq -->|"clase.actualizada"| indexer
    mq -.->|"membresia.cancelada<br/>usuario.desactivado"| booking1
    indexer --> os
    notif -->|"SMTP"| smtp
```

> Este es el diagrama objetivo. La observabilidad se omite por claridad: etapa 4 exporta trazas de Gateway/Benefits a Collector y Jaeger; métricas y logs centralizados siguen como objetivo (ver §11). La capacidad externa que consumirá METALFITNESS se agregará cuando se defina el proveedor y el flujo (SPEC §1.5).

---

## 4. Servicios

### 4.1 Tabla resumen

| Servicio | Responsabilidad | Entidades (SPEC §6) | Datos que administra | Almacenamiento | Patrón interno | Operaciones principales | Dependencias síncronas | Publica | Consume |
|---|---|---|---|---|---|---|---|---|---|
| **api-gateway** | Punto de entrada único. Autenticación JWT, identidad, rate limiting, routing, correlación, timeouts. | — | Ninguno de negocio. Contadores de rate limiting. | Redis | Pipeline de middlewares | Validar JWT, enrutar, limitar, propagar contexto | Todos los servicios (proxy) | — | — |
| **members-service** | Identidad y habilitación: usuarios, login, roles, alumnos, profesionales, asignaciones y membresías. | Usuario, Alumno, Profesional, AsignaciónProfesionalAlumno, TipoMembresía, Membresía | Padrón de personas, credenciales (hash), roles, asignaciones, historial de membresías | PostgreSQL `members_db` | **Capas** (Handler → Service → Repository) | Login (emite JWT), ABM de alumnos/profesionales, asignar alumno, asignar/renovar/cancelar membresía, vencimiento diario, avisos de vencimiento, consulta interna de vigencia | — | `alumno.creado`, `membresia.activada`, `membresia.recordatorio_vencimiento`, `membresia.advertencia_vencimiento`; `membresia.cancelada`, `usuario.desactivado` | — |
| **booking-service** | Oferta y uso del gimnasio: actividades, horarios, clases, reservas, ingresos y asistencia automática. | Actividad, Horario, Clase, Reserva, Asistencia | Catálogo de actividades, agenda, cupos, reservas, ingresos y asistencias | PostgreSQL `booking_db` (escritura, fuente de verdad) + OpenSearch (lectura) | **Hexagonal** + **CQRS de lectura** | Generar clases, consultar clases con ocupación, reservar, cancelar, registrar ingreso mediante DNI, marcar ausencias al finalizar, cancelar clase | `members-service` (membresía vigente; datos de alumnos para ingresos y listados) | `asistencia.registrada`, `inasistencia.registrada`, `clase.actualizada` | `membresia.cancelada`, `usuario.desactivado` |
| **booking-indexer** | Mantener el modelo de lectura de clases en OpenSearch. | Proyección `ClaseLectura` | Índice `clases` (derivado, reconstruible) | OpenSearch | Consumidor (parte del módulo booking) | Indexar/actualizar clase, reindexado completo | — (lee `booking_db` solo para reindexado completo, mismo servicio) | — | `clase.actualizada` |
| **benefits-service** | Club de Beneficios y **capacidad publicada a otros grupos** (API v2 de puntos). | CuentaBeneficios, MovimientoPuntos, Partner, VinculaciónPartner, OperaciónPartner, EventoAcreditado, Beneficio, Canje | Cuentas, ledger inmutable, partners con permisos y límites, API keys (hash), claves de idempotencia e identidad de eventos | PostgreSQL `benefits_db` | **Hexagonal** | Consultar saldo/movimientos, acreditar por asistencia, penalizar inasistencia, revertir, API partner v2 (registrar o vincular, acreditar, consultar). Cuponera interna de la aplicación: catálogo sin stock, canje con cupón, uso y anulación (D-94). Débitos y canjes por partners descartados (D-76) | `members-service` para registrar personas externas (síncrono, ADR-022) | — (ninguno en v1) | `alumno.creado`, `asistencia.registrada`, `inasistencia.registrada` |
| **training-service** | Seguimiento del alumno: entrenamiento y nutrición. | PlanEntrenamiento, DíaRutina, EjercicioPlanificado, PlanAlimenticio, Medición, ConsultaNutricional | Planes (documentos anidados), mediciones (append-only), consultas | MongoDB `training_db` | **Capas** | ABM de planes de entrenamiento, planes alimenticios, registrar mediciones, consultas nutricionales | `members-service` (¿el alumno está asignado a este profesional?) | — | — |
| **notification-worker** | Enviar emails de membresía. | NotificaciónEmail | Registro de mensajes procesados y estado de envío | MongoDB `notifications_db` | Consumidor | Consumir eventos de confirmación, recordatorio y advertencia; enviar email; registrar resultado | SMTP (Mailpit en local) | — | `membresia.activada`, `membresia.recordatorio_vencimiento`, `membresia.advertencia_vencimiento` |

### 4.2 Detalle por servicio

#### members-service — Capas

- **Por qué capas:** sus flujos son mayormente altas, modificaciones y consultas con reglas acotadas (solapamiento de membresías, unicidad de DNI/email). La separación `handler → service → repository`, con interfaces requeridas por `service`, mantiene la lógica aislada de Gin y pgx sin incorporar todos los puertos y adaptadores explícitos del patrón hexagonal. Ver [ADR-002 v2](adr/ADR-002-v2-patrones-internos.md).
- **Reglas SPEC que implementa:** RN-01 a RN-06, RN-30 (parcial), RN-33, RN-34.
- **API interna** (no expuesta por el gateway): `GET /internal/v1/alumnos/{id}/vigencia?fechas=2026-10-07,2026-10-09` → `{vigente_hoy, vigente_en: {fecha: {vigente, membresia_id}}, evaluado_en}`; `GET /internal/v1/alumnos?ids=…` (datos mínimos para listados); `GET /internal/v1/asignaciones?profesional_id=…&alumno_id=…`.
- **Procesos programados:** generación diaria de avisos de vencimiento y vencimiento de membresías (America/Argentina/Buenos_Aires), además del relay del outbox.
- **JWT:** firma RS256 con clave privada propia; el gateway solo tiene la clave pública. Vida corta (15 min).

#### booking-service — Hexagonal + CQRS de lectura

- **Por qué hexagonal:** concentra las reglas más críticas del SPEC (RN-12 a RN-21, RN-38 a RN-40) y la concurrencia del cupo. El dominio puro permite probar las reglas sin infraestructura y cambiar adaptadores (Postgres, OpenSearch, cliente de members) sin tocarlas.
- **Puertos de salida:** `ClaseRepository`, `ReservaRepository`, `AsistenciaRepository`, `MembresiaChecker` (HTTP → members), `AlumnoDirectory` (HTTP → members), `EventPublisher` (outbox), `ClaseReadModel` (OpenSearch), `Clock`.
- **Puertos de entrada:** contratos de los casos de uso ofrecidos por `application`, por ejemplo reservar/cancelar una clase, registrar un ingreso y procesar hechos consumidos.
- **Adaptadores de entrada:** handlers HTTP con Gin y consumidores AMQP; traducen la interacción externa y llaman a los puertos de entrada.
- **CQRS de lectura:** las búsquedas de clases disponibles (`GET /clases?actividad=&fecha=`) se resuelven en OpenSearch; **toda escritura y toda validación** (cupo, duplicados, superposición) se hacen contra PostgreSQL. La ocupación mostrada en listados es eventualmente consistente; la reserva nunca lo es.
- **Concurrencia del cupo (RN-14):** actualización condicional atómica sobre la clase (`ocupacion < capacidad`) o bloqueo de fila, en la misma transacción que inserta la reserva. Restricciones únicas parciales para "una reserva CONFIRMADA por alumno y clase". Detalle en ADR-003.
- **Cancelaciones concurrentes de membresía y bajas:** booking registra las revocaciones consumidas (`membresia.cancelada`, `usuario.desactivado`). La creación de reservas y el consumidor se serializan con `pg_advisory_xact_lock` sobre el alumno; una reserva validada con members antes de una revocación posterior se rechaza (ADR-005 v2, precisión D-98).
- **2 instancias balanceadas por el gateway (ADR-012 v3):** sin estado en memoria. Los procesos programados (marcar ausencias al finalizar clases, relay del outbox) se coordinan con `pg_advisory_lock` / `FOR UPDATE SKIP LOCKED` para no ejecutarse dos veces.
- **Binarios:** `cmd/api` (HTTP + consumidor) y `cmd/indexer` (booking-indexer). Mismo módulo, mismo dominio de lectura.

#### benefits-service — Hexagonal

- **Por qué hexagonal:** es la capacidad publicada a otros grupos; su contrato (API v1) debe mantenerse estable aunque cambie la infraestructura, y el ledger tiene invariantes estrictas (RN-22 a RN-27).
- **Ledger:** `movimientos_puntos` es append-only; todas las escrituras bloquean la fila de la cuenta y reciben una `account_sequence` creciente. El saldo se mantiene en `cuentas.saldo`, actualizado en la misma transacción que inserta el movimiento, con `CHECK (saldo >= 0)`. La reversión inserta un movimiento compensatorio. Ver [ADR-004 v2](adr/ADR-004-v2-saldo-ledger.md).
- **Cuentas:** diseño objetivo para alumnos: el alta confirmada en `members-service` registra `alumno.creado` mediante outbox; `benefits-service` consume el evento y crea eventualmente una única cuenta con saldo 0, sin bloquear el alta si benefits está caído. Desde D-63 también puede tener cuenta una persona externa sin membresía: la crea el registro externo de un partner autorizado, completado por el worker de Members mediante `/internal/v1/external-registrations/fulfill` ([ADR-022](adr/ADR-022-registro-externo-members-benefits.md)). Una cuenta existente nunca se duplica ni se vincula sin prueba de control del correo.
- **API de partners:** la versión operativa preparada es `/partner-api/v2/...`, con API key (`X-API-Key`, guardada como hash) e `Idempotency-Key` obligatorio en escrituras. Cubre registro externo, créditos, saldo y movimientos; el gateway adapta v2 a los handlers existentes de Benefits. Contrato vigente: [benefits-api.v2.yaml](contracts/benefits-api.v2.yaml), guía para consumidores en [docs/contracts/README.md](contracts/README.md). La v1 se conserva como historial del contrato original; su mock incluía operaciones que no se implementaron. La URL HTTPS pública y la habilitación productiva del registro siguen pendientes.
- **Idempotencia de asistencia e inasistencia:** restricciones únicas sobre `movimientos_puntos.origen_asistencia_id` y `movimientos_puntos.origen_reserva_id` además del registro de mensajes procesados. La penalización se calcula como `min(100, saldo_actual)` bajo el bloqueo de la cuenta; con saldo 0 se registra un movimiento de 0 para cerrar el efecto de forma auditable.

#### training-service — Capas

- **Por qué capas:** operaciones de alta y consulta de documentos con reglas acotadas y sin concurrencia crítica. `service` conserva las reglas y depende de interfaces implementadas por `repository`, por lo que el patrón no obliga a acoplar la lógica a MongoDB.
- **Por qué MongoDB:** un plan de entrenamiento es un agregado jerárquico (plan → días → ejercicios) que se lee y escribe completo; las mediciones son append-only y se consultan por alumno y fecha. Ver ADR-003.
- **Colecciones:** `planes_entrenamiento`, `planes_alimenticios`, `mediciones`, `consultas_nutricionales`.

#### notification-worker

- Consume eventos de membresía, arma el email correspondiente con los datos que trae el evento (no consulta a members) y lo envía por SMTP. Los eventos de recordatorio y advertencia incluyen una clave única por membresía y tipo para evitar duplicados.
- Registra en `notifications_db.mensajes` cada `event_id` con estado `PROCESANDO → ENVIADO | FALLIDO`; índice único por `event_id`.
- La deduplicación garantiza una única notificación lógica. SMTP no permite atomicidad entre enviar y guardar `ENVIADO`: una caída en esa ventana puede producir un email duplicado al reintentar ([ADR-005 v2](adr/ADR-005-v2-comunicacion.md)).
- Expone `:8085` solo para `/health` y `/metrics`.

---

## 5. API Gateway

### 5.1 Pipeline de middlewares (en orden)

| # | Middleware | Comportamiento |
|---|---|---|
| 1 | Recovery + access log | Nunca cae por un pánico; log estructurado de cada request. |
| 2 | Correlation ID | Toma `X-Correlation-ID` si viene y es válido (8 a 128 caracteres `[A-Za-z0-9._:-]`); si no, genera un UUID v4. Lo propaga a los servicios y lo devuelve en la respuesta. |
| 3 | Trazas OTel | Abre el span raíz y propaga `traceparent` (W3C). |
| 4 | **Limpieza de identidad** | Borra **siempre** `X-User-Id`, `X-User-Role`, `X-Partner-Id` y cualquier `X-Internal-*` que mande el cliente. |
| 5 | Autenticación | Rutas `/api/v1/**` (salvo login): valida JWT RS256 (firma, `exp`, `iss`, `aud`). Rutas `/partner-api/v1/**`: exige `X-API-Key` presente (la validación la hace benefits-service, dueño de los partners). |
| 6 | Inyección de identidad | Desde el JWT: `X-User-Id` = `sub`, `X-User-Role` ∈ {`ADMINISTRADOR`, `PROFESOR`, `NUTRICIONISTA`, `ALUMNO`}. |
| 7 | Rate limiting | Token bucket en Redis (script atómico). Clave por usuario (`sub`), por API key (hash) o por IP (login). Excedido → `429` con `Retry-After` y problema RFC 7807. |
| 8 | Routing semántico | Por prefijo de recurso (ver 5.2). Rutas `/internal/**` → `404` (nunca se exponen). |
| 9 | Timeout por ruta | `context.WithTimeout` por ruta; vencido → `504` RFC 7807. |

### 5.2 Tabla de routing

Los prefijos públicos de recurso van en **inglés** (decisión de la etapa de esqueleto, para alinear con las consignas del TP); el dominio, el código y los campos JSON siguen la convención de §12.2. Cada prefijo cubre la ruta exacta y todo lo que cuelga de ella (`/api/v1/bookings` y `/api/v1/bookings/…`). El timeout de cada ruta se configura con `GATEWAY_TIMEOUT_<CLAVE>` (por defecto `GATEWAY_TIMEOUT_DEFAULT`, 3 s).

| Prefijo público | Destino | Clave de timeout | Timeout inicial | Rate limit previsto |
|---|---|---|---|---|
| `/api/v1/auth` | members-service | `AUTH` | 3 s | 5 req/min por IP (login) |
| `/api/v1/users` | members-service | `USERS` | 3 s | 10 req/s, ráfaga 20, por usuario |
| `/api/v1/memberships` | members-service | `MEMBERSHIPS` | 3 s | ídem |
| `/api/v1/activities` | booking-service | `ACTIVITIES` | 3 s | ídem |
| `/api/v1/classes` | booking-service | `CLASSES` | 3 s | ídem |
| `/api/v1/bookings` | booking-service | `BOOKINGS` | 5 s | ídem |
| `/api/v1/check-ins` | booking-service | `CHECK_INS` | 5 s | ídem |
| `/api/v1/benefits` | benefits-service | `BENEFITS` | 5 s | ídem |
| `/api/v1/training` | training-service | `TRAINING` | 3 s | ídem |
| `/api/v1/nutrition` | training-service | `NUTRITION` | 3 s | ídem |
| `/partner-api/v1` | benefits-service | `PARTNER_API` | 5 s | 20 req/s, ráfaga 40, por API key |

Lecturas públicas sin JWT (D-106): solo `GET /api/v1/activities/public`, que la portada usa para mostrar los nombres de las actividades activas. El gateway no reenvía credenciales ni identidad, agrega solo la clave interna y aplica el límite general por IP (10 req/s, ráfaga 20); el resto de `/api/v1/activities` sigue exigiendo JWT.

Endpoints propios del gateway: `GET /api/v1/status` (resumen del `/health/ready` de cada servicio, ver §12.3), `GET /health/live` y `GET /health/ready`. Cualquier ruta con un segmento `internal` responde `404`, también después de normalizar `..` y `%2e%2e`. Una ruta sin prefijo conocido responde `404 NO_ENCONTRADO`; un servicio caído, `502 DEPENDENCIA_NO_DISPONIBLE`; un timeout, `504 TIMEOUT`.

Los sub-recursos de cada prefijo (ej. `/api/v1/users/{id}/assignments`, `/api/v1/benefits/redemptions`) se definen en la etapa de cada servicio. Los valores de timeout y rate limit son iniciales; se ajustan con las pruebas de carga (k6).

### 5.3 Comportamiento ante fallas de Redis

El rate limiting **falla abierto** (deja pasar y registra métrica `ratelimit_redis_errors_total`): preferimos disponibilidad del gimnasio a protección estricta ante una caída de Redis. Login es la excepción: **falla cerrado** (protección contra fuerza bruta) y responde `503 DEPENDENCIA_NO_DISPONIBLE` con `Retry-After`. Redis es una dependencia parcial del `/health/ready` del gateway. Implementado y validado en la etapa 12 (D-91); la política de login cubre también `activate` y `resend-activation`.

---

## 6. Comunicaciones síncronas y asíncronas

### 6.1 Síncronas (HTTP/JSON)

| Origen | Destino | Operación | Motivo de ser síncrona | Timeout | Reintentos | Si falla |
|---|---|---|---|---|---|---|
| web | api-gateway | Toda la API pública | Interacción de usuario | Según §5.2 | No (el cliente reintenta con la misma `Idempotency-Key`) | Error RFC 7807 |
| Partner | api-gateway → benefits | API v1 de puntos | Contrato público request/response | 5 s | El partner, con la misma `Idempotency-Key` | RFC 7807 |
| api-gateway | Servicios | Proxy | — | Según ruta | No (no conoce idempotencia de cada operación) | `502`/`504` RFC 7807 |
| booking | members | Membresía vigente hoy y en la fecha de la clase (RN-12 b) | La reserva **no puede** confirmarse sin la respuesta | 800 ms | 1 reintento (GET idempotente) con backoff 100 ms + circuit breaker (5 fallas, 10 s abierto, una prueba); implementado, D-102 | **Falla cerrado:** `503 MEMBERS_NO_DISPONIBLE`; no se reserva |
| booking | members | Datos mínimos de alumnos para listados del profesor | Composición de vistas | 800 ms | 1 | Se devuelve el listado con IDs sin nombre (degradación) |
| training | members | ¿Alumno asignado al profesional? (RN-30) | Autorización | 800 ms | 1 reintento (GET idempotente) y circuit breaker, D-102; **sin caché** | **Falla cerrado:** `503 MEMBERS_NO_DISPONIBLE`; no se ejecuta la operación protegida |
| benefits | members | Registrar persona externa (`/internal/v1/external-registrations`), implementado | El partner necesita un recibo durable | 3,5 s | No; el partner reintenta con la misma `Idempotency-Key` | `503 UNAVAILABLE` al partner ([ADR-022](adr/ADR-022-registro-externo-members-benefits.md)) |
| members (worker) | benefits | Completar registro y acreditar (`/internal/v1/external-registrations/fulfill`), implementado | La acreditación pertenece al ledger | 4 s | Sí, desde el worker; idempotente por `eventId` | El registro queda `accepted` hasta confirmarse |
| members | booking | ¿Profesor con clases futuras PROGRAMADA? (`/internal/v1/profesores/{id}/agenda`, CA-02.3, D-99), implementado | La baja no puede dejar clases sin responsable | 2 s por instancia | Prueba la otra instancia de booking | **Falla cerrado:** `503 DEPENDENCIA_NO_DISPONIBLE`; el profesor no se da de baja |
| notification-worker | SMTP | Envío de email | Protocolo SMTP | 10 s | Vía colas de reintento | Reintento → DLQ |

La validación booking → members usa datos frescos, pero no es una transacción entre servicios. Booking anota cuándo validó la vigencia. La creación de la reserva y el consumo de `membresia.cancelada` o `usuario.desactivado` usan el mismo bloqueo transaccional por alumno dentro de booking: el consumidor registra una revocación durable y cancela las reservas afectadas, o la inserción posterior detecta una revocación registrada después de su validación y se rechaza (D-98). El estado converge aunque una reserva pueda quedar confirmada transitoriamente durante la propagación. Ver [ADR-005 v2](adr/ADR-005-v2-comunicacion.md).

### 6.2 Asíncronas (RabbitMQ, exchange `gym.events`)

| Evento | Productor | Consumidor(es) | Efecto en el consumidor | Reglas SPEC |
|---|---|---|---|---|
| `alumno.creado` | members-service | benefits-service | Crear la cuenta de beneficios del alumno con saldo 0 | S-10, HU-01 |
| `membresia.activada` | members-service | notification-worker | Enviar email de confirmación (asignación o renovación) | RN-05 |
| `membresia.recordatorio_vencimiento` | members-service | notification-worker | Enviar recordatorio 10 días antes del vencimiento | RN-41 |
| `membresia.advertencia_vencimiento` | members-service | notification-worker | Enviar advertencia el día del vencimiento | RN-41 |
| `asistencia.registrada` | booking-service | benefits-service | Acreditar +500 puntos por ingreso válido exactamente una vez | RN-20, RN-21 |
| `inasistencia.registrada` | booking-service | benefits-service | Aplicar hasta -100 puntos por reserva confirmada no asistida, sin saldo negativo y exactamente una vez | RN-38 |
| `clase.actualizada` | booking-service | booking-indexer; cada instancia de booking-service (cola temporal propia) | Upsert del documento de la clase en OpenSearch (ignora versiones viejas); cupos en vivo por SSE a los navegadores (ADR-023) | CQRS; bonus D-40 |
| `membresia.cancelada` | members-service | booking-service | Cancelar reservas futuras no cubiertas por otra membresía vigente | RN-04 |
| `usuario.desactivado` | members-service | booking-service | Cancelar reservas futuras del alumno dado de baja | RN-34 |

---

## 7. Catálogo inicial de eventos

### 7.1 Sobre común (envelope)

Todos los eventos viajan con la misma envoltura JSON. La routing key es el nombre del evento.

| Campo | Tipo | Descripción |
|---|---|---|
| `event_id` | UUID | Identificador único; clave de idempotencia del consumidor |
| `event_type` | string | Nombre, ej. `asistencia.registrada` |
| `event_version` | int | Versión del esquema de `data` (empieza en 1) |
| `occurred_at` | RFC 3339 UTC | Momento del hecho de negocio |
| `producer` | string | Servicio productor, ej. `booking-service` |
| `correlation_id` | string | Correlation ID de la request que originó el hecho |
| `traceparent` | string | Contexto W3C para continuar la traza |
| `data` | objeto | Contenido específico del evento |

**Reglas de versionado:** agregar campos opcionales no cambia la versión. Quitar, renombrar o cambiar el tipo de un campo exige `event_version + 1` y publicar ambas versiones mientras haya consumidores de la anterior. Los consumidores ignoran campos desconocidos.

### 7.2 Eventos

| Evento | Versión | Productor | Consumidores | Campos de `data` |
|---|---|---|---|---|
| `membresia.activada` | 1 | members-service | notification-worker | `membresia_id`, `alumno_id`, `alumno_nombre`, `alumno_email`, `tipo_membresia`, `fecha_inicio` (fecha), `fecha_vencimiento` (fecha), `operacion` (`ASIGNACION` \| `RENOVACION`), `membresia_anterior_id` (nullable) |
| `membresia.recordatorio_vencimiento` | 1 | members-service | notification-worker | `membresia_id`, `alumno_id`, `alumno_nombre`, `alumno_email`, `tipo_membresia`, `fecha_vencimiento`, `dias_restantes` (10), `clave_notificacion` |
| `membresia.advertencia_vencimiento` | 1 | members-service | notification-worker | `membresia_id`, `alumno_id`, `alumno_nombre`, `alumno_email`, `tipo_membresia`, `fecha_vencimiento`, `dias_restantes` (0), `clave_notificacion` |
| `alumno.creado` | 1 | members-service | benefits-service | `alumno_id` |
| `asistencia.registrada` | 1 | booking-service | benefits-service | `asistencia_id`, `reserva_id`, `clase_id`, `alumno_id`, `actividad_id`, `actividad_nombre`, `clase_inicio` (RFC 3339), `resultado` (`ASISTIO`), `puntos` (500), `origen` (`INGRESO_DNI`), `registrada_en` |
| `inasistencia.registrada` | 1 | booking-service | benefits-service | `reserva_id`, `clase_id`, `alumno_id`, `actividad_id`, `clase_inicio` (RFC 3339), `puntos_penalizacion` (100), `registrada_en` |
| `clase.actualizada` | 1 | booking-service | booking-indexer | `clase_id`, `version` (int creciente por clase), `actividad_id`, `actividad_nombre`, `fecha`, `inicio`, `fin`, `franja` (nullable, solo Musculación), `profesor_id`, `profesor_nombre`, `capacidad`, `ocupacion`, `estado` (`PROGRAMADA` \| `EN_CURSO` \| `FINALIZADA` \| `CANCELADA`) |
| `membresia.cancelada` | 1 | members-service | booking-service | `membresia_id`, `alumno_id`, `fecha_inicio`, `fecha_vencimiento`, `motivo`, `cancelada_en` |
| `usuario.desactivado` | 1 | members-service | booking-service | `usuario_id`, `rol`, `desactivado_en` |

Notas:
- `membresia.activada` lleva nombre y email (**event-carried state transfer**) para que el worker no dependa de members-service. Es dato personal: el worker no lo registra en logs.
- `asistencia.registrada` solo se publica para ingresos válidos y dispara +500 puntos. `inasistencia.registrada` se publica al cerrar la clase para aplicar hasta -100 puntos; ambos eventos se consumen idempotentemente.
- Benefits no presupone orden entre esos eventos: los serializa por cuenta y asigna una secuencia al confirmarlos. `occurred_at` conserva el momento del hecho, pero no reordena el ledger (ADR-004).
- `clase.actualizada` se publica en **cada** cambio que afecte la vista: alta, cambio de capacidad/responsable, cancelación, y cada reserva o cancelación (cambia `ocupacion`). El campo `version` permite descartar mensajes fuera de orden.
- Los esquemas JSON formales vivirán en `docs/events/` (etapa siguiente).

---

## 8. Mensajería: topología, outbox e idempotencia

### 8.1 Topología RabbitMQ

| Elemento | Nombre | Tipo / binding |
|---|---|---|
| Exchange principal | `gym.events` | topic, durable |
| Exchange de reintentos | `gym.retry` | direct, durable |
| Exchange de DLQ | `gym.dlx` | direct, durable |
| Cola por consumidor | `<consumidor>.<evento>` ej. `benefits.asistencia-registrada` | durable, quorum; binding `asistencia.registrada` |
| Colas de reintento | `<cola>.retry.10s`, `<cola>.retry.1m`, `<cola>.retry.10m` | TTL fijo + dead-letter de vuelta a `gym.events` con la routing key original |
| DLQ | `<cola>.dlq` | durable; revisión manual y re-publicación con herramienta del Makefile |

Colas: `notification.membresia-activada`, `benefits.asistencia-registrada`, `benefits.inasistencia-registrada`, `booking-indexer.clase-actualizada`, `booking.membresia-cancelada` y `booking.usuario-desactivado` (estas dos desde el 15/11/2026, D-98).

**Política de reintento:** error transitorio → se publica a la cola de reintento correspondiente al número de intento (header `x-attempt`), luego ACK del original. Tras 4 intentos fallidos o ante un error permanente (mensaje inválido, versión desconocida) → DLQ.

### 8.2 Transactional Outbox

1. El caso de uso escribe el cambio de negocio **y** una fila en `outbox` (mismo esquema, misma transacción).
2. Un **relay de polling** (goroutine dentro del servicio) lee cada 500 ms hasta 100 filas pendientes con `FOR UPDATE SKIP LOCKED`, publica con **publisher confirms** y marca `published_at`.
3. Con 2 instancias de booking, `SKIP LOCKED` evita que ambas publiquen la misma fila al mismo tiempo; aun así la entrega es **al menos una vez**.
4. Filas publicadas se purgan pasados 7 días.

Servicios con outbox: `members-service`, `booking-service`. (benefits y training no publican en v1.)

### 8.3 Consumidores idempotentes

- Cada consumidor registra el `event_id` procesado **en la misma transacción que el efecto** (tabla `processed_messages` en Postgres; colección con índice único en Mongo).
- Además, restricciones de negocio actúan como segunda barrera (ej. único `origen_asistencia_id` en el ledger).
- **ACK después del efecto.** Si el proceso muere antes del ACK, el mensaje se reentrega y se descarta por duplicado.
- `prefetch` acotado (10) para no acaparar mensajes.
- En benefits, todos los consumidores y endpoints que afectan saldo bloquean la misma fila de cuenta; así comparten un único orden de aplicación con créditos, débitos, canjes y reversiones HTTP.

### 8.4 Idempotencia de requests HTTP

| Ámbito | Header | Obligatoria | Retención | Dónde se guarda |
|---|---|---|---|---|
| Frontend: reservar, cancelar, canjear, registrar ingreso | `Idempotency-Key` | Recomendada (la envía el frontend siempre) | 24 h | Tabla `idempotency_keys` del servicio dueño |
| Partners: acreditar, debitar, canjear | `Idempotency-Key` | **Obligatoria** | ≥ 30 días (RN-27) | `operaciones_partner` en `benefits_db` |

Misma clave + mismo hash de request → misma respuesta guardada. Misma clave + otro hash → `409 CONFLICTO_IDEMPOTENCIA`. Request en curso con la misma clave → `409 OPERACION_EN_CURSO` (reintentable).

---

## 9. Datos, caché y búsqueda

| Almacén | Bases / índices | Dueño | Uso |
|---|---|---|---|
| PostgreSQL 16 (1 instancia local) | `members_db`, `booking_db`, `benefits_db` | Un usuario de base por servicio, con permisos **solo** sobre su base | Fuente de verdad transaccional |
| MongoDB 7 | `training_db`, `notifications_db` | training-service / notification-worker | Documentos jerárquicos y registros de procesamiento |
| Redis 7 | Prefijos por servicio: `gw:rl:*`, `members:*`, `booking:*`, `benefits:*` | Cada servicio solo usa su prefijo | Rate limiting y cache-aside |
| OpenSearch 2 | Índice `clases` (alias `clases-read`) | booking-service | Modelo de lectura de clases disponibles |

**Cache-aside inicial:**

| Clave | Servicio | TTL | Invalidación |
|---|---|---|---|
| Catálogo de actividades | booking | 10 min | Al modificar una actividad |
| Páginas de `GET /classes` (por filtros, texto y página; sin datos del alumno) | booking | Fresca 30 s; copia vencida hasta 30 min, servida solo si PostgreSQL u OpenSearch no responden | Por generación: Booking al reservar, cancelar, generar o cambiar cupos, y el indexer al aplicar un evento y 1,5 s después ([ADR-007 v2](adr/ADR-007-v2-cache-busqueda-clases.md)) |
| Catálogo de beneficios | benefits | 5 min | Al modificar un beneficio |
| Tipos de membresía | members | 1 h | Al modificar un tipo |

**No se cachean los datos de autorización que requieren una decisión vigente:** vigencia de membresía, asignaciones profesional–alumno y validez de una API key. Un valor viejo podría permitir una operación después de cancelar una membresía, revocar una asignación o revocar una credencial. Si no se puede consultar al dueño del dato, la operación protegida falla cerrada; los listados que solo enriquecen una vista pueden degradar a identificadores. Redis se usa para acelerar catálogos y para contadores, no como fuente de esos permisos. Detalle en [ADR-007](adr/ADR-007-cache-autorizacion-disponibilidad.md). La caché de búsqueda no cambia esa regla: la marca «ya reservada» del alumno se calcula aparte (tiempo máximo 800 ms; si no hay base, la respuesta lleva `marcas_disponibles: false`) y la reserva siempre se valida en PostgreSQL.

Detalle y justificación en [ADR-003](adr/ADR-003-persistencia.md).

---

## 10. Seguridad

| Tema | Decisión |
|---|---|
| Entrada pública | En producción, el ruteo de Vercel termina HTTPS y expone la SPA y las rutas del gateway (ADR-021; reemplaza a Traefik en una VM, D-41). Servicios de negocio, bases, broker, caché y observabilidad permanecen en una red privada y no publican puertos en el host. |
| Autenticación de usuarios | Login en members-service; JWT RS256 (15 min) con `sub`, `role`, `iss=gym-members`, `aud=gym-api`. Sin refresh token en v1 (el usuario vuelve a loguearse). El gateway es el único componente que interpreta el JWT. |
| Identidad propagada | Antes de autenticar, el gateway elimina `X-User-Id`, `X-User-Role`, `X-Partner-Id` y todo `X-Internal-*` recibido. Después inyecta `X-User-Id` y `X-User-Role` únicamente desde un JWT verificado. Benefits deriva el partner de la API key validada y no acepta `X-Partner-Id` del cliente. Los servicios nunca aceptan identidad desde el body o query string. |
| Autorización | Gruesa en el gateway (rol admitido por ruta) y **fina en cada servicio** sobre el recurso y los datos vigentes (ej. "solo el administrador", "solo su propia reserva", "solo un alumno asignado"). El ingreso por DNI valida identidad y membresía en booking/members, no usa un rol de profesor. |
| Confianza interna | En v1, los servicios confían en las cabeceras de identidad por aislamiento de red; no hay mTLS ni firma entre procesos. Los puertos publicados en `127.0.0.1` por el compose local son solo de diagnóstico y no constituyen una frontera de seguridad. Las pruebas de autenticación/autorización se realizan a través del gateway. |
| Rutas internas | El gateway rechaza cualquier ruta con un segmento `internal` después de normalizarla. Los endpoints `/internal/v1/**` solo son alcanzables entre procesos de la red privada. |
| Partners | API key aleatoria por partner (se muestra una sola vez y se guarda su hash SHA-256), validada por benefits-service en cada solicitud junto con el estado del partner y la vinculación de la cuenta. Rate limit por key. |
| Contraseñas | Hash con bcrypt (costo ≥ 12). |
| Secretos | Variables de entorno inyectadas al desplegar; `.env.example` solo contiene nombres/valores de desarrollo, `.env` nunca se versiona. |
| Datos personales | No se loguean emails, DNI, tokens ni API keys. |

Esta separación evita confundir autenticación con autorización: un JWT o una API key válidos identifican al actor, pero cada servicio dueño del dato decide qué recursos puede leer o modificar. CORS solo limita navegadores y no reemplaza ninguna de estas comprobaciones. La decisión completa y sus riesgos aceptados están en [ADR-006](adr/ADR-006-seguridad.md).

---

## 11. Observabilidad

**Implementado en etapa 4:** flujo mínimo Gateway → Benefits → PostgreSQL, middleware/transporte HTTP y spans manuales del repositorio; logs JSON con correlation_id/trace_id/span_id; OTLP → Collector → Jaeger local en memoria. Evidencia en [ETAPA_4_OBSERVABILIDAD.md](entrega-2/ETAPA_4_OBSERVABILIDAD.md). No se usan otelgin/otelhttp en esta primera versión: la instrumentación manual restringe los atributos exportados. La tabla siguiente conserva el diseño objetivo.

**Implementado en la etapa 14 (11/11/2026, D-93):** Prometheus lee los `/metrics` del gateway (requests por clase de respuesta, duración y estado de cada servicio), Benefits (eventos y envíos a MELT), Booking (caché), booking-indexer (retraso del índice), notification-worker y RabbitMQ (mensajes por cola y DLQ). Grafana aprovisiona el tablero «Metal Fitness — recorrido y salud» (`127.0.0.1:3000`). Tres alertas: `ServicioCaido`, `MensajesEnDLQ` y `MetricasNoDisponibles`; la jornada de fallas agregó `ServicioDegradado` (D-100). Ver [ETAPA_14_OBSERVABILIDAD.md](entrega-final/ETAPA_14_OBSERVABILIDAD.md).

**Trazas completas (15/11/2026, D-101):** gateway, Booking (con sus dos instancias), Members y Benefits exportan trazas a Jaeger. El middleware común genera spans de servidor para `/api/v1`, `/internal/v1` y las cuentas de partners con la ruta como plantilla (`/api/v1/bookings/{id}/cancel`), nunca con identificadores; los clientes HTTP entre servicios propagan solo `traceparent`. Booking agrega spans de PostgreSQL (cada transacción idempotente, búsqueda, marcas y revocaciones), Redis (con `cache.hit`) y OpenSearch. Un rechazo de negocio no se marca como error. `asistencia.registrada` guarda el `traceparent` en el outbox (migración 004 de Booking) y el consumidor de Benefits continúa la traza: un ingreso por DNI y sus 500 puntos se ven en una sola traza. Ver [TRAZAS.md](entrega-final/TRAZAS.md). Pendiente: Loki.

| Señal | Instrumentación | Pipeline | Visualización |
|---|---|---|---|
| Trazas | OTel SDK Go (`otelgin`, `otelhttp`, instrumentación manual en publicación/consumo AMQP y SQL) | OTLP → OTel Collector → Jaeger | Jaeger UI y Grafana |
| Métricas | OTel SDK (RED por endpoint, latencia de dependencias, tamaño de outbox pendiente, mensajes en DLQ, reintentos) | OTLP → Collector → Prometheus | Grafana |
| Logs | `log/slog` en JSON a stdout con `trace_id`, `span_id`, `correlation_id` | Collector (filelog / Docker) → Loki | Grafana (enlace log ↔ traza) |

La traza atraviesa la frontera asíncrona: el productor guarda `traceparent` en el outbox y el consumidor continúa la traza desde el envelope.

**Dashboards iniciales:** salud por servicio (RED), reservas (aceptadas/rechazadas por motivo), outbox (pendientes, antigüedad), mensajería (lag por cola, DLQ), API de partners (requests, 4xx/5xx, idempotencia).

---

## 12. Convenciones transversales

### 12.1 Errores — RFC 7807 (`application/problem+json`)

```json
{
  "type": "https://gym.local/problems/sin-cupo",
  "title": "Sin cupo",
  "status": 409,
  "detail": "La clase 3f1c… no tiene lugares disponibles.",
  "instance": "/api/v1/reservas",
  "code": "SIN_CUPO",
  "correlation_id": "6b1e…"
}
```

| `code` | HTTP | Regla SPEC |
|---|---|---|
| `VALIDACION` | 400 | §9 |
| `NO_AUTENTICADO` / `SIN_PERMISO` | 401 / 403 | RN-30 |
| `CONFLICTO_IDENTIDAD` | 409 | Club §2/12: vínculo externo o evento incompatible con el anterior |
| `NO_ENCONTRADO` / `CUENTA_NO_ENCONTRADA` | 404 | RN-26 |
| `MEMBRESIA_NO_VIGENTE` | 422 | RN-12 |
| `CLASE_NO_FUTURA` / `CLASE_CANCELADA` | 422 | RN-12 |
| `SIN_CUPO` | 409 | RN-14 |
| `RESERVA_DUPLICADA` | 409 | RN-13 |
| `TURNO_MUSCULACION_DIARIO` | 409 | RN-39 |
| `SUPERPOSICION_RESERVA` | 409 | RN-40 |
| `PLAZO_CANCELACION_VENCIDO` | 422 | RN-17 |
| `VENTANA_ASISTENCIA_CERRADA` | 422 | RN-19 |
| `ASISTENCIA_YA_REGISTRADA` | 409 | RN-21 |
| `TRANSICION_INVALIDA` | 409 | §7 |
| `TRANSICION_MEMBRESIA_INVALIDA` | 409 | §7.1, RN-04/RN-06 (implementado en Members) |
| `SOLAPAMIENTO_MEMBRESIA` | 409 | RN-02 (nombre del diseño inicial; Members implementa `MEMBRESIAS_SUPERPUESTAS`) |
| `MEMBRESIAS_SUPERPUESTAS` | 409 | RN-02 (implementado en Members) |
| `MEMBRESIA_NO_ENCONTRADA` | 404 | HU-03 a HU-05 (implementado en Members) |
| `PERSONA_DUPLICADA` | 409 | RN-33, CA-01.2 (diseñado en [users.v1](api/users.v1.md)) |
| `ASIGNACION_DUPLICADA` | 409 | SPEC §9, asignación vigente repetida ([users.v1](api/users.v1.md)) |
| `SUPERPOSICION_PROFESOR` | 409 | RN-08, CA-07.4 ([booking.v1](api/booking.v1.md)) |
| `ACTIVIDAD_CON_HISTORIAL` | 409 | CA-06.6, D-107: eliminar una actividad que ya tuvo reservas o asistencias; se inactiva en su lugar ([booking.v1](api/booking.v1.md)) |
| `TOPE_MENOR_A_RESERVAS` | 409 | CA-06.5, D-105: bajar el tope de una actividad por debajo de las reservas de una clase futura ([booking.v1](api/booking.v1.md)) |
| `GIMNASIO_CERRADO` | 422 | S-02, CA-07.1b, D-104: horario en domingo o que un sábado termina después de las 14:00 ([booking.v1](api/booking.v1.md)) |
| `PROFESOR_CON_CLASES_FUTURAS` | 409 | RN-34, CA-02.3: baja de un profesor con clases futuras PROGRAMADA ([users.v1](api/users.v1.md), D-99) |
| `USUARIO_INACTIVO` | 422 | D-36, ingreso de una persona dada de baja ([booking.v1](api/booking.v1.md)) |
| `SIN_RESERVA_PARA_HORARIO` | 422 | D-39, CA-22.3 ([booking.v1](api/booking.v1.md)) |
| `SIN_NUTRICIONISTA` | 422 | CA-33.2 ([training.v1](api/training.v1.md)) |
| `SALDO_INSUFICIENTE` | 422 | RN-23 |
| `BENEFICIO_NO_DISPONIBLE` | 422 | RN-24 |
| `CONFLICTO_IDEMPOTENCIA` / `OPERACION_EN_CURSO` | 409 | RN-15, RN-27 |
| `METODO_NO_PERMITIDO` | 405 | Infraestructura (router común) |
| `LIMITE_EXCEDIDO` | 429 | Gateway |
| `ERROR_INTERNO` | 500 | Infraestructura (pánico recuperado; nunca expone detalles) |
| `DEPENDENCIA_NO_DISPONIBLE` | 502 (gateway → servicio) / 503 (servicio → dependencia) | §6.1 |
| `TIMEOUT` | 504 | Gateway |

Implementación común: `pkg/problem`. Los errores de la API pública de partners usan su propio catálogo en inglés (ADR-008).

### 12.2 Nombres

| Elemento | Convención | Ejemplo |
|---|---|---|
| Términos de dominio | Español, según el glosario del SPEC, sin tildes en identificadores | `Reserva`, `Membresia`, `CuentaBeneficios` |
| Términos técnicos | Inglés | `Repository`, `Handler`, `Publisher` |
| Endpoints públicos | `/api/v1/<recurso-plural>` en inglés, kebab-case (ver §5.2) | `/api/v1/bookings` |
| Endpoints internos | `/internal/v1/<recurso>`; el gateway nunca los expone | `/internal/v1/alumnos/{id}/vigencia` |
| Header de correlación | `X-Correlation-ID` | — |
| JSON | snake_case | `fecha_vencimiento` |
| Eventos | `<entidad>.<participio>` en minúscula | `asistencia.registrada` |
| Tablas / colecciones | snake_case plural | `movimientos_puntos` |
| Variables de entorno | `UPPER_SNAKE`, prefijo del servicio | `BOOKING_DB_DSN` |
| Fechas y horas | RFC 3339 en UTC en APIs/eventos; reglas de negocio evaluadas en America/Argentina/Buenos_Aires | `2026-10-07T22:00:00Z` |

### 12.3 Endpoints comunes de todo servicio

Todo proceso Go (servicios, indexer, worker y gateway) expone:

| Endpoint | Responde | Uso |
|---|---|---|
| `GET /health/live` | `200 {"status":"alive","checks":{}}` mientras el proceso atienda | Liveness |
| `GET /health/ready` | `200` si las dependencias críticas responden (`ready` o `degraded`); `503` si falla una crítica (`not_ready`) | Readiness, healthcheck de Docker Compose y `/api/v1/status` |
| `GET /metrics` | *(etapa de observabilidad)* | Prometheus |

Cuerpo de `/health/ready`, implementado en `pkg/health` (cada `health.Check` es crítico por defecto; `Partial: true` lo marca como parcial). Cada servicio declara sus controles a medida que incorpora cada dependencia. Es un informe de estado, no un error RFC 7807:

```json
{
  "status": "degraded",
  "checks": {
    "postgres": { "status": "up", "critical": true, "latency_ms": 3 },
    "redis": { "status": "down", "critical": false, "latency_ms": 2000, "error": "timeout" }
  }
}
```

Una dependencia es **crítica** cuando el proceso no puede cumplir su responsabilidad principal sin ella. Una dependencia **parcial** afecta solo funciones concretas: se informa como `degraded`, pero el proceso continúa recibiendo tráfico. El endpoint afectado aplica su política propia (`503`, degradación de la respuesta, reintento o DLQ). Liveness nunca consulta dependencias externas.

| Proceso | Dependencias críticas | Dependencias parciales |
|---|---|---|
| members-service | PostgreSQL | RabbitMQ, Redis y booking-service (solo para dar de baja a un profesor, D-99) |
| booking-service | Ninguna con la caché de búsquedas u OpenSearch activos; PostgreSQL si no hay ninguno de los dos | PostgreSQL (con caché u OpenSearch: la búsqueda sigue y reservar falla cerrado con 503, D-100), members-service, OpenSearch, RabbitMQ y Redis |
| booking-indexer | RabbitMQ y OpenSearch | PostgreSQL, usado solo para reindexado completo |
| benefits-service | PostgreSQL | members-service, RabbitMQ y Redis |
| training-service | MongoDB | members-service |
| notification-worker | MongoDB y RabbitMQ | SMTP |
| api-gateway | Ninguna | Redis y servicios de destino; su estado agregado está en `/api/v1/status` |

La caída de RabbitMQ en un productor no impide confirmar escrituras locales porque el evento queda en el outbox. La caída de Redis hace bypass de las cachés hacia la fuente; el rate limiting general falla abierto y el login falla cerrado conforme a §5.3. La caída de members impide las operaciones que necesitan validar membresía, asignación o alumno, pero no retira por completo a booking, benefits o training. OpenSearch afecta las búsquedas de clases y SMTP mantiene los mensajes para reintento.

`GET /api/v1/status` (gateway) consulta en paralelo el `/health/ready` de cada proceso. Devuelve `200` cuando todos están `ready` o `degraded`, y `503` si alguno está `not_ready` o `unreachable`:

```json
{
  "status": "ready",
  "checked_at": "2026-10-07T20:00:00Z",
  "services": [
    { "name": "members-service", "status": "ready", "latency_ms": 3, "checks": { "postgres": "up" } }
  ]
}
```

Estados por servicio: `ready`, `degraded`, `not_ready` (respondió 503) o `unreachable` (no respondió). El estado global es `degraded` si al menos un servicio lo está y ninguno está `not_ready` o `unreachable`. Por ser un endpoint público, **no** reenvía los mensajes de error internos de cada dependencia. Detalle en [ADR-007](adr/ADR-007-cache-autorizacion-disponibilidad.md).

---

## 13. Estructura del monorepo

```text
/
├── SPEC.md                         # Especificación funcional (fuente de verdad del negocio)
├── README.md
├── CONTRIBUTING.md
├── CLAUDE.md
├── Makefile                        # make up | down | logs | ps | test | lint | fmt | tidy | mock-up | contract-lint
├── go.work                         # Workspace Go: un módulo por servicio + gateway + pkg
├── .env.example                    # Variables del stack local (cp .env.example .env)
├── .golangci.yml                   # golangci-lint v2, compartido
├── .github/
│   └── workflows/                  # ci.yml (vet, golangci-lint, tests, build web) y contract.yml
├── gateway/                        # api-gateway (módulo Go propio)
│   ├── cmd/gateway/
│   ├── internal/{config,proxy,status,middleware,server}/
│   └── Dockerfile
├── services/
│   ├── members-service/            # CAPAS
│   │   ├── cmd/api/
│   │   ├── internal/{config,handler,service,repository,model}/
│   │   ├── migrations/             # (etapa de usuarios)
│   │   └── Dockerfile
│   ├── booking-service/            # HEXAGONAL + CQRS
│   │   ├── cmd/{api,indexer}/
│   │   ├── internal/
│   │   │   ├── config/
│   │   │   ├── domain/             # entidades, value objects, reglas, errores (solo stdlib, sin tags)
│   │   │   ├── application/        # casos de uso + puertos de ENTRADA
│   │   │   ├── ports/              # puertos de SALIDA (repositorios, members, outbox, reloj…)
│   │   │   └── adapters/{http,postgres,…}/   # amqp, opensearch, members, outbox a medida que se necesiten
│   │   ├── migrations/             # (etapa de clases y reservas)
│   │   └── Dockerfile              # una imagen con los binarios booking-service y booking-indexer
│   ├── benefits-service/           # HEXAGONAL (misma forma que booking, sin indexer)
│   ├── training-service/           # CAPAS (repository sobre MongoDB)
│   └── notification-worker/
│       ├── cmd/worker/
│       └── internal/{config,consumer,mailer,store}/
├── pkg/                            # Librerías técnicas compartidas (NUNCA lógica de dominio)
│   ├── config/                     # lectura de variables de entorno con errores acumulados
│   ├── logger/                     # slog JSON con service y correlation_id
│   ├── correlation/                # X-Correlation-ID: middleware, context y propagación saliente
│   ├── problem/                    # RFC 7807
│   ├── health/                     # /health/live y /health/ready
│   ├── httpx/                      # router Gin base (correlation, access log, recovery, 404/405)
│   └── httpserver/                 # servidor HTTP con graceful shutdown
│                                   # (más adelante: events, outbox, idempotency, httpclient, observability)
├── web/                            # React + Vite + TypeScript (nginx en el contenedor)
├── deploy/
│   ├── docker-compose.yml          # stack local completo
│   ├── docker-compose.mock.yml     # solo el mock de Prism del contrato de partners
│   ├── postgres/init/              # crea members_db, booking_db, benefits_db con un usuario cada una
│   ├── mongo/init/                 # crea un usuario por base (training_db, notifications_db)
│   └── …                           # (más adelante: rabbitmq/, traefik/, opensearch/, observability/)
├── docs/
│   ├── ARCHITECTURE.md
│   ├── adr/
│   ├── api/                        # OpenAPI interno por servicio
│   ├── contracts/                  # Contrato operativo v2, contrato histórico v1, guía y reglas Spectral
│   └── events/                     # JSON Schema de cada evento
└── tests/
    ├── load/                       # scripts k6
    └── e2e/                        # flujos E2E del SPEC §11 contra el stack levantado
```

**Módulos Go:** un `go.mod` por servicio, por `gateway/` y por `pkg/`, unidos con `go.work`. Cada `go.mod` de servicio referencia `pkg` con `replace ../../pkg`, así la imagen Docker compila sin `go.work`. Un servicio no puede importar `internal/` de otro. El patrón de cada servicio está en [ADR-002 v2](adr/ADR-002-v2-patrones-internos.md).

---

## 14. Distribución de componentes

### 14.1 Local (Docker Compose, `make up`)

`deploy/docker-compose.yml`, con las variables de `.env` (copia de `.env.example`). Todos los contenedores tienen healthcheck y cada uno espera a sus dependencias con `depends_on: condition: service_healthy`; `make up` usa `--wait` y termina cuando todo está *healthy*. Solo el gateway (8080) y el web (5173) se publican en todas las interfaces; el resto se publica en `127.0.0.1` para depurar.

| Contenedor | Imagen / build | Puerto host | Réplicas | ¿En el compose? |
|---|---|---|---|---|
| `web` | build `web/`: Vite compila estáticos, nginx los sirve | 5173 | 1 | Sí |
| `api-gateway` | build `gateway/` | 8080 | 1 | Sí |
| `members-service` | build | 127.0.0.1:8081 | 1 | Sí |
| `booking-service` y `booking-service-2` | build | 127.0.0.1:8082 y 127.0.0.1:8087 | 2, balanceadas por el gateway | Sí |
| `booking-indexer` | misma imagen que booking, entrypoint `/app/booking-indexer` | 127.0.0.1:8086 (health, métricas) | 1 | Sí; consumidor con `BOOKING_INDEXER_ENABLED` (etapa 8) |
| `benefits-service` | build | 127.0.0.1:8083 | 1 | Sí |
| `training-service` | build | 127.0.0.1:8084 | 1 | Sí |
| `notification-worker` | build | 127.0.0.1:8085 (health, métricas) | 1 | Sí, consume `membresia.activada` |
| `postgres` | postgres:16-alpine | 127.0.0.1:5432 | 1 (3 bases, 3 usuarios) | Sí |
| `mongo` | mongo:7 (standalone con usuarios por base) | 127.0.0.1:27017 | 1 | Sí |
| `redis` | redis:7-alpine (con contraseña) | 127.0.0.1:6379 | 1 | Sí: control de tráfico del gateway y caché de Booking |
| `rabbitmq` | rabbitmq:3-management | 127.0.0.1:5672 / 15672 | 1 | Sí: eventos con reintentos y DLQ; métricas por cola en 15692 |
| `benefits-mock` | stoplight/prism:5.15.10 (contrato de partners) | 4010 | 1 | Sí |
| `opensearch` | opensearch 2.17.1 (perfil `search`) | 127.0.0.1:9200 | 1 | Sí, etapa 8 (local) |
| `mailpit` | axllent/mailpit:v1.20 | 127.0.0.1:8025 (UI) | 1 | Sí, con el perfil `identity` (correo de activación y bienvenida de Members) |
| `otel-collector`, `jaeger` | versiones fijadas en Compose | Jaeger UI 16686 (loopback) | 1 c/u | Sí, primera traza del flujo mínimo; memoria local |
| `prometheus`, `grafana` | prom/prometheus:v2.55.1, grafana/grafana:11.3.0 | 127.0.0.1:9090 / 127.0.0.1:3000 | 1 c/u | Sí, etapa 14: métricas, tablero aprovisionado y alertas |
| `loki` | — | — | — | No; los logs se consultan con `make logs` |

Requisitos: ~8 GB de RAM y **al menos 15 GB libres en disco** para imágenes y builds cuando el stack esté completo (hoy, con el esqueleto, alrededor de 6 GB).

### 14.2 Nube

El requisito externo es que **otros grupos puedan consumir la API de puntos** por
una URL pública.

**Decisión vigente (D-75, [ADR-021](adr/ADR-021-despliegue-vercel.md)):** la capacidad
compartida y el acceso del usuario se publican en **Vercel**, en
`https://metalfitness-club.vercel.app`. Reemplaza a la VM de Oracle Cloud (D-41),
que no llegó a crearse. La guía paso a paso está en
[docs/deploy/VERCEL_CLUB.md](deploy/VERCEL_CLUB.md).

```mermaid
flowchart LR
    partner["Partner externo"] -->|"HTTPS /partner-api/v2"| gw
    user["Navegador"] -->|"HTTPS / y /api/v1"| edge
    subgraph vercel["Proyecto Vercel"]
        edge["Ruteo de Vercel"] --> web["web (Vite estático)"]
        edge --> gw["gateway"]
        gw --> benefits["benefits"]
        gw --> members["members"]
        benefits -->|"registro externo"| reg["members-registration<br/>(sin ruta pública)"]
        worker["members-worker<br/>(Daemon)"] -->|"fulfill"| benefits
    end
    benefits --> pgb[("PostgreSQL gestionado<br/>base benefits")]
    members & reg & worker --> pgm[("PostgreSQL gestionado<br/>base members")]
    worker -->|"SMTP STARTTLS"| smtp["Proveedor SMTP"]
```

| Aspecto | Detalle |
|---|---|
| Qué se expone a Internet | El ruteo de Vercel por HTTPS: la SPA, `/api/**` y `/partner-api/**` al gateway |
| Qué queda privado | Benefits, Members y `members-registration` (solo por bindings internos), las bases y los secretos |
| Qué no está en la nube | RabbitMQ, Redis, OpenSearch, Collector y Jaeger; booking, training y notification-worker |
| Costo | La estimación fechada de la [etapa 7](entrega-2/COSTOS_ENTREGA_2.md) corresponde a Oracle en São Paulo y queda como historia; el costo del plan de Vercel y del PostgreSQL gestionado debe verificarse en sus paneles |
| Alternativa descartada | VM de Oracle con Docker Compose (D-41): paridad con local, pero la VM no existía y exigía operar servidor, TLS y firewall |

---

## 15. Limitaciones conocidas y deuda técnica

| # | Limitación | Impacto | Mitigación prevista |
|---|---|---|---|
| L-01 | **Una sola instancia de PostgreSQL** para tres bases. | Punto único de falla y recursos compartidos; aislamiento lógico, no físico. | Usuarios y permisos por base; ninguna consulta cruzada. Separar instancias es cambiar DSN. |
| L-02 | **Dependencia síncrona booking → members** para reservar y carrera con una cancelación concurrente. | Si members cae, no se reserva. Una reserva puede confirmarse transitoriamente mientras se propaga una cancelación. | Timeout de 800 ms, un reintento y circuit breaker (D-102); falla cerrada; evento de cancelación, revocación local y bloqueo transaccional compartido por alumno para converger y liberar el cupo (implementado, D-98). |
| L-03 | **Ocupación eventualmente consistente** en los listados (OpenSearch). | Un listado puede mostrar "1 disponible" cuando ya no hay. | La reserva valida contra Postgres y devuelve `SIN_CUPO`; lag objetivo < 2 s. |
| L-04 | **Puntos por asistencia con demora** (asincrónicos). | El alumno puede no ver los puntos inmediatamente. | Lag objetivo < 5 s; reintentos + DLQ monitoreada. |
| L-05 | **Entrega de email no transaccional.** Si el worker muere entre enviar por SMTP y registrar `ENVIADO`, el reintento puede duplicar el correo. | El alumno puede recibir más de una copia en una ventana de falla. | Una notificación lógica por membresía/tipo, trazabilidad de intentos y riesgo explícito en RN-05 y ADR-005 v2. |
| L-06 | **Gateway, Redis, RabbitMQ y OpenSearch en instancia única.** | Puntos únicos de falla. | Aceptado para el alcance del TP; booking es el único servicio replicado para demostrar balanceo. Si Redis cae, la búsqueda sigue contra la fuente; si cae PostgreSQL, se sirve la copia vencida de Redis (ADR-007 v2). |
| L-07 | **JWT sin revocación.** Un usuario dado de baja o cuyo rol cambió conserva los claims anteriores hasta que vence el token. | Hasta 15 min de acceso residual, salvo operaciones que además consultan estado o permisos vigentes. | Vida corta; nueva autenticación para renovar identidad; estado y relaciones vigentes se verifican en operaciones sensibles. |
| L-08 | **Confianza por red interna** (sin mTLS ni firma de cabeceras entre servicios). | Un proceso comprometido dentro de la red privada puede falsificar identidad. En desarrollo, una llamada directa desde el host puede hacer lo mismo. | En producción el ruteo de Vercel es la única entrada pública (ADR-021) y los servicios solo se alcanzan por bindings internos. Puertos loopback solo para diagnóstico local. mTLS queda fuera de v1. |
| L-09 | **Outbox por polling.** | Latencia de hasta ~500 ms y carga constante sobre Postgres. | Índice parcial sobre pendientes; CDC queda como mejora futura. |
| L-10 | **Sin orden garantizado** de eventos con 2 instancias de booking. | Un `clase.actualizada` viejo podría llegar tarde. | Campo `version` por clase; el indexer descarta versiones menores. |
| L-11 | **Procesos programados en servicios replicados** (ausencias automáticas, vencimientos). | Doble ejecución. | `pg_advisory_lock` por job. |
| L-12 | **Sin registro de esquemas** de eventos. | Rupturas de contrato detectadas tarde. | JSON Schema en `docs/events/` + tests de contrato en CI. |
| L-13 | **Más dependencias síncronas hacia members** (asignaciones desde training, datos de alumnos desde booking), agregadas para cumplir RN-30 y HU-21. | members concentra más tráfico; su caída rechaza las operaciones que necesitan autorización y degrada los listados. | Timeout, un reintento y circuit breaker (implementados, D-102); autorización sin caché y falla cerrada; listados degradan a IDs sin nombre. |
| L-14 | **Stack local pesado** (~8 GB de RAM, 15 GB de disco). | Máquinas modestas pueden no levantarlo completo. | Perfil reducido sin observabilidad cuando esta se agregue; Dockerfiles con caché de módulos compartida. |
| L-15 | **MongoDB standalone** (ADR-003 prevé un replica set de 1 nodo). | Sin transacciones multi-documento. | Ninguna operación las necesita todavía; se pasa a replica set cuando un caso de uso lo requiera. |
| L-16 | **El balanceo vive en el gateway**, que es una sola instancia (L-06). | Mientras se detecta una caída (10 a 15 s) fallan algunas solicitudes a la instancia caída; si el gateway cae, no hay entrada. | Aceptado para el alcance del TP (ADR-012 v3). |
| L-17 | **Healthchecks de compose sobre `/health/ready`**. | Si una dependencia crítica cae, Docker marca el proceso *unhealthy* (no lo reinicia); una dependencia parcial produce estado `degraded`. | Es lo esperado: el detalle se ve en `/api/v1/status` y solo se retira tráfico cuando falla la capacidad principal. |
| L-18 | **Acreditaciones y penalizaciones no son conmutativas.** Dos operaciones concurrentes pueden dejar saldo 400 o 500 según cuál se aplique primero. | El resultado no se deduce solo de la fecha del hecho. | Bloqueo de cuenta, secuencia creciente y fechas de hecho/aplicación diferenciadas; orden auditable según ADR-004. |
| L-19 | **La nube no replica el entorno local** (ADR-021). Vercel no tiene RabbitMQ, Redis, OpenSearch ni Collector/Jaeger. | En producción no hay trazas ni rate limiting del gateway; la evidencia de observabilidad es local. | Límites y cuota por integración en PostgreSQL (ADR-016); evaluar observabilidad gestionada si se exige en la nube. |
| L-20 | **Llamadas cruzadas Benefits ↔ Members** en el registro externo (ADR-022). | Acopla la disponibilidad de ambos servicios para registrar; en Vercel obliga a una segunda instancia de Members. | Recibo durable, reintento idempotente por `eventId`; reemplazar la vuelta por un evento cuando exista la mensajería. |
| L-21 | **(Resuelta en las etapas 5 y 6.) Outbox sin publicador.** Members guarda eventos de membresías y correo, pero nada los publica en RabbitMQ; Members envía su correo por SMTP directo en lugar de notification-worker. | No hay todavía un evento de dominio consumido con DLQ (requisito del TP). | Etapa de mensajería: relay del outbox, consumidor idempotente, reintentos y DLQ. |
| L-22 | **Validación del ledger recorre el historial** de la cuenta en cada escritura (trigger `verificar_ledger`). | El costo de acreditar crece con la cantidad de movimientos; fue el límite observado en la etapa 7 (ADR-013 v2). | Medir y, si hace falta, validar de forma incremental conservando las invariantes. |
| L-23 | **Integración continua bloqueada.** GitHub Actions no inicia por un problema de facturación de la cuenta desde el 06/11/2026. | Los PR se integran sin checks automáticos. | Verificación local documentada ([VALIDACION_LOCAL_GITHUB.md](VALIDACION_LOCAL_GITHUB.md)) hasta resolver la cuenta. |
| L-24 | **Producción desplegada desde la CLI**, sin integración con Git. | La versión publicada puede diferir de `main`. | Publicar desde la rama aprobada y registrar el commit desplegado antes de cada demostración. |
| L-25 | **Dependencia de un proveedor externo con arranque en frío** (MELT en Render, ~25 s). | Los puntos MELT llegan con demora; si la persona no tiene cuenta queda pendiente de registro. | Entrega en segundo plano, timeout de 40 s, reintentos con la misma referencia y reconsulta cada 2 min (ADR-009 v2). La asistencia y el ledger local nunca dependen de MELT. |
| L-26 | **Observabilidad parcial.** Sin Loki ni Alertmanager; Members y training sin `/metrics` propios; Training y notification-worker no exportan trazas; los eventos generados por triggers o procesos programados (`clase.actualizada`, `inasistencia.registrada`) y los de Members no llevan `traceparent`. | Los logs se consultan con `make logs`; esas operaciones se reconstruyen por `correlation_id`. | Trazas de gateway, Booking, Members y Benefits implementadas el 15/11/2026, incluida la que cruza el broker por `asistencia.registrada` (D-101). La disponibilidad de los demás se mide desde el gateway (`gateway_upstream_up`). |
| L-27 | **Clave del proveedor compartida por privado.** `BENEFITS_MELT_PARTNER_KEY` vive solo en `.env`. | Si se filtra, un tercero podría acreditar puntos a nombre del gimnasio. | No se versiona ni se registra en logs; pedir a MELT que la rote después de la evaluación. |
| L-28 | **El pico sobre una clase se serializa** en el bloqueo de su fila (`FOR UPDATE`), que garantiza el cupo. | 100 reservas simultáneas a una clase tardan hasta 1,8 s (p95), unos 16 ms por reserva en serie; ninguna réplica lo acorta. | Aceptado: es el costo de la invariante (RN-12); siempre 30 de 30 confirmadas. Cola de espera evaluada y no recomendada (ADR-013 v3). |
| L-29 | **Al saturarse el equipo, la caché de búsqueda puede no leerse** (timeout de Redis de 100 ms). | La búsqueda va a la fuente; si OpenSearch no responde en 2 s, 503. Medido: 0,07 % con 100 usuarios en la mezcla. | Fallar rápido es lo diseñado; dimensionar CPU propia para gateway y OpenSearch si se despliega el stack (ADR-013 v3, B). |

---

## 16. Índice de ADR

| ADR | Tema | Estado |
|---|---|---|
| [ADR-000](adr/ADR-000-plantilla.md) | Plantilla | — |
| [ADR-001](adr/ADR-001-limites-de-servicios.md) | D1 — Límites de servicios | Aceptado |
| [ADR-002 original](adr/ADR-002-patrones-internos.md) | D2 — Patrón interno de cada servicio | Reemplazado por ADR-002 v2 |
| [ADR-002 v2](adr/ADR-002-v2-patrones-internos.md) | D2 — Capas y Hexagonal; precisión de dependencias, puertos y adaptadores | Aceptado |
| [ADR-003](adr/ADR-003-persistencia.md) | D3 — Persistencia por servicio (versión inicial) | Aceptado |
| [ADR-004](adr/ADR-004-orden-movimientos-puntos.md) | D4 — Orden y atomicidad inicial | Reemplazado por ADR-004 v2 |
| [ADR-004 v2](adr/ADR-004-v2-saldo-ledger.md) | D4 — Orden, atomicidad y suma íntegra del ledger | Aceptado; créditos y ledger implementados, reversión pendiente |
| [ADR-005 original](adr/ADR-005-comunicacion.md) | D5 — Comunicación síncrona y asíncrona | Reemplazado por ADR-005 v2 |
| [ADR-005 v2](adr/ADR-005-v2-comunicacion.md) | D5 — Comunicación y garantías entre servicios | Aceptado |
| [ADR-006](adr/ADR-006-seguridad.md) | Seguridad — decisión adicional (etiqueta corregida el 09/11/2026; D6 del TP es búsqueda) | Aceptado; JWT, roles y bcrypt implementados en CB-03 |
| [ADR-007](adr/ADR-007-cache-autorizacion-disponibilidad.md) | D7 — Caché, autorización y disponibilidad degradada | Aceptado; ampliado por ADR-007 v2 |
| [ADR-007 v2](adr/ADR-007-v2-cache-busqueda-clases.md) | D7 — Caché de búsqueda de clases con copia vencida si cae la fuente | Propuesto (D-95, corrección pedida por la cátedra); implementado y verificado el 14/11/2026 |
| [ADR-008](adr/ADR-008-contrato-propio.md) | D8 — Contrato propio inicial | Reemplazado por ADR-008 v2 |
| [ADR-008 v2](adr/ADR-008-v2-errores-gateway-partners.md) | D8 — Contrato 1.1.0 con errores del gateway | Reemplazado por ADR-008 v3 |
| [ADR-008 v3](adr/ADR-008-v3-fecha-cuenta-sin-movimientos.md) | D8 — Contrato 1.1.1, fecha de cuenta sin movimientos | Aceptado; flujo mínimo implementado |
| [ADR-009](adr/ADR-009-consumo-proveedor.md) | D9 — Adaptación de la capacidad externa | Reemplazado por ADR-009 v2 |
| [ADR-009 v2](adr/ADR-009-v2-acreditacion-melt.md) | D9 — Acreditación en MELT por asistencia desde Benefits | Aceptado; validado contra MELT real con la clave (202 con enlace de registro) |
| [ADR-010](adr/ADR-010-resiliencia-benefits.md) | D10 — Diseño inicial de resiliencia | Reemplazado por v2 |
| [ADR-010 v2](adr/ADR-010-v2-resiliencia-validada.md) | D10 — Presupuestos y recuperación idempotente | Aceptado; ejercicio de etapa 6 validado |
| [ADR-011](adr/ADR-011-observabilidad-v1.md) | D11 — Diseño inicial de observabilidad | Reemplazado por v2 |
| [ADR-011 v2](adr/ADR-011-v2-observabilidad-local.md) | D11 — Primera traza y memoria local | Aceptado; primera traza implementada; métricas, tablero y alertas agregados por D-93 |
| [ADR-012](adr/ADR-012-balanceo-booking.md) | D12 — Balanceo inicial | Reemplazado por ADR-012 v2 |
| [ADR-012 v2](adr/ADR-012-v2-estabilidad-health-checks.md) | D12 — Balanceo con verificaciones consecutivas (3 fallos / 2 éxitos) | Política vigente; herramienta (Traefik) reemplazada por ADR-012 v3 |
| [ADR-012 v3](adr/ADR-012-v3-balanceo-en-gateway.md) | D12 — Balanceo de Booking en el gateway con la política 3/2 | Aceptado (D-96); implementado y verificado el 15/11/2026 |
| [ADR-013](adr/ADR-013-capacidad-costos.md) | D13 — Plan inicial de capacidad/costos | Reemplazado por v2 |
| [ADR-013 v2](adr/ADR-013-v2-capacidad-costos-medidos.md) | D13 — Mediciones y costos fechados | Aceptado; evidencia local y límites en etapa 7 |
| [ADR-013 v3](adr/ADR-013-v3-capacidad-flujo-principal.md) | D13 — Capacidad del flujo principal y alternativa de escalado | Propuesto (D-97); medido el 15/11/2026 |
| [ADR-014](adr/ADR-014-busqueda-clases.md) | D6 — Búsqueda de clases | Aceptado; implementado en la etapa 8 y precisado por D-87 |
| [ADR-015](adr/ADR-015-bloqueo-idempotencia-en-curso.md) | D4/D8 — Bloqueo por clave y operación en curso | Aceptado; implementado |
| [ADR-016](adr/ADR-016-politicas-eventos-integraciones.md) | Club — Permisos, presupuesto y evento | Propuesto en detalles técnicos; CB-02 validada localmente, revisión pendiente |
| [ADR-017](adr/ADR-017-registro-identidad-activacion.md) | Club — Identidad, activación y correo | Propuesto; CB-03 validada localmente con JWT según ADR-006; revisión pendiente |
| [ADR-018](adr/ADR-018-contrato-club-ampliado.md) | D8 — Extensión compatible del Club | Propuesto; OpenAPI 1.4.0 local, superado por ADR-008 v4 para la capacidad exportada |
| [ADR-008 v4](adr/ADR-008-v4-capacidad-operativa-club.md) | D8 — Contrato v2.0.0: registro, créditos, saldo y movimientos | Aceptado (D-76); publicado en Vercel |
| [ADR-019](adr/ADR-019-experiencia-web-movimiento-progresivo.md) | Adicional — Experiencia web y movimiento progresivo | Propuesto; sin implementar |
| [ADR-020](adr/ADR-020-membresias-independientes.md) | Club — Membresías con historial independiente del ledger | Propuesto; implementado en CB-04 y precisado por D-77 |
| [ADR-021](adr/ADR-021-despliegue-vercel.md) | Adicional — Publicación en Vercel con PostgreSQL gestionado | Aceptado (D-75); reemplaza D-41 |
| [ADR-022](adr/ADR-022-registro-externo-members-benefits.md) | D1/D5 — Llamadas cruzadas Benefits ↔ Members en el registro externo | Propuesto; documenta el diseño implementado |
| [ADR-023](adr/ADR-023-cupos-en-vivo-sse.md) | Bonus D-40 — Cupos en vivo con Server-Sent Events | Implementado el 16/11/2026 (D-103); revisión pendiente |

### Decisión del TP → ADR

| Decisión del enunciado | Qué se decidió | ADR vigente | Estado al 15/11/2026 | Evidencia |
|---|---|---|---|---|
| D1 — Límites de los servicios | Gateway + 5 servicios por capacidad de negocio; cada uno dueño de su base | [ADR-001](adr/ADR-001-limites-de-servicios.md), [ADR-022](adr/ADR-022-registro-externo-members-benefits.md) | Implementado | Sección 4; ningún servicio consulta la base de otro |
| D2 — Arquitectura interna | Capas en Members y Training; Hexagonal en Booking y Benefits | [ADR-002 v2](adr/ADR-002-v2-patrones-internos.md) | Implementado | `internal/domain/architecture_test.go` en Booking y Benefits |
| D3 — Persistencia | PostgreSQL por servicio; MongoDB en Training y notificaciones; Redis; OpenSearch | [ADR-003](adr/ADR-003-persistencia.md) | Implementado | Tests de integración con testcontainers; [etapa 10](entrega-final/ETAPA_10_TRAINING.md) |
| D4 — Consistencia y concurrencia | Cupo, unicidad y saldo garantizados por la base; ledger ordenado; `Idempotency-Key` | [ADR-004 v2](adr/ADR-004-v2-saldo-ledger.md), [ADR-015](adr/ADR-015-bloqueo-idempotencia-en-curso.md) | Implementado | Tests concurrentes de reservas ([etapa 4](entrega-final/ETAPA_4_BOOKING.md)) y del ledger |
| D5 — Comunicación | HTTP síncrono con timeout; eventos con outbox, consumo idempotente, reintentos y DLQ | [ADR-005 v2](adr/ADR-005-v2-comunicacion.md) | Implementado | E2E `-messaging` y `-attendance` ([etapa 5](entrega-final/ETAPA_5_MENSAJERIA.md), [etapa 6](entrega-final/ETAPA_6_BOOKING_BENEFITS.md)) |
| D6 — Búsqueda | OpenSearch con alias, indexer versionado y reindexado sin pausa; texto parcial por prefijo de palabra | [ADR-014](adr/ADR-014-busqueda-clases.md), D-87, D-95 | Implementado | E2E `-search`; retraso medido ~1 s ([etapa 8](entrega-final/ETAPA_8_BUSQUEDA.md)); [corrección](entrega-final/CORRECCION_BUSQUEDA.md) |
| D7 — Caché | Catálogo de actividades y páginas de búsqueda de clases en Redis; nunca permisos ni vigencias | [ADR-007](adr/ADR-007-cache-autorizacion-disponibilidad.md), [ADR-007 v2](adr/ADR-007-v2-cache-busqueda-clases.md), D-88, D-95 | Implementado y medido | Medición A/B/A/B con control ([etapa 9](entrega-final/ETAPA_9_CACHE.md)); búsqueda con PostgreSQL apagado ([corrección](entrega-final/CORRECCION_BUSQUEDA.md)) |
| D8 — Contrato propio | API de partners v2.0.0 en Vercel | [ADR-008 v4](adr/ADR-008-v4-capacidad-operativa-club.md) | Publicado | `make contract-lint`; smoke `scripts/smoke-club-vercel.ps1` |
| D9 — Consumo del proveedor | 100 puntos en MELT por asistencia, en segundo plano con anticorrupción | [ADR-009 v2](adr/ADR-009-v2-acreditacion-melt.md), D-92 | Implementado y validado contra MELT real | Test de contrato; [etapa 13](entrega-final/ETAPA_13_MELT.md) |
| D10 — Resiliencia | Timeouts, reintentos idempotentes, fallas parciales sin retirar el proceso | [ADR-010 v2](adr/ADR-010-v2-resiliencia-validada.md) | Implementado | [POSTMORTEM.md](POSTMORTEM.md); caídas en los E2E; Redis caído en la etapa 12 |
| D11 — Observabilidad | Logs JSON correlacionados, trazas OTel, métricas, tablero y alertas | [ADR-011 v2](adr/ADR-011-v2-observabilidad-local.md), D-93 | Implementado: trazas de gateway, Booking, Members y Benefits, también a través del broker (D-101); Loki pendiente (L-26) | [Etapa 14](entrega-final/ETAPA_14_OBSERVABILIDAD.md), [TRAZAS.md](entrega-final/TRAZAS.md), [jornada de fallas](POSTMORTEM.md) |
| D12 — Balanceo | Dos instancias de Booking balanceadas por el gateway con chequeos 3/2 | [ADR-012 v3](adr/ADR-012-v3-balanceo-en-gateway.md), D-96 | Implementado y verificado el 15/11/2026 | Reparto 50/50 y caída provocada en [ETAPA_12_BORDE.md](entrega-final/ETAPA_12_BORDE.md) |
| D13 — Capacidad y costos | Mediciones de carga con k6: partners de Benefits y flujo principal de búsqueda y reservas; alternativa de escalado con costos fechados | [ADR-013 v2](adr/ADR-013-v2-capacidad-costos-medidos.md), [ADR-013 v3](adr/ADR-013-v3-capacidad-flujo-principal.md), D-97 | Medido localmente el 15/11/2026; alternativa propuesta, costos del 16/10/2026 a reverificar | [CARGA_D13.md](entrega-final/CARGA_D13.md); `go run tests/load/run-flujo.go` |

La revisión de la Entrega 2 se registra en [REVISION_ETAPA_1.md](REVISION_ETAPA_1.md), incluyendo patrones de acceso de Benefits y la traducción de los errores 502/504 del gateway ya implementada con el formato público. Las propuestas no cambian las decisiones aceptadas ni acreditan implementación.

### Experiencia web futura (06/11/2026)

ADR-019 está propuesto: conservar la aplicación actual y definir movimiento
progresivo localizado con fallback estático, sin nuevas capas justificadas solo
por el efecto visual. Brief y etapas FD-01–05 en docs/PLAN_DISENO_FRONTEND.md.
D-71 confirma el pedido; D-72 contiene parámetros propuestos, no aprobados.
