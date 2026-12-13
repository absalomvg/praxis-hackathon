import { useState, type ReactNode } from 'react';

interface AuthLayoutProps {
  readonly children: ReactNode;
  readonly footer?: ReactNode;
  readonly topLeft?: ReactNode;
  readonly topCenter?: ReactNode;
  readonly topRight?: ReactNode;
  readonly balanced?: boolean;
  readonly showPrivacyFooter?: boolean;
}

export function AuthLayout({
  children,
  footer,
  topLeft,
  topCenter,
  topRight,
  balanced = true,
  showPrivacyFooter = false,
}: AuthLayoutProps) {
  const [showPrivacy, setShowPrivacy] = useState(false);

  return (
    <div className="flow-stage">
      <section className="flow-shell">
        {(topLeft || topCenter || topRight) && (
          <div className="flow-topbar">
            <div className="flow-topbar-slot is-left">{topLeft ?? <span className="flow-spacer-44" />}</div>
            <div className="flow-topbar-slot is-center">{topCenter}</div>
            <div className="flow-topbar-slot is-right">{topRight ?? <span className="flow-spacer-44" />}</div>
          </div>
        )}

        <div className={`flow-content${balanced ? ' is-balanced' : ''}`}>
          {children}

          {showPrivacyFooter && showPrivacy && (
            <div className="flow-privacy-box" role="region" aria-label="Resumen de Aviso de Privacidad">
              <p>
                <strong>Aviso de Privacidad simplificado (LFPDPPP):</strong> Kobra.la usa tus datos únicamente para
                operar tus cobros CoDi® a través de <strong>pey®</strong> (Koshi, S.A. de C.V.).{' '}
                <strong>Kobra.la nunca retiene ni custodia tu dinero</strong>: los pagos caen directo a tu CLABE. Puedes
                ejercer tus derechos ARCO y eliminar tu cuenta desde tu Perfil.
              </p>
            </div>
          )}
        </div>

        {(footer || showPrivacyFooter) && (
          <div className="flow-footer-cta">
            {footer}
            {showPrivacyFooter && (
              <button
                type="button"
                className="flow-legal-btn"
                aria-expanded={showPrivacy}
                onClick={() => setShowPrivacy((prev) => !prev)}
              >
                {showPrivacy ? 'Ocultar Aviso de Privacidad' : 'Aviso de Privacidad · Tu dinero va directo a tu banco'}
              </button>
            )}
          </div>
        )}
      </section>
    </div>
  );
}
