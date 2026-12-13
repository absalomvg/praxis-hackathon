# Integración con `api.pey.mx` (CoDi® QR y CoDi® al celular)

Referencia técnica y operativa para el módulo de pagos del backend en Go (`apps/backend`) y los contratos compartidos (`packages/contracts`).

---

## 1. Modalidades de cobro activas

Todas las llamadas hacia `https://api.pey.mx` se realizan exclusivamente desde el backend (`apps/backend`) autenticadas con `Authorization: Bearer <PEY_API_KEY>`.

| Método (`PaymentMethodDto`) | Endpoint en `api.pey.mx` | Entrega al cliente | Uso principal |
| :--- | :--- | :--- | :--- |
| **`CODI_QR`** | `POST /codi/qr` | Devuelve `id` (IDC), `qrString` y `qrImage` para escanear desde la app bancaria. | Cobros presenciales al finalizar una visita, servicio o entrega (`0%` comisión). |
| **`CODI_PUSH`** | `POST /codi/pn` | Envía una solicitud de cobro CoDi® directa al celular de 10 dígitos (`phoneNumber`) del cliente en su app bancaria. | Cobros a distancia, grupos y cobros programados (`0%` comisión). |
| **`PAYMENT_LINK`** *(desactivado por defecto)* | `POST /payment-link/create` | Solo disponible si se habilita explícitamente `PEY_ALLOW_PAYMENT_LINKS=true` en despliegues de cuenta única. | Deshabilitado en modo multi-contratista porque `POST /payment-link/create` no acepta `bankAccountId` y contravendría las cláusulas de no custodia (`pey.mx/legal`). |

> **Regla monetaria:** El dominio y los contratos internos operan en **centavos enteros** (`amountCents`, por ejemplo `80000` para `$800.00 MXN`). Únicamente el adaptador HTTP de infraestructura hacia `api.pey.mx` convierte centavos a pesos (`amount = amountCents / 100`).

---

## 2. Especificación de endpoints de `api.pey.mx`

### 2.1 Payment Links (`POST https://api.pey.mx/payment-link/create`)

- **Cuerpo de petición (JSON):**
  - `amount` (`number`, obligatorio): importe en **pesos** (`> 0`).
  - `successUrl` (`string`, obligatorio): URL HTTPS de redirección tras completar el pago.
  - `backUrl` (`string`, obligatorio): URL HTTPS de redirección cuando el pagador regresa sin pagar.
  - `hasTip` (`boolean`, opcional): habilita propina opcional.
  - `clientReferenceId` (`string`, opcional, `<= 255` caracteres): identificador interno del cobro (`paymentIntent.id`).
  - `metadata` (`Record<string, string>`, opcional): hasta 50 pares clave-valor (`<= 500` caracteres por valor).
- **Operaciones complementarias:**
  - `POST /payment-link/update`: permite actualizar el monto mientras el enlace permanece en estado `pending`.
  - `GET /payment-link/:id`: consulta el estado y detalle del enlace.

### 2.2 Código QR CoDi (`POST https://api.pey.mx/codi/qr`)

- **Cuerpo de petición (JSON):**
  - `amount` (`number`, obligatorio): importe en **pesos** (`> 0` para monto fijo; `0` para monto abierto).
  - `concept` (`string`, obligatorio): descripción del cobro (`1..40` caracteres).
  - `expiration` (`number`, obligatorio): `0` (sin vencimiento) o entero `>= 360` segundos.
  - `numRef` (`string`, opcional): referencia numérica de `1` a `7` dígitos (`^\d{1,7}$`).
  - `bankAccountId` (`string`, opcional): ULID de la cuenta bancaria destino registrada en `pey`.
  - `metadata` (`Record<string, string>`, opcional): hasta 50 pares clave-valor.
- **Respuesta (`200 OK`):**
  ```json
  {
    "id": "01J...",
    "qrString": "{\"TYP\":19,...}",
    "qrImage": "data:image/png;base64,..."
  }
  ```
- **Nota de conciliación:** Cancelar un cobro localmente no invalida un QR ya emitido ante Banxico. Si llega un webhook de pago para un cobro cancelado, el cobro pasa a pagado (`SETTLED` en `/api/payments`). El vencimiento del QR (360 s) vence el intento, no el cobro: no hay un estado `EXPIRED` guardado.

### 2.3 Solicitud CoDi® al celular (`POST https://api.pey.mx/codi/pn`)

- **Cuerpo de petición (JSON):**
  - `amount` (`number`, obligatorio): importe en **pesos** (`> 0`).
  - `concept` (`string`, obligatorio): descripción del cobro (`1..40` caracteres).
  - `phoneNumber` (`string`, obligatorio): teléfono celular de 10 dígitos en México (`^\d{10}$`).
  - `expiration` (`number`, obligatorio): `0` o entero `>= 360` segundos.
  - `numRef` (`string`, opcional): referencia numérica de `1` a `7` dígitos.
  - `bankAccountId` (`string`, obligatorio en Praxis): ULID de la cuenta bancaria destino del contratista.
  - `metadata` (`Record<string, string>`, opcional): hasta 50 pares clave-valor.

### 2.4 Cuentas bancarias destino (`/bank-account`)

- `POST https://api.pey.mx/bank-account`: registra la CLABE de 18 dígitos del contratista/profesional (`alias`, `name`, `clabe`, `entity: "PERSON" | "BUSINESS"`, `taxId` opcional). La activación ante Banxico puede tomar hasta **5 días hábiles**.
- `GET https://api.pey.mx/bank-account/:id`: consulta el estado de activación ante Banxico (`codiStatus`: `"PENDING"` | `"PROCESSING"` | `"ACTIVE"` | `"ERROR"`).
- **Seguridad de datos:** No persistir ni registrar en logs la CLABE completa de 18 dígitos en la plataforma; conservar únicamente `peyBankAccountId` y los últimos 4 dígitos (`clabeLast4`).

### 2.5 Webhooks (`standardwebhooks`)

- Todas las notificaciones recibidas desde `pey` se verifican con el secreto `PEY_WEBHOOK_SECRET` siguiendo la especificación `standardwebhooks`.
- El encabezado `webhook-id` actúa como llave de idempotencia obligatoria para evitar procesar dos veces la misma notificación.
- `webhook-timestamp` debe estar a ±5 min del reloj del servidor; fuera de esa ventana se responde `401` (protege contra reenvíos).
- Con `PEY_API_KEY` configurada y sin `PEY_WEBHOOK_SECRET`, `/api/webhooks/pey` responde `503` a todo y el arranque registra un aviso: sin firma nadie puede marcar cobros como pagados. Solo sin `PEY_API_KEY` (desarrollo local) se aceptan notificaciones sin firma.
- **Eventos procesados:**
  - `codi.qr.payment_received` y `codi.pn.payment_received` (y `payment_link.payment_received` si `PEY_ALLOW_PAYMENT_LINKS=true`): concilia el cobro por `codiQrId`, `clientReferenceId` o `numRef` y responde sin exponer PII del cliente.
  - `bank.account.updated`: actualiza `codiStatus` del contratista en tiempo real cuando Banxico concluye la validación de la CLABE. El payload contiene la `clabe` completa y nunca se registra en logs ni se devuelve en la respuesta HTTP.

---

## 3. Reglas de seguridad y cumplimiento

1. **Sin custodia de fondos:** Los cobros se dirigen únicamente a la cuenta bancaria registrada del contratista (`bankAccountId`). La plataforma no concentra ni dispersa fondos de terceros (cláusulas 3.3, 5.2d y 5.4 de los términos de `pey`).
2. **Secretos solo en servidor:** `PEY_API_KEY` y `PEY_WEBHOOK_SECRET` se leen desde variables de entorno en `apps/backend` y nunca se exponen al cliente web ni a `packages/contracts`.
3. **Pruebas reales de bajo monto:** Dado que `api.pey.mx` opera sobre la red productiva de Banxico, las pruebas de extremo a extremo se ejecutan con montos de `$0.01 MXN` (`amountCents = 1`) sobre una cuenta con `codiStatus = "ACTIVE"`.
