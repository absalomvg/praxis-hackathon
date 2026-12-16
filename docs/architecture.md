# Arquitectura por módulos y dominio

El punto de partida es un monolito modular: una API desplegable y una aplicación web. Los módulos representan capacidades del negocio, no categorías técnicas globales. `onboarding` en Go y `dashboard` en frontend son los primeros ejemplos; futuros dominios, como proyectos o contratos, tendrán sus propias carpetas cuando existan requisitos reales.

## Dependencias

Dentro de cada módulo:

```text
presentation ──> application ──> domain
infrastructure ───────────────> domain / puertos de application
index ──> composición e inyección de adaptadores
```

- El dominio no importa React, net/http, HTTP, base de datos ni contratos de transporte.
- Los casos de uso dependen de interfaces y reciben sus adaptadores por inyección.
- La presentación interpreta entradas y traduce resultados al contrato externo.
- La infraestructura implementa acceso a servicios y almacenamiento.
- `index.ts` / `index.tsx` / `module.go` es la API pública y el punto de composición del módulo. Otros módulos y la aplicación importan desde ahí, sin acceder a carpetas internas.
- Un módulo no consulta directamente tablas ni repositorios de otro dominio. La colaboración se hace mediante una API pública explícita; los ciclos se resuelven en la composición de la aplicación.

Estas reglas son convenciones de revisión; todavía no hay un verificador automático de dependencias entre capas.

## Frontend y backend

Los módulos de ambas aplicaciones comparten vocabulario, pero sus modelos evolucionan de forma independiente. El frontend mantiene modelos para las necesidades de la interfaz y usa un gateway para obtener datos. El backend concentra las reglas de negocio y los casos de uso. El módulo web de contratistas resuelve una consulta y onboarding incorpora una escritura; agrega casos de uso en `application` cuando aparezcan transformaciones o flujos de negocio.

`@platform/contracts` contiene exclusivamente declaraciones TypeScript de DTO de la API. Los adaptadores convierten estos DTO a modelos locales. No compartir entidades, repositorios, secretos ni código del servidor con el navegador. Los tipos no validan datos en tiempo de ejecución: al incorporar endpoints de escritura, agregar esquemas de validación HTTP y reglas en el dominio.

Evitar carpetas globales como `services`, `controllers` o `models` que mezclen dominios. Crear `shared` solo cuando exista una utilidad técnica reutilizada por varios módulos; no trasladar allí lógica de negocio para resolver dependencias.

## Agregar un dominio

1. Crear `modules/<dominio>` en la aplicación que lo necesite.
2. Definir sus modelos e invariantes en `domain`.
3. Agregar casos de uso y puertos sin dependencias de frameworks.
4. Implementar los adaptadores necesarios y la presentación.
5. Componer las dependencias y exportar su API desde `index`.
6. Registrar el módulo en la composición de la aplicación.
7. Compartir DTO solo si existe comunicación entre aplicaciones.
8. Probar las reglas relevantes y la integración HTTP con adaptadores inyectados.

## Sustituir la persistencia

Implementar `domain.Repository` del módulo onboarding con una base de datos y pasar el adaptador a `onboarding.Register` desde la composición. El caso de uso y las rutas no necesitan conocer el motor de almacenamiento. Cada módulo será dueño de su persistencia y sus migraciones.

Hay dos adaptadores: memoria (por defecto, usado en las pruebas de rutas) y SQLite (`infrastructure/sqlite_repository.go`), que se activa con `DATABASE_PATH` desde `cmd/api`. Los cambios de esquema son migraciones versionadas (`database.Migrate`): cada módulo declara su lista en su repositorio SQLite y la tabla `schema_migrations` guarda la versión aplicada por módulo. Cada versión corre una sola vez y dentro de una transacción. `accounts`, `clients`, `payments`, `onboarding` y `groups` ya las usan (su versión 1 es idempotente para bases anteriores). `internal/platform/database` abre la conexión local con el driver Go puro `modernc.org/sqlite`, sin CGO. Si `DATABASE_URL` está definida, `cmd/api` abre un solo libSQL remoto (Turso) con `github.com/tursodatabase/libsql-client-go` y lo comparte entre onboarding, accounts, clients, payments y groups; el token va en `TURSO_AUTH_TOKEN` o en la URL y no se imprime en el log. Sin `DATABASE_URL`, cada módulo sigue en su archivo local (`app.db`, `clients.db`, `payments.db`, `groups.db`).

## Módulo accounts y acceso transversal

`internal/modules/accounts` administra cuentas (correo + teléfono + PIN de 6 dígitos con PBKDF2-SHA256), sesiones (`kobrala_session` en cookie `HttpOnly` guardada como hash SHA-256), verificación de correo, bloqueo por intentos fallidos y recuperación de PIN. La política de arranque es estricta. `AUTH_MODE=demo` no siembra una cuenta ni abre un inicio de sesión sin PIN.

`DELETE /api/auth/account` borra la cuenta autenticada. Si ya tiene contratista, `internal/app` llama antes a los puertos públicos, en este orden: grupos y cobros programados, cobros (intentos y bitácora), clientes (también archivados) y alta (negocio y cuenta bancaria local). Una fila marcada como demo, si quedara de una base anterior, responde 403 `demo_protected` y tampoco puede iniciar sesión. No hace falta correo verificado: una cuenta recién creada también puede borrarse. Pey no tiene API para borrar la cuenta bancaria remota, así que esa llamada no sale. Las filas de `pey_webhooks` son idempotencia global y se conservan.

Para que `onboarding` y `dashboard` exijan sesión y propiedad 1:1 sin acoplarse a `accounts`:
- `internal/platform/access` define el tipo técnico `Principal` y la interfaz `Guard` (`Session` y `Contractor`).
- `onboarding` define el puerto `domain.Owners` (`Claimable`, `Claim`), implementado por `accounts/application/Owners`.
- `dashboard` recibe `access.Guard` en `dashboard.Register` para proteger sus rutas.

## Backend Go

El backend usa un módulo Go independiente (`apps/backend/go.mod`); sus dependencias externas de almacenamiento son `modernc.org/sqlite` y el cliente libSQL. `cmd/api` inicia el servidor; `internal/app` compone los módulos. Cada módulo vive en `internal/modules/<domain>` y expone `Register` en su raíz. Dominio y aplicación no dependen de HTTP. La memoria se protege con mutex para peticiones concurrentes y devuelve copias de los datos.

El contrato público se documenta en `docs/openapi.json`; los DTO TypeScript de `packages/contracts` deben mantenerse alineados con los tipos JSON de Go. No hay generación automática de clientes. Las pruebas HTTP verifican creación, recuperación, obligatoriedad y respuestas de error.

## Módulo dashboard

`internal/modules/dashboard` es el tablero del microempresario (`contractor` en el código): vistas de lectura y acciones para actualizar sus cobros, todas bajo `/api/contractors/{contractorId}/dashboard`. El contrato completo está en `docs/dashboard-api.md`. No tiene almacenamiento propio: lee otros módulos mediante puertos (`domain.ProfileSource`, `ChargesSource`, `CustomersSource`, `ChargeCommands`) implementados con sus API públicas. Sirve perfil, resumen, tendencia, cobros, clientes, actividad en vivo, y las acciones de editar, pago manual y cancelar; las escrituras delegan en `payments`, dueño de los efectos en pey. `GET /trend` arma la serie con los cobros y los eventos `payment_received`. `GET /events` emite `dashboard.activity` desde esa misma bitácora.

`internal/modules/groups` es dueño de los grupos y de los cobros programados, bajo `/api/contractors/{contractorId}/groups` y `.../schedules`. No guarda clientes ni cobros: los miembros se leen de `clients` y `POST .../schedules/{id}/run` crea los cobros en `payments`.

Las rutas, los parámetros y los mensajes son constantes en `presentation/contract.go`; los valores enumerados son tipos con constantes en `domain` y se reflejan como `enum` en OpenAPI y como uniones literales en TypeScript. Al agregar un valor, actualizar los tres lugares.
