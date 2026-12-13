---
name: praxis-fullstack-tech-audit
description: Auditoría técnica full-stack para Praxis (contratos OpenAPI ↔ TypeScript ↔ Go, rendimiento y estado React, concurrencia Go, compatibilidad SQLite vs Turso/libSQL, SSE vs polling, escalabilidad a miles de usuarios y cobertura de pruebas).
---

# Praxis — Auditoría Técnica Full-Stack (Frontend & Backend)

## Objetivo
Detectar cuellos de botella de escalabilidad, bugs de concurrencia/runtime, deriva de contratos y deuda técnica en el monorepo React + TypeScript + Go + SQLite/Turso antes de escalar a miles de usuarios.

## Alcance obligatorio
- **Contratos:** `docs/openapi.json`, `packages/contracts/src/index.d.ts`, `docs/architecture.md`.
- **Frontend:** `apps/frontend/src/main.tsx`, `app/{App,router}.ts(x)`, `modules/**/infrastructure/*.ts`, `DashboardWorkspace.tsx`, `ChargeDeliveryPanels.tsx`, módulos no usados.
- **Backend:** `apps/backend/cmd/api/main.go`, `internal/app/**`, `internal/platform/database/**`, y todos los módulos `accounts`, `onboarding`, `clients`, `payments`, `groups`, `dashboard`.

## Checklist de evaluación

### 1. Alineación de Contratos y Arquitectura
- Contrastar `docs/openapi.json` y `packages/contracts/src/index.d.ts` contra los structs JSON y rutas reales en Go (campos faltantes, `nullable`, `additionalProperties`, códigos de error, `PATCH` con `null` vs omitido).
- Identificar módulos, endpoints o DTOs muertos/huérfanos (`modules/contractors`, `GET /api/contractors`, endpoints no consumidos).

### 2. Ingeniería y Rendimiento Frontend
- Auditar `useEffect` waterfalls y fan-out de peticiones HTTP (debounce en búsqueda, estabilidad de callbacks, cancelación con `AbortSignal` en todos los gateways).
- Verificar duplicidad entre SSE (`/dashboard/events`) y polling (`/api/payments`), race conditions, timers sin limpieza (`setTimeout`/`setInterval`), manejo de `null` en formateadores y presencia de `ErrorBoundary`.
- Revisar tamaño del bundle Vite, *code splitting* (`React.lazy`, import dinámico de `qrcode`) y paginación real con `nextCursor`.

### 3. Backend, Concurrencia y Compatibilidad Turso/libSQL
- Auditar `PRAGMA foreign_keys` en pools multi-conexión/libSQL remoto, serialización de migraciones en arranque concurrente (`migrate.go`), atomicidad de transacciones (`SettleByReference`, `account_erasure.go`) y propagación de `context.Context`.
- Detectar consultas N+1 (`groups/schedules`) y escaneos completos en RAM (`dashboard/*`, SSE `events_handler.go`).
- Revisar timeouts HTTP (`WriteTimeout` vs SSE y ejecuciones de lote), transporte HTTP hacia Pey (`MaxIdleConnsPerHost`, retries, logging de errores), y `recover()` en handlers y goroutines de fondo (`StartBankRefresh`).

### 4. Observabilidad y Cobertura de Pruebas
- Revisar errores tragados (`catch {}`), errores de BD convertidos en `404`, readiness real en `/api/health` (`db.PingContext`) y logging estructurado (`log/slog`).
- Mapear brechas críticas de pruebas unitarias/integración en Frontend y Backend.

## Formato de salida
Entregar puntuación técnica (`/10`), hallazgos `P0`/`P1`/`P2` con `archivo:línea`, causa raíz, impacto bajo carga y corrección concreta.
