import { useEffect } from 'react';
import { ShieldCheckIcon, XIcon } from './DashboardIcons';

interface PrivacyNoticeModalProps {
  readonly open: boolean;
  readonly onClose: () => void;
}

export function PrivacyNoticeModal({ open, onClose }: PrivacyNoticeModalProps) {
  useEffect(() => {
    if (!open) return;
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') onClose();
    }
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [open, onClose]);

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
            <strong>Responsable del tratamiento:</strong> Kobra.la es responsable del tratamiento de los datos personales
            recabados a través de esta aplicación, conforme a la Ley Federal de Protección de Datos Personales en
            Posesión de los Particulares (LFPDPPP).
          </p>

          <h4>1. Datos personales que recabamos</h4>
          <ul>
            <li>
              <strong>De contratistas y negocios:</strong> nombre, profesión u oficio, correo electrónico, teléfono,
              datos comerciales/fiscales opcionales (razón social, giro, RFC, régimen fiscal) y CLABE interbancaria de
              18 dígitos (remitida al procesador tecnológico para registrar tu cuenta destino CoDi®; la interfaz solo
              muestra los últimos 4 dígitos).
            </li>
            <li>
              <strong>De clientes pagadores:</strong> nombre, teléfono, correo opcional y datos fiscales opcionales
              necesarios para generar solicitudes de cobro CoDi® y comprobantes.
            </li>
          </ul>

          <h4>2. Finalidades, encargados y operación sin custodia de fondos</h4>
          <p>
            Los datos se utilizan exclusivamente para administrar tu cuenta, generar mensajes de cobro CoDi® (QR CoDi® y
            CoDi® al celular) y dar seguimiento al estatus de tus cobros. Para operar el servicio utilizamos encargados
            de infraestructura y tecnología:
          </p>
          <ul>
            <li>
              <strong>pey® (Koshi, S.A. de C.V.,</strong> con domicilio en Juan Salvador Agraz 65, Santa Fe Cuajimalpa,
              Cuajimalpa de Morelos, Ciudad de México, C.P. 05348): herramienta tecnológica de integración con CoDi® /
              Banxico. Ni Kobra.la ni Koshi reciben, custodian o administran fondos; cada pago se liquida directo entre
              bancos. Al eliminar tu cuenta en Kobra.la, el registro de la CLABE en pey® se conserva conforme a sus
              términos operativos (<code>pey.mx/legal</code>).
            </li>
            <li>
              <strong>Infraestructura en la nube y correo:</strong> Google Cloud Run (cómputo), Turso (almacenamiento de
              base de datos) y Resend (envío de códigos de verificación y recuperación de PIN por correo).
            </li>
          </ul>

          <h4>3. Derechos ARCO y revocación del consentimiento</h4>
          <p>
            Puedes ejercer tus derechos de <strong>Acceso, Rectificación, Cancelación y Oposición (ARCO)</strong> o
            revocar tu consentimiento editando tus datos o eliminando tu cuenta directamente desde la sección{' '}
            <strong>Perfil</strong>. Para solicitudes ARCO de clientes pagadores o dudas sobre privacidad, puedes
            contactar al correo de soporte/privacidad habilitado en tu dominio de operación de Kobra.la.
          </p>

          <p className="db-muted">
            Nota sobre marcas: CoDi® es marca registrada de Banco de México. Kobra.la es una plataforma independiente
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
