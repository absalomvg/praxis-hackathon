---
name: praxis-ux-writing-esmx-audit
description: Auditoría de UX Writing y microcopy en español mexicano (es-MX) para usuarios no técnicos en Praxis (contratistas de oficios en México). Detecta jerga técnica/bancaria, fugas de inglés, promesas inexactas y genera tabla concreta de reescrituras archivo:línea.
---

# Praxis — Auditoría de UX Writing y Microcopy (es-MX)

## Público objetivo
Contratistas independientes y oficios en México (electricistas, plomeros, técnicos, pintores, carpinteros, jardineros) cobrando desde su celular de pie frente al cliente o por WhatsApp. El lenguaje debe ser **español mexicano cotidiano, directo, cálido y sin tecnicismos**.

## Alcance obligatorio
- **Frontend:** `apps/frontend/index.html`, `apps/frontend/src/app/App.tsx`, `apps/frontend/src/modules/{auth,onboarding,dashboard}/**/*.{ts,tsx}`.
- **Backend (mensajes visibles al usuario):** `apps/backend/internal/modules/*/definitions/*.go`, `domain/messages.go`, `presentation/contract.go` y respuestas de error `4xx`/`5xx`.

## Checklist de evaluación

### 1. Cero jerga técnica ni bancaria sin traducción
- Detectar y reemplazar términos internos/técnicos: `onboarding`, `webhook`, `API`, `cursor`, `versión`/`v1`, `lote`, `igualas`, `alta exprés`, `terminal de cobros`, `CoDi Push`, `Payment Link`, `Pey` (sin contexto), `LFPDPPP`/`ARCO` sin explicación llana.
- Explicar claramente `CLABE` (18 dígitos de la app del banco, no los 16 de la tarjeta) y `RFC`/régimen fiscal (aclarando cuándo es opcional).

### 2. Cero fugas de inglés ni enums crudos
- Revisar todos los mapas de etiquetas para enums backend (`not_registered`, `PENDING`, `PROCESSING`, `ACTIVE`, `ERROR`, `CODI_QR`, `PAYMENT_LINK`, `CODI_PUSH`, `weekly`, `monthly`, etc.) y sus fallbacks.
- Verificar `<html lang="es-MX">` y `<title>` con marca **Praxis** (no `"Plataforma de contratistas"`).
- Eliminar `email` donde el resto usa `correo electrónico`.

### 3. Veracidad funcional y financiera del copy
- Nunca prometer `0% comisión CoDi®` o `Banxico` cuando el cliente paga con tarjeta en un enlace de pago.
- Nunca prometer "envío automático por WhatsApp" si el sistema no envía mensajes automáticamente.
- Verificar textos enviados por WhatsApp (`wa.me`) y comprobantes: amables, profesionales, con nombre del negocio, divisa `MXN` y un enlace útil cuando aplica.

### 4. Consistencia de tono, errores accionables y confirmaciones
- Glosario canónico único: **Praxis**, **QR CoDi®**, **Enlace de pago**, **CoDi® al celular**, **correo electrónico**, tuteo consistente, elipsis tipográfica `…`, concordancia singular/plural (`1 pago` vs `2 pagos`).
- Verificar que todos los mensajes de error indiquen *qué pasó* y *qué hacer ahora* (sin reusar mensajes de "guardar" en errores de lectura).
- Exigir confirmaciones claras en acciones destructivas (cancelar cobro, archivar cliente, eliminar grupo/programación, eliminar cuenta).

## Formato de salida
Entregar evaluación ejecutiva (`/10`), hallazgos `P0`/`P1`/`P2` y una **Tabla de Reescrituras Concretas** (`archivo:línea` | `Copy actual` | `Propuesta es-MX` | `Por qué`).
