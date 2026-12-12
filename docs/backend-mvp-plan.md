# Plan del backend para el MVP

Mapa de lo que falta en `apps/backend` para cerrar el MVP descrito en [workflow.md](workflow.md) y [dashboard-api.md](dashboard-api.md). Se trabaja de abajo hacia arriba: cada fase solo depende de fases terminadas. Cada módulo es dueño de sus datos y de sus `definitions/`; los demás leen por puertos públicos.

## Decisiones de producto

| Tema | Decisión |
|---|---|
| Cobro vs. intento | Un **cobro** es la deuda; puede tener varios **intentos** en Pey (QR o link). Si un QR vence (360 s), vence el intento; el cobro sigue pendiente. |
| Estado del cobro | `pending` · `paid` · `cancelled`. "Vencido" se deriva de `dueDate` (sin `dueDate` nunca vence). `GET/POST /api/payments` mantiene `PENDING_PAYMENT` / `SETTLED` / `CANCELLED` como presentación del mismo estado. |
| Pago parcial | Fuera del MVP: cualquier webhook de pago marca el cobro pagado. |
| Cancelar | Solo local (Pey no tiene API de cancelación). Un pago tardío por webhook lo pasa a `paid`. |
| Editar | Concepto y vencimiento mientras esté `pending`; monto solo sin pago en proceso, e invalida el intento activo. Todo cambio usa `version` (409 `version_conflict`). |
| Método al pagar | Webhook CoDi → `codi`; webhook de payment link → `card`; manual → `cash` / `transfer` / `other`. |
| Recordatorios | El backend registra el recordatorio y devuelve enlace `wa.me` + mensaje; no envía nada. Espera de 24 h entre recordatorios; sin recordatorios automáticos. |
| Clientes | Bandera `archived`; activo = no archivado. Cobros sin cliente guardado cuentan en totales, no en la tabla de clientes. |
| Planes | `free` por defecto (máximo 5 clientes activos); `pro` solo por bandera administrativa, sin cobro. |
| Dashboard MVP | `charges`, `charges/{id}`, `customers`, `customers/{id}`, `summary`, `activity`. `trend` y SSE `/events` después del MVP. |
| Webhooks | Con Pey activo se rechazan webhooks sin firma; ventana de 5 min para `webhook-timestamp`. |
| Privacidad | Solo endpoint para eliminar la cuenta (LFPDPPP). Sin notificaciones de pago (solo dashboard). |
| Almacenamiento | SQLite en el disco del contenedor por ahora (en Cloudflare se borra al dormir o redesplegar). Persistencia real (D1 / Turso / Postgres) es un refactor posterior. |

## Fases

### Fase 0 · Plataforma
- [x] **0.1** Webhooks de Pey: exigir firma cuando Pey está activo; rechazar `webhook-timestamp` fuera de ±5 min.
- [x] **0.2** Migraciones versionadas en `internal/platform/database` (tabla `schema_migrations` por módulo) para agregar columnas sin `ALTER` ad hoc.

### Fase 1 · Clientes (`clients`)
- [x] **1.1** `archived` + `POST .../clients/{id}/archive` y `/unarchive`; las listas excluyen archivados por defecto.
- [x] **1.2** `clients.Directory.List` devuelve solo activos (lo usan cobros y el límite del plan); `Find` incluye `Archived`. Los cobros nuevos a un cliente archivado responden 422.

### Fase 2 · Ciclo de vida del cobro (`payments`) — núcleo del MVP
- [x] **2.1** Modelo: cobro (`status`, `version`, `paid_method`, `paid_at`, `cancelled_at`, `updated_at`, `last_reminder_at`) + tabla `payment_attempts` (método, `pey_id`, link/QR, `expires_at`, estado). Migrar los cobros existentes a cobro + 1 intento.
- [x] **2.2** Bitácora `payment_events` (creado, editado, pagado, cancelado, recordatorio) escrita en la misma transacción que cada cambio. Fuente única para actividad e historial.
- [x] **2.3** Webhook: marca intento + cobro pagado con su método; pago tardío sobre `cancelled` → `paid`.
- [x] **2.4** Acciones: cancelar, pago manual, editar (con `version`), recordar (24 h), nuevo intento (`POST /api/payments/{id}/attempts`). Recordar e intentos tienen ruta en `/api/payments`; cancelar, pago manual y editar se publican en las rutas del dashboard (3.6).
- [x] **2.5** Vencimiento del intento derivado de `expires_at` (sin procesos en segundo plano).

### Fase 3 · Dashboard (`dashboard`, sin almacenamiento propio)
- [x] **3.1** Puertos de lectura sobre `payments` y `clients`.
- [x] **3.2** `GET /charges`, `GET /charges/{id}` (con historial).
- [x] **3.3** `GET /customers`, `GET /customers/{id}` (saldo por cliente, standing).
- [x] **3.4** `GET /summary` (KPIs, ahorro en comisiones, deudores).
- [x] **3.5** `GET /activity`.
- [x] **3.6** `PATCH /charges/{id}`, `POST .../manual-payment`, `POST .../cancel` delegando en `payments`.

### Fase 4 · Plan y privacidad
- [x] **4.1** Plan del negocio (`free` / `pro`) y límite de 5 clientes activos en `clients`.
- [x] **4.2** `DELETE /api/auth/account`: borra grupos, cobros, clientes, alta y cuenta por los puertos de cada módulo. La cuenta demo responde 403. Pey no ofrece borrado de la cuenta bancaria remota.

### Después del MVP
Quedó en el código: `GET /trend`, SSE `/events`, notas y etiquetas, grupos y cobros programados, pagos parciales, refresco en segundo plano del estado de Pey, y Turso cuando `DATABASE_URL` está definida.

Cada fase actualiza `docs/openapi.json` con lo que expone. El frontend se implementa aparte con ese contrato.
