# Despliegue en Google Cloud Run + Turso + Resend

Esta guía describe cómo desplegar **Kobra.la** en **Google Cloud Run** (capa *Always Free* → escalado automático a miles de usuarios) usando el `Dockerfile` unificado de la raíz, **Turso (libSQL)** para persistencia y **Resend (SMTP :587)** para correos de verificación y recuperación de PIN.

## Arquitectura

- **Contenedor único (`Dockerfile` en la raíz):** compila el frontend React/Vite (`apps/frontend/dist`) y el binario Go estático (`CGO_ENABLED=0`), y los empaqueta en una imagen `distroless` (~25 MB).
- **Mismo origen HTTPS:** el servidor Go responde `/api/*` y sirve el SPA desde `STATIC_DIR=/web` con fallback a `index.html`. Esto permite que la cookie `kobrala_session` (`HttpOnly`, `SameSite=Lax`, `Secure`) funcione sin configuración de CORS.
- **SSE nativo:** `/api/contractors/{id}/dashboard/events` funciona con streaming HTTP de Cloud Run y reconexión automática por `Last-Event-ID`.
- **Seguridad por defecto:** la imagen inicia con `AUTH_MODE=strict` (sin cuenta demo, sin `devCode`, con bloqueo por intentos de PIN y verificación por correo).

---

## Paso 1: Crear la base de datos en Turso (Free Tier)

1. Crea una cuenta en [Turso](https://turso.tech) (o usa el CLI `turso auth login`).
2. Crea la base y el token de acceso:
   ```bash
   turso db create kobrala-prod --location dfw
   turso db show kobrala-prod --url
   turso db tokens create kobrala-prod
   ```
3. Guarda ambos valores:
   - `DATABASE_URL` (formato `libsql://...`)
   - `TURSO_AUTH_TOKEN`

---

## Paso 2: Configurar SMTP con Resend (Free Tier)

1. Crea una cuenta en [Resend](https://resend.com) (capa gratuita: 3,000 correos/mes, 100/día).
2. En **Domains**, agrega y verifica tu dominio propio (registros DNS SPF y DKIM) para poder enviar correos a cualquier usuario real.
3. En **API Keys**, genera una clave con permiso de envío (`re_...`).
4. Variables SMTP resultantes:
   - `SMTP_HOST=smtp.resend.com`
   - `SMTP_PORT=587`
   - `SMTP_USERNAME=resend`
   - `SMTP_PASSWORD=re_...`
   - `MAIL_FROM=Kobra.la <no-reply@tudominio.mx>`

---

## Paso 3: Preparar secretos en Google Cloud

Con `gcloud` autenticado y el proyecto seleccionado (`gcloud config set project <PROJECT_ID>`):

```bash
gcloud services enable run.googleapis.com cloudbuild.googleapis.com artifactregistry.googleapis.com secretmanager.googleapis.com
```

Crea los secretos en Secret Manager (sustituye los valores):

```bash
printf '%s' 'libsql://...' | gcloud secrets create KOBRALA_DATABASE_URL --data-file=-
printf '%s' 'eyJ...'       | gcloud secrets create KOBRALA_TURSO_TOKEN --data-file=-
printf '%s' 're_...'       | gcloud secrets create KOBRALA_SMTP_PASSWORD --data-file=-
printf '%s' '<pey_key>'    | gcloud secrets create KOBRALA_PEY_API_KEY --data-file=-
printf '%s' '<pey_whsec>'  | gcloud secrets create KOBRALA_PEY_WEBHOOK_SECRET --data-file=-
printf '%s' '<tick>'       | gcloud secrets create KOBRALA_SCHEDULE_TICK_SECRET --data-file=-
```

Asegúrate de otorgar el rol `roles/secretmanager.secretAccessor` a la cuenta de servicio que usa Cloud Run.

---

## Paso 4: Desplegar en Google Cloud Run (`us-central1` — Always Free)

Desde la raíz del repositorio:

```bash
gcloud run deploy kobrala \
  --source . \
  --region us-central1 \
  --allow-unauthenticated \
  --memory 256Mi \
  --cpu 1 \
  --concurrency 80 \
  --timeout 300 \
  --min-instances 0 \
  --max-instances 5 \
  --set-env-vars "AUTH_MODE=strict,PEY_API_URL=https://api.pey.mx,SMTP_HOST=smtp.resend.com,SMTP_PORT=587,SMTP_USERNAME=resend,MAIL_FROM=Kobra.la <no-reply@tudominio.mx>" \
  --set-secrets "DATABASE_URL=KOBRALA_DATABASE_URL:latest,TURSO_AUTH_TOKEN=KOBRALA_TURSO_TOKEN:latest,SMTP_PASSWORD=KOBRALA_SMTP_PASSWORD:latest,PEY_API_KEY=KOBRALA_PEY_API_KEY:latest,PEY_WEBHOOK_SECRET=KOBRALA_PEY_WEBHOOK_SECRET:latest,SCHEDULE_TICK_SECRET=KOBRALA_SCHEDULE_TICK_SECRET:latest"
```

Una vez publicada la URL HTTPS (ej. `https://kobrala-xxxx-uc.a.run.app`), registra el webhook en el portal de **Pey**:
- `https://kobrala-xxxx-uc.a.run.app/api/webhooks/pey`

El reloj de cobros programados no vive dentro del proceso: Cloud Run puede quedar en cero instancias. Crea un job que llama el tick cada minuto, con el mismo secreto `SCHEDULE_TICK_SECRET`:

```bash
gcloud scheduler jobs create http kobrala-schedules \
  --location us-central1 \
  --schedule "* * * * *" \
  --time-zone "America/Mexico_City" \
  --uri "https://kobrala-xxxx-uc.a.run.app/internal/schedules/tick" \
  --http-method POST \
  --headers "Authorization=Bearer <SCHEDULE_TICK_SECRET>"
```

*(Nota: los enlaces de pago se mantienen desactivados por defecto; solo si decides habilitarlos con `PEY_ALLOW_PAYMENT_LINKS=true`, agrega también `PAYMENT_SUCCESS_URL` y `PAYMENT_BACK_URL` apuntando a tu URL HTTPS.)*

---

## Ruta de Upgrade para Miles de Usuarios (sin cambios de código)

1. **Cero *cold starts* y actualización bancaria 24/7 (`StartBankRefresh`):**
   ```bash
   gcloud run services update kobrala \
     --region us-central1 \
     --min-instances 1 \
     --max-instances 50 \
     --memory 512Mi
   ```
2. **Base de datos:** subir el plan de Turso a **Developer ($4.99/mes)** o **Scaler** sin cambiar `DATABASE_URL`.
3. **Correo transaccional:** subir Resend a **Pro ($20/mes)** para 50,000 correos/mes sin tope diario.
4. **Dominio propio:** mapear tu dominio en Cloud Run (o anteponer Cloud Load Balancing / Cloudflare DNS) y actualizar el webhook en Pey.
