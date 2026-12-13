---
name: praxis-mobile-ui-wcag-pen-audit
description: Auditoría combinada de UI mobile-first (375–430px), jerarquía visual, heurísticas de usabilidad, accesibilidad WCAG 2.1 AA, consistencia de estilos/íconos y paridad de diseño contra docs/design/praxis-workflows-completo.pen.
---

# Praxis — Auditoría Mobile-First UI, WCAG 2.1 AA y Paridad `.pen`

## Objetivo
Evaluar ergonomía móvil real en campo (`375×667` / `390×844` + tablet `768–899px` + desktop), cumplimiento **WCAG 2.1 AA**, coherencia del sistema de diseño e íconos, y paridad visual/funcional contra [praxis-workflows-completo.pen](file:///home/absa/Projects/contractors-platform-hackaton-pey-v2/docs/design/praxis-workflows-completo.pen).

## Alcance obligatorio
- **HTML y CSS:** `apps/frontend/index.html`, `apps/frontend/src/app/styles.css`, `apps/frontend/src/modules/{auth,onboarding,dashboard}/presentation/*.css`.
- **Componentes e íconos:** `DashboardIcons.tsx` y todas las vistas TSX de `auth`, `onboarding` y `dashboard`.
- **Diseño fuente:** `docs/design/praxis-workflows-completo.pen`.

## Checklist de evaluación

### 1. Ergonomía Mobile-First y Breakpoints
- Verificar continuidad de navegación en **todos** los anchos (`375px`, `390px`, `430px`, **`768–899px`**, `≥900px`): ninguna banda puede quedar sin menú principal.
- Comprobar `viewport-fit=cover` para que `env(safe-area-inset-bottom)` funcione en iOS Safari.
- Verificar targets táctiles **≥ 44×44 px** (botones, chips, links, menús `⋯`, botones solo-ícono).
- Verificar `font-size >= 16px` (`1rem`) en todos los `<input>`, `<select>` y `<textarea>` para evitar auto-zoom en iOS, `inputMode` correcto (`decimal`, `numeric`, `tel`, `email`) y cero overflow horizontal a `375px`.

### 2. Sistema de Diseño, Tokens e Íconos
- Detectar tokens CSS fragmentados o hex hardcodeados entre `styles.css`, `auth.css`, `onboarding.css` y `dashboard.css` (especialmente restos V1 vs V2).
- Verificar que las tipografías declaradas (`Inter` / `Plus Jakarta Sans`) realmente se carguen.
- Revisar selectores globales desnudos (`section`, `li`, `button`) que contaminen componentes modernos.
- Auditar uniformidad de `strokeWidth`, `viewBox` y dimensiones ópticas en `DashboardIcons.tsx` y SVGs inline.

### 3. Accesibilidad WCAG 2.1 AA (Verificación Numérica)
- Calcular ratios de contraste exactos: **≥ 4.5:1** texto normal, **≥ 3.0:1** texto grande y **≥ 3.0:1** bordes de inputs/controles/gráficas (SC 1.4.11).
- Auditar modales (`role="dialog"`, `aria-modal="true"`, cierre con `Escape`, *focus trap*, foco inicial, restauración de foco y bloqueo de scroll).
- Revisar formularios (`<label>`, `aria-invalid`, `aria-describedby`, `role="alert"`), `PinInput` (SC 2.5.3 *Label in Name*), roles `tablist`/`tab` vs grupos de filtro (`aria-pressed`), y `@media (prefers-reduced-motion: reduce)`.

### 4. Heurísticas de Usabilidad y Paridad `.pen`
- Verificar jerarquía visual en cada pantalla (acciones destructivas con estilo peligro, nunca verde lima; toasts visibles con scroll; estados de carga y prevención de doble envío).
- Contrastar pantallas clave implementadas contra `docs/design/praxis-workflows-completo.pen` (Auth `S-01`, Onboarding `S-05/S-06`, Alerta CLABE `S-07`, Home `S-08`, Alta Exprés `S-18`, Eliminación `S-28`).

## Formato de salida
Entregar tabla de puntuación (`/100`), hallazgos `P0`/`P1`/`P2` con evidencia numérica (`archivo:línea`, px, ratios), **Matriz de Contraste WCAG** y plan de remediación.
