# App Móvil con Capacitor (Android / iOS)

Esta guía resume cómo compilar y distribuir **Kobra.la** como app instalable (`com.kobrala.app`) apuntando al backend en Google Cloud Run (`https://praxis-hackathon-737416683235.us-central1.run.app`), **sin necesidad de un dominio propio**.

---

## Arquitectura

- **Web (mismo origen en Cloud Run):** sigue usando la cookie `HttpOnly` `kobrala_session`, `EventSource` nativo y Service Worker (`/sw.js`) para instalación PWA.
- **Capacitor (Android / iOS):** empaqueta `apps/frontend/dist` dentro de la app nativa con `VITE_API_BASE_URL` apuntando a Cloud Run:
  - Envía `X-Auth-Mode: bearer` y `Authorization: Bearer <token>` en lugar de cookies cross-origin.
  - Persiste el token de sesión con `@capacitor/preferences`.
  - Consume el stream SSE `/api/contractors/{id}/dashboard/events` vía `fetch` + `ReadableStream` con `Authorization: Bearer` y reconexión automática (`Last-Event-ID`).
  - No registra el Service Worker dentro del WebView nativo.
  - Configura `StatusBar` (`#00666a`) y el botón físico *Atrás* de Android con `@capacitor/app`.

---

## Paso 1: Re-desplegar el backend en Cloud Run

Antes de probar el `.apk`, vuelve a desplegar el servicio de Cloud Run para activar la autenticación `Bearer` y el CORS de Capacitor (`https://localhost`, `capacitor://localhost`, `ionic://localhost`, `http://localhost`):

```bash
gcloud run deploy <NOMBRE_DEL_SERVICIO> \
  --source . \
  --region us-central1
```

*(Conservando tus variables de entorno y secretos actuales; ver [deployment-cloudrun.md](deployment-cloudrun.md) si necesitas crear un servicio nuevo.)*

---

## Paso 2: Generar y descargar el `.apk` de Android

### Opción A: GitHub Actions (sin instalar Android Studio)

1. Haz push de tus cambios a GitHub.
2. Ve a **Actions → Build Android APK → Run workflow**.
3. Deja `api_base_url` con el valor por defecto (`https://praxis-hackathon-737416683235.us-central1.run.app`) o indica otro.
4. Al terminar, descarga el artefacto **`kobrala-android-debug-apk`**, descomprímelo e instala `app-debug.apk` en tu Android.

### Opción B: Localmente (Android Studio + JDK 21)

Requiere **JDK 21** y **Android SDK / Android Studio** (Capacitor 8 compila con `JavaVersion.VERSION_21`, `minSdkVersion 24`, `compileSdkVersion 36`).

```bash
npm run mobile:android
```

Después abre el proyecto en Android Studio:

```bash
cd apps/frontend && npx cap open android
```

O compila el `.apk` por línea de comandos:

```bash
cd apps/frontend/android && ./gradlew assembleDebug
```

El `.apk` se genera en:
`apps/frontend/android/app/build/outputs/apk/debug/app-debug.apk`

---

## Paso 3: Agregar iOS (en macOS con Xcode)

```bash
cd apps/frontend && npx cap add ios
cd ../.. && npm run mobile:ios
cd apps/frontend && npx cap open ios
```

En Xcode selecciona tu equipo de desarrollo (Apple Developer) para instalar en un iPhone o subir a TestFlight.

---

## Cambiar `appId` o URL del backend más adelante

Puedes cambiar ambos **todas las veces que necesites antes de publicar por primera vez en Google Play o App Store**:

- **URL del backend (`VITE_API_BASE_URL`):**
  ```bash
  VITE_API_BASE_URL=https://api.tudominio.mx npm run mobile:android
  ```
  En Cloud Run la URL `*.run.app` y tu dominio propio conviven al mismo tiempo, así que los usuarios con versiones anteriores siguen funcionando mientras actualizan.
- **`appId`:**
  1. Edita `appId` en `apps/frontend/capacitor.config.ts`.
  2. Actualiza `applicationId` / `namespace` en `apps/frontend/android/app/build.gradle` y `package_name` / `custom_url_scheme` en `apps/frontend/android/app/src/main/res/values/strings.xml` (o elimina `apps/frontend/android` y ejecuta `npx cap add android` de nuevo).
  3. Una vez subida la primera versión a Play Store o App Store, el `appId` ya no se puede cambiar.
