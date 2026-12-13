---
name: praxis-security-lfpdppp-readiness-audit
description: Auditoría de seguridad fintech, privacidad LFPDPPP/PII, PWA/mobile readiness y preparación de producción en Google Cloud Run + Turso + Resend para Praxis.
---

# Praxis — Auditoría de Seguridad, Privacidad (LFPDPPP) y Readiness de Producción

## Objetivo
Verificar la postura de seguridad de la app fintech, el cumplimiento real de la LFPDPPP y la preparación operativa del despliegue en **Google Cloud Run + Turso + Resend** antes de abrir acceso a usuarios reales.

## Alcance obligatorio
- **Seguridad Auth/API:** `apps/backend/internal/modules/accounts/**`, `internal/platform/access/**`, `internal/app/{app,account_erasure,static}.go`, `cmd/api/main.go`, handlers de todos los módulos y `payments/presentation/webhook.go`.
- **Privacidad y PWA:** `PrivacyNoticeModal.tsx`, `AuthLayout.tsx`, `ProfileView.tsx`, `apps/frontend/index.html`, `apps/frontend/public/**`.
- **Despliegue:** `Dockerfile`, `.env.example`, `docs/deployment-cloudrun.md`, `apps/backend/internal/platform/database/libsql.go`, `smtp_mailer.go`.

## Checklist de evaluación

### 1. Autenticación, Sesiones, CSRF e IDOR
- Evaluar resistencia a fuerza bruta de PIN de 6 dígitos: algoritmo KDF (Argon2id o PBKDF2 ≥ 600k), pepper de servidor, rechazo de PINs triviales, atomicidad SQL del contador de fallos y rate limiting por IP.
- Verificar cookies (`HttpOnly`, `SameSite`, `Secure`, prefijo `__Host-`, TTL/inactividad, rotación) y re-autenticación por PIN en acciones críticas (cambio de CLABE, borrado de cuenta).
- Verificar protección **CSRF** (`Sec-Fetch-Site`/`Origin`/token) en todos los endpoints mutantes autenticados por cookie.
- Comprobar aislamiento multi-tenant (IDOR) y prevención de enumeración de cuentas en `signup`, `login`, `pin-recovery` y `onboarding`.

### 2. Webhooks, Cabeceras HTTP y Protección de PII
- Auditar firma Standard Webhooks (`hmac.Equal`, ventana replay, `MaxBytesReader`, fail-closed sin secreto, cero PII en respuesta `200`, validación de monto, y **no loguear el payload crudo de `bank.account.updated`** porque incluye `clabe` completa).
- Verificar cumplimiento **sin custodia de fondos** (`pey.mx/legal`): impedir `PAYMENT_LINK` sin `bankAccountId` en entornos multi-contratista con una sola `PEY_API_KEY`.
- Verificar cabeceras HTTP de seguridad (`CSP`, `HSTS`, `X-Frame-Options`, `X-Content-Type-Options`, `Referrer-Policy`, `Permissions-Policy`, `Cache-Control: no-store` en `/api/*`).
- Rastrear posibles fugas de CLABE (18 dígitos), códigos OTP o PII en logs (`LogMailer`, `sqlite_repository.go`), `localStorage`, URLs `wa.me` o respuestas API.

### 3. Cumplimiento LFPDPPP
- Contrastar el Aviso de Privacidad (`PrivacyNoticeModal.tsx`) contra los Art. 8, 15, 16 y 32 LFPDPPP: responsable real, domicilio, correo ARCO, encargados y transferencias (Pey, Turso, Google Cloud, Resend), retención de CLABE en Pey, consentimiento expreso registrado y borrado atómico/ARCO de clientes.

### 4. Mobile/PWA y Cloud Run + Turso + Resend Readiness
- Revisar `index.html` (`viewport-fit=cover`, `title`, `theme-color`, `manifest`, iconos `public/`) y que `static.go` no devuelva `index.html` para assets inexistentes (`.ico`, `.png`, `.js`).
- Verificar arranque **fail-closed** en producción (nunca caer silenciosamente a BD en memoria ni a `LogMailer` con OTPs en Cloud Logging), graceful shutdown real (`BaseContext` + espera a `server.Shutdown`), timeouts de `SMTPMailer`, y compatibilidad de `StartBankRefresh`/migraciones con escalado en Cloud Run.

## Formato de salida
Entregar puntuación global (`/10`), hallazgos `P0`/`P1`/`P2` con `archivo:línea`, escenario de explotación/fallo, remediación exacta y matriz de controles aprobados/fallidos.
