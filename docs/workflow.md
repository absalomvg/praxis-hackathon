# Flujo funcional y módulos de pagos

Este documento define el flujo completo de la plataforma en tres etapas (`Stage 1`, `Stage 2` y `Stage 3`), alineado con la [arquitectura modular](architecture.md) del monorepo (`apps/backend`, `apps/frontend` y `packages/contracts`).

En esta iteración se soportan dos modalidades de cobro en `api.pey.mx`:
- **`PAYMENT_LINK`** (`POST /payment-link/create`): enlace de cobro alojado para enviar por WhatsApp, correo electrónico o copiar enlace.
- **`CODI_QR`** (`POST /codi/qr`): código QR CoDi dinámico para cobro presencial desde pantalla.

---

## 1. Diagrama general de flujo (Stages 1, 2 y 3)

```mermaid
flowchart TD
    subgraph S1["STAGE 1 · Welcome & Onboarding (implementado en /api/onboarding)"]
        W["Welcome Screen\nPropuesta de valor (0% comisión CoDi)"] --> OB_FORM["Formulario de Onboarding:\n• Nombre y Profesión\n• Negocio, Giro y RFC / Régimen Fiscal\n• 1.er Cliente (Nombre, Teléfono, Email)"]
        OB_FORM --> VALID{"¿Validación HTTP 422 / 201?"}
        VALID -- "Error 422" --> ERR["Muestra errores por campo en español"]
        ERR --> OB_FORM
        VALID -- "201 Created" --> PEY_BA["Registro de cuenta destino en pey\n(POST /bank-account → bankAccountId + clabeLast4)"]
        PEY_BA --> FIRST_CHARGE["Guía en Dashboard: Haz tu 1.er cobro"]
    end

    subgraph S2["STAGE 2 · Creación y entrega del cobro (Payments)"]
        FIRST_CHARGE --> REQ["Solicitar pago (Request Payment)\nSelecciona Cliente + Concepto + Monto (centavos)"]
        DASH_CTA["Acción rápida 'Nuevo cobro' o Asistente"] --> REQ
        REQ --> METHOD{"Método de cobro\n(paymentMethod)"}

        METHOD -- "PAYMENT_LINK" --> LNK["POST /payment-link/create\nGenera URL de pago en pey"]
        LNK --> LNK_SEND["Compartir enlace por:\n• WhatsApp (wa.me)\n• Correo electrónico\n• Copiar link"]

        METHOD -- "CODI_QR" --> QR["POST /codi/qr\nGenera QR CoDi dinámico"]
        QR --> QR_UI["Muestra QR en pantalla\npara escaneo presencial"]
    end

    subgraph S3["STAGE 3 · Dashboard, conciliación y recordatorios"]
        LNK_SEND --> PENDING["Cobro en estado PENDING_PAYMENT\n• Fila en tabla con badge 'Pendiente'\n• Suma al saldo pendiente del cliente (Per Client Balance)"]
        QR_UI --> PENDING

        PENDING --> PAID{"¿Pago completado?"}
        PAID -- "Webhook firmado de pey" --> WH["POST /api/webhooks/pey\n(standardwebhooks)"]
        WH --> SETTLED["Actualiza estado a SETTLED ('Pagado')\n• Incrementa total cobrado\n• Descuenta saldo pendiente del cliente"]

        PAID -- "Sigue pendiente" --> REM["Acción en tabla: Recordar (MSJ Reminder)\nReenvía enlace por WhatsApp o correo"]
        REM --> PENDING
    end
```

---

## 2. Secuencia entre Frontend, Backend Go y `api.pey.mx`

```mermaid
sequenceDiagram
    autonumber
    actor P as Contratista / Profesional
    participant Web as Frontend (React + Vite)
    participant API as Backend (Go net/http)
    participant Pey as api.pey.mx (Payment Link / CoDi QR)
    actor C as Cliente

    Note over P,C: Flujo A: Creación del cobro (Payment Link o CoDi QR)
    P->>Web: Selecciona cliente, concepto y monto; elige PAYMENT_LINK o CODI_QR
    Web->>API: POST /api/payments (CreatePaymentIntentRequest)
    API->>Pey: POST /payment-link/create o POST /codi/qr (monto convertido a pesos)
    Pey-->>API: Devuelve paymentLinkUrl o qrString + id
    API-->>Web: 201 PaymentIntentDto (status = PENDING_PAYMENT)
    Web->>C: Comparte link por WhatsApp/correo o presenta QR en pantalla

    Note over P,C: Flujo B: Recordatorio de pago (MSJ Reminder)
    P->>Web: Filtra por "Pendientes" y pulsa "Recordar"
    Web->>API: POST /api/payments/{id}/remind
    API-->>Web: Actualiza contador de recordatorios y devuelve enlace/mensaje
    Web->>C: Abre WhatsApp o correo con el recordatorio y el Payment Link

    Note over P,C: Flujo C: Conciliación vía webhook
    C->>Pey: Realiza el pago desde el enlace o escaneando el QR CoDi
    Pey->>API: POST /api/webhooks/pey (firma standardwebhooks)
    API->>API: Verifica firma + idempotencia (webhook-id) + cambia estado a SETTLED
    API-->>Web: Dashboard refleja badge "Pagado" y actualiza saldo del cliente
```

---

## 3. Máquina de estados del cobro (`PaymentStatusDto`)

El cobro guardado tiene tres estados: `pending`, `paid` y `cancelled`. `GET` y `POST /api/payments` los presentan como `PENDING_PAYMENT`, `SETTLED` y `CANCELLED`. El tablero usa `pending`, `paid` y `cancelled`.

```mermaid
stateDiagram-v2
    [*] --> PENDING_PAYMENT: Crea cobro (PAYMENT_LINK, CODI_QR o CODI_PUSH)
    PENDING_PAYMENT --> PENDING_PAYMENT: Envía recordatorio (MSJ Reminder)
    PENDING_PAYMENT --> SETTLED: Webhook pey (cualquier pago)
    PENDING_PAYMENT --> CANCELLED: Cancelado por el contratista
    CANCELLED --> SETTLED: Webhook de pago tardío
```

**Vencido** no es un estado: es un cobro `pending` cuya `dueDate` es anterior a hoy en `America/Mexico_City`. El QR CoDi dura 360 segundos; al vencer expira el intento en Pey y el cobro sigue `pending`. Un pago parcial queda fuera del MVP: cualquier webhook de pago marca el cobro pagado. Un webhook tardío sobre un cobro cancelado lo pasa a pagado.

### Reglas de interfaz en el Dashboard (`Stage 3`)
1. **Badges semánticos (texto + color):**
   - `SETTLED` (`paid`) → `Pagado`
   - `PENDING_PAYMENT` (`pending`) → `Pendiente`
   - `pending` con fecha de vencimiento pasada → `Vencido`
   - `CANCELLED` (`cancelled`) → `Cancelado`
2. **Filtros de tabla:** `Todos`, `Pendientes`, `Completados` y `Vencidos`.
3. **Balance por cliente (`Per Client Balance`):** Calcula por cada cliente el monto total pagado (`settledAmountCents`) y el saldo pendiente (`pendingAmountCents`) a partir de sus cobros registrados.
4. **Representación monetaria:** Todos los montos en contratos e interfaz interna viajan en centavos enteros (`amountCents`) y se formatean con números tabulares (`font-variant-numeric: tabular-nums`).
