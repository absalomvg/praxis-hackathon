import { ShieldCheckIcon, XIcon } from './DashboardIcons';

interface PrivacyNoticeModalProps {
  readonly open: boolean;
  readonly onClose: () => void;
}

export function PrivacyNoticeModal({ open, onClose }: PrivacyNoticeModalProps) {
  if (!open) return null;

  return (
    <div
      className="db-modal-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="v2-privacy-title"
      onClick={(event) => {
        if (event.target === event.currentTarget) onClose();
      }}
    >
      <div className="db-modal v2-privacy-modal">
        <div className="db-modal-head">
          <div className="v2-privacy-head-title">
            <ShieldCheckIcon />
            <h3 id="v2-privacy-title">Aviso de Privacidad Integral (LFPDPPP)</h3>
          </div>
          <button type="button" className="db-btn-ghost" aria-label="Cerrar aviso de privacidad" onClick={onClose}>
            <XIcon />
          </button>
        </div>

        <div className="v2-privacy-body">
          <p>
            <strong>Responsable del tratamiento:</strong> Praxis (Plataforma de Contratistas), proyecto participante del
            Hackatón México 2026, es responsable del tratamiento de los datos personales recabados conforme a la Ley
            Federal de Protección de Datos Personales en Posesión de los Particulares (LFPDPPP).
          </p>

          <h4>1. Datos personales que recabamos</h4>
          <ul>
            <li>
              <strong>De contratistas y negocios:</strong> nombre, profesión u oficio, correo electrónico, teléfono,
              datos comerciales/fiscales opcionales (razón social, giro, RFC, régimen fiscal) y CLABE interbancaria
              (remitida a Pey para registro de cuenta destino; la interfaz solo expone los últimos 4 dígitos).
            </li>
            <li>
              <strong>De clientes y pagadores:</strong> nombre, teléfono, correo opcional y datos fiscales opcionales
              necesarios para emitir solicitudes de cobro y comprobantes.
            </li>
          </ul>

          <h4>2. Finalidades y operación sin custodia de fondos</h4>
          <p>
            Los datos se utilizan exclusivamente para crear y administrar tu cuenta, generar mensajes de cobro CoDi®
            (QR, notificaciones push y enlaces de pago) a través del API de <strong>pey®</strong> (Koshi, S.A. de C.V.,
            actuando como encargado del tratamiento) y conciliar el estatus de tus pagos.{' '}
            <strong>Praxis no recibe ni custodia fondos:</strong> los pagos se liquidan directamente entre
            instituciones bancarias mediante la infraestructura de Banco de México (CoDi® y SPEI).
          </p>

          <h4>3. Derechos ARCO y revocación del consentimiento</h4>
          <p>
            Titulares y clientes pueden ejercer sus derechos de <strong>Acceso, Rectificación, Cancelación y
            Oposición (ARCO)</strong>, así como revocar su consentimiento, solicitando la modificación o baja directa
            desde la sección de Perfil o escribiendo al responsable del proyecto.
          </p>

          <p className="db-muted">
            Nota sobre marcas: CoDi® es marca registrada de Banco de México. Praxis es una aplicación independiente
            integrada con el API de pey®.
          </p>
        </div>

        <div className="db-row-actions">
          <button type="button" className="db-btn-primary" onClick={onClose}>
            Entendido
          </button>
        </div>
      </div>
    </div>
  );
}
