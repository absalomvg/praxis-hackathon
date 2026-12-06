import { useState, type ReactNode } from 'react';

const HIGHLIGHTS = [
  'Cobro rápido con QR CoDi®, Link de pago y CoDi Push sin comisiones ocultas',
  'Cada pago llega directo a tu CLABE bancaria vía Banxico (sin custodia)',
  'Clientes, grupos y cobros programados en un solo lugar',
] as const;

export function AuthLayout({ children }: { readonly children: ReactNode }) {
  const [privacyOpen, setPrivacyOpen] = useState(false);

  return (
    <section className="auth-shell" aria-label="Acceso a Praxis">
      <aside className="auth-brand-panel" aria-label="Propuesta de valor de Praxis">
        <div className="auth-brand-top">
          <div className="auth-brand-mark">
            <span className="auth-logo-badge" aria-hidden="true">P</span>
            <div>
              <strong className="auth-brand-name">Praxis</strong>
              <span className="auth-brand-tag">Cobros rápidos con CoDi®</span>
            </div>
          </div>
          <p className="auth-brand-headline">Cobra tu trabajo en segundos, 0% comisión y directo a tu banco.</p>
        </div>

        <ul className="auth-highlight-list">
          {HIGHLIGHTS.map((item) => (
            <li key={item}>
              <span className="auth-check-dot" aria-hidden="true">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.8">
                  <path d="M5 13l4 4L19 7" strokeLinecap="round" strokeLinejoin="round" />
                </svg>
              </span>
              <span>{item}</span>
            </li>
          ))}
        </ul>

        <p className="auth-brand-footnote">
          Praxis integra el API de pey® y nunca custodia tus fondos. Tus datos se protegen conforme a la LFPDPPP.
        </p>
      </aside>

      <div className="auth-card">
        <div className="auth-mobile-brand">
          <span className="auth-logo-badge" aria-hidden="true">P</span>
          <strong>Praxis</strong>
        </div>
        {children}
        <footer className="auth-legal-footer">
          <button type="button" className="auth-link-btn" onClick={() => setPrivacyOpen((open) => !open)}>
            {privacyOpen ? 'Ocultar Aviso de Privacidad' : 'Aviso de Privacidad (LFPDPPP) · Sin custodia de fondos'}
          </button>
          {privacyOpen && (
            <div className="auth-privacy-box" role="region" aria-label="Resumen de Aviso de Privacidad">
              <p>
                <strong>Praxis</strong> trata tus datos de identificación, negocio y clientes únicamente para operar tu
                cuenta y generar mensajes de cobro CoDi® a través del API de <strong>pey®</strong> (Koshi, S.A. de C.V.).
                Los pagos se liquidan directamente entre bancos vía Banxico sin custodia de fondos. Puedes ejercer tus
                derechos ARCO en cualquier momento desde tu Perfil.
              </p>
            </div>
          )}
        </footer>
      </div>
    </section>
  );
}
