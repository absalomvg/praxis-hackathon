---
name: praxis-fintech-flows-audit
description: Auditoría especializada en fintech y flujos de cobro end-to-end para Praxis (onboarding KYC/RFC/CLABE/CoDi vía Pey, confianza en dinero y comisiones, estados de pago QR/Link/Push, grupos, cobros programados, edge cases y recuperación de fallos). Usar antes de liberar cambios en onboarding, pagos, grupos o programados.
---

# Praxis — Auditoría Especializada en Fintech y Flujos de Cobro

## Objetivo
Verificar que todos los flujos de dinero, activación bancaria y cobranza de Praxis sean precisos, transparentes, idempotentes y resilientes para contratistas independientes en México.

## Alcance obligatorio
- **Frontend:** `apps/frontend/src/modules/onboarding/**`, `apps/frontend/src/modules/dashboard/presentation/{DashboardWorkspace,QuickChargeHome,ActiveChargeView,PaymentReceivedView,PaymentsListView,ChargeActionModal,ChargeDeliveryPanels,CustomersView,GroupsView,ScheduledChargesView,ProfileView}.tsx`, `apps/frontend/src/modules/dashboard/infrastructure/http-*.ts`.
- **Backend:** `apps/backend/internal/modules/{onboarding,payments,groups,clients}/application/**`, `domain/**`, `presentation/**`.

## Checklist de evaluación

### 1. Onboarding y Activación Bancaria (KYC / RFC / CLABE / CoDi)
- Medir *time-to-first-charge*: pasos y campos obligatorios antes del primer cobro; coherencia entre campos requeridos en onboarding vs directorio de clientes.
- Verificar el manejo visual y operativo de **todos** los estados `codiStatus`: `not_registered`, `PENDING`, `PROCESSING`, `ACTIVE`, `ERROR` y `bankReady=false`.
- Comprobar que `POST /api/onboarding/{id}/bank-account/retry` resuelve realmente fallos (`not_registered` / `ERROR`) y no devuelve `200 OK` silencioso sin efecto.
- Verificar recepción y procesamiento del webhook oficial `bank.account.updated` de Pey (sin loguear la `clabe` cruda) y que la UI comunique el plazo real de validación ante Banxico (**hasta 5 días hábiles**).
- Validar que el contratista recibe guía clara y CTA directo cuando `bankReady=false` antes de intentar cobrar.

### 2. Confianza, Dinero y Estados de Pago
- Verificar transparencia de montos (`MXN`, centavos sin redondeo silencioso, aviso preventivo por umbral Banxico CoDi de **`$8,000 MXN`** y MTU CNBV de **`1,500 UDIs` ≈ `$12,500–$13,000 MXN`**) y **comisiones por método** (`0% CoDi®` únicamente en CoDi QR/Push; jamás prometer 0% ni "Banxico" en pagos con tarjeta vía `PAYMENT_LINK`).
- **Regla anti-custodia (`pey.mx/legal` + `docs.pey.mx`):** confirmar que `POST /payment-link/create` no admite `bankAccountId`; no habilitar `PAYMENT_LINK` en modo multi-contratista bajo una sola API key para evitar concentración/custodia de fondos de terceros. Si se usa mono-comercio, parsear `transactions[].paymentMethod`, `amountBreakdown.fee` y estado `PARTIAL`.
- Verificar conciliación de múltiples pagos sobre el mismo `codiQrId` (por `transactionId`) y cumplimiento de continuidad/contingencia en efectivo + comprobantes trazables conforme a la **Ley de Economía Digital (`DOF 04/11/2026`)**.
- Revisar vigencia/expiración y renovación (`requestAttempt`) tanto en `CODI_QR` como en `CODI_PUSH`, y posibilidad de **reabrir QR o copiar enlace** desde `PaymentsListView` tras salir de `ActiveChargeView`.
- Verificar prevención de doble cobro: candados síncronos (`useRef`) + `disabled`, idempotencia en creación de cobros y confirmación explícita al cancelar sin tragar errores `409`.
- Evaluar fricción al registrar pagos manuales (efectivo/transferencia) mientras hay un intento CoDi vigente (`payment_in_progress`).

### 3. Grupos, Cobros Programados y Límites de Plan
- Comprobar si los cobros programados corren realmente de forma automática (scheduler/worker) o solo manual, y que la UI nunca prometa envíos automáticos/WhatsApp inexistentes.
- Auditar cobros a grupos y ejecuciones programadas frente a **fallos parciales** (miembro N falla) y prevención de cobros duplicados al reintentar.
- Verificar experiencia del tope de clientes en plan gratuito (5 clientes activos) antes de llenar el formulario.

### 4. Edge Cases, Estados Vacíos y Recuperación de Fallos
- Probar/trazar: 0 clientes, 0 cobros, 0 grupos, 0 programados, clientes archivados en grupos, paginación >50 registros.
- Verificar manejo de `401` (expiración de sesión en mutaciones y polling), `422` por campo en todos los modales, `409 version_conflict`, `502/503` de Pey y desconexión de red durante espera de pago.

## Formato de salida
Reportar calificación por dimensión (`/10`), hallazgos priorizados en **P0 (Bloqueante)**, **P1 (Importante)** y **P2 (Mejora)** con `archivo:línea`, problema concreto, impacto financiero/operativo y remediación exacta.
