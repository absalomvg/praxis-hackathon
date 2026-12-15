import { useEffect, useState } from 'react';
import type { DashboardProfileDto, PaymentMethodDto } from '@platform/contracts';
import type { CreatedChargeResult } from '../application/dashboard-gateway';
import { formatMxnCents, formatMxPhone } from '../domain/dashboard';
import { useCodiQrSrc } from './ChargeDeliveryPanels';
import {
  ArrowLeftIcon,
  CheckIcon,
  ClockIcon,
  CopyIcon,
  ShareIcon,
  ShieldCheckIcon,
  SmartphoneIcon,
} from './DashboardIcons';

interface ActiveChargeViewProps {
  readonly profile: DashboardProfileDto;
  readonly clabeLabel: string;
  readonly activeCharge: CreatedChargeResult;
  readonly customerPhone?: string;
  readonly onBack: () => void;
  readonly onCancelCharge: () => void;
  readonly onRequestAttempt: () => Promise<void>;
  readonly onNotify: (message: string) => void;
}

const INITIAL_QR_SECONDS = 360;

function secondsUntil(expiresAt: string | undefined, method: PaymentMethodDto): number {
  if (expiresAt) {
    const remaining = Date.parse(expiresAt) - Date.now();
    if (!Number.isNaN(remaining)) return Math.max(0, Math.ceil(remaining / 1000));
  }
  return method === 'CODI_QR' || method === 'CODI_PUSH' ? INITIAL_QR_SECONDS : 0;
}

function formatCountdown(seconds: number): string {
  const safe = Math.max(0, seconds);
  const mins = String(Math.floor(safe / 60)).padStart(2, '0');
  const secs = String(safe % 60).padStart(2, '0');
  return `${mins}:${secs}`;
}

export function ActiveChargeView({
  profile,
  clabeLabel,
  activeCharge,
  customerPhone,
  onBack,
  onCancelCharge,
  onRequestAttempt,
  onNotify,
}: ActiveChargeViewProps) {
  const [remainingSeconds, setRemainingSeconds] = useState(INITIAL_QR_SECONDS);
  const [renewing, setRenewing] = useState(false);
  const [confirmingCancel, setConfirmingCancel] = useState(false);
  const [cancelling, setCancelling] = useState(false);
  const qrSrc = useCodiQrSrc(activeCharge.codiQrImage, activeCharge.codiQrString);
  const businessTitle = profile.business.name.trim() || profile.name;
  const { charge, method, paymentLinkUrl, attempt } = activeCharge;
  const isTimedCodi = method === 'CODI_QR' || method === 'CODI_PUSH';
  const attemptExpired = attempt?.status === 'expired' || (isTimedCodi && remainingSeconds === 0);
  const expiresAt = attempt?.expiresAt;

  useEffect(() => {
    const initial = secondsUntil(expiresAt, method);
    setRemainingSeconds(initial);
    if (!isTimedCodi || initial === 0) return;
    const timer = window.setInterval(() => {
      setRemainingSeconds((prev) => (prev > 0 ? prev - 1 : 0));
    }, 1000);
    return () => window.clearInterval(timer);
  }, [charge.chargeId, method, expiresAt, isTimedCodi]);

  async function handleRenew() {
    if (renewing) return;
    setRenewing(true);
    try {
      await onRequestAttempt();
    } finally {
      setRenewing(false);
    }
  }

  const formattedPhone = customerPhone ? formatMxPhone(customerPhone) : '';
  const cleanDigits = customerPhone ? customerPhone.replace(/\D/g, '').slice(-10) : '';
  const shareMessage = `Hola ${charge.customerName}, soy ${businessTitle}. Te comparto tu enlace de pago por ${formatMxnCents(charge.amountCents)} MXN (${charge.concept}): ${paymentLinkUrl ?? ''} ¡Gracias!`;
  const whatsappHref = cleanDigits
    ? `https://wa.me/52${cleanDigits}?text=${encodeURIComponent(shareMessage)}`
    : `https://wa.me/?text=${encodeURIComponent(shareMessage)}`;

  async function handleCopy(text: string) {
    try {
      await navigator.clipboard.writeText(text);
      onNotify('Enlace de pago copiado.');
    } catch {
      onNotify('Copia el enlace manualmente desde el recuadro.');
    }
  }

  return (
    <section className="v2-active-shell" aria-label="Cobro activo">
      <div className="v2-active-topbar">
        <button type="button" className="v2-back-btn" onClick={onBack}>
          <ArrowLeftIcon />
          <span>Nuevo cobro</span>
        </button>
        <span className="db-badge is-pending">
          <ClockIcon />
          <span>
            {attemptExpired
              ? 'Código vencido'
              : isTimedCodi
                ? `Esperando pago · ${formatCountdown(remainingSeconds)}`
                : 'Esperando pago'}
          </span>
        </span>
      </div>

      <article className="v2-active-card">
        <p className="v2-active-biz">{businessTitle}</p>
        <div className="v2-active-amount tabular">{formatMxnCents(charge.amountCents)}</div>
        <p className="v2-active-concept">
          {charge.concept}
          {charge.customerName && charge.customerName !== 'Cliente mostrador'
            ? ` · ${charge.customerName}`
            : ' · Cobro presencial'}
        </p>

        {method === 'CODI_QR' && (
          <div className="v2-qr-stage">
            {attemptExpired ? (
              <p className="v2-scan-instruction">Este código ya venció. Genera uno nuevo para que tu cliente pueda pagar.</p>
            ) : qrSrc ? (
              <img className="v2-qr-image" src={qrSrc} alt="Código QR CoDi generado para escanear" />
            ) : (
              <div className="v2-qr-loading" role="status">
                Generando imagen QR CoDi…
              </div>
            )}
            {!attemptExpired && (
              <p className="v2-scan-instruction">
                Pide a tu cliente escanear este código desde la app de su banco.
              </p>
            )}
          </div>
        )}

        {method === 'PAYMENT_LINK' && (
          <div className="v2-link-stage">
            <p className="v2-scan-instruction">
              Comparte este enlace. Pey cobra la tarjeta; el dinero no llega a tu CLABE.
            </p>
            {paymentLinkUrl && (
              <div className="v2-link-box" aria-label="Enlace de pago generado">
                {paymentLinkUrl}
              </div>
            )}
          </div>
        )}

        {method === 'CODI_PUSH' && (
          <div className="v2-push-stage">
            <div className="v2-push-circle" aria-hidden="true">
              <SmartphoneIcon />
            </div>
            <strong>{attemptExpired ? 'Solicitud CoDi® vencida' : 'Solicitud CoDi® enviada al celular'}</strong>
            <p className="db-muted">
              {attemptExpired
                ? 'Pasaron 6 minutos sin confirmación. Genera una nueva solicitud para enviarla de nuevo al celular de tu cliente.'
                : `${charge.customerName} recibió la notificación bancaria${formattedPhone ? ` en +52 ${formattedPhone}` : ''}. Cuando autorice el pago lo verás aquí al instante.`}
            </p>
          </div>
        )}

        {attemptExpired && (
          <button type="button" className="db-btn-accent" disabled={renewing} onClick={() => void handleRenew()}>
            {renewing
              ? 'Generando nuevo cobro…'
              : method === 'PAYMENT_LINK'
                ? 'Generar nuevo enlace'
                : method === 'CODI_PUSH'
                  ? 'Reenviar solicitud CoDi®'
                  : 'Generar nuevo QR CoDi®'}
          </button>
        )}

        <div className="v2-clabe-reassure">
          <ShieldCheckIcon />
          <span>
            {method === 'PAYMENT_LINK'
              ? 'Este enlace lo cobra Pey. No cae en tu CLABE.'
              : `Cae directo a tu cuenta CLABE ${clabeLabel} · 0% comisión CoDi® (Banxico)`}
          </span>
        </div>
      </article>

      {paymentLinkUrl && (
        <div className="v2-share-card">
          <p className="v2-share-title">Enviar enlace de pago</p>
          <div className="v2-share-actions">
            <a className="v2-btn-whatsapp" href={whatsappHref} target="_blank" rel="noopener noreferrer">
              <ShareIcon />
              <span>Enviar por WhatsApp</span>
            </a>
            <button type="button" className="db-btn-secondary" onClick={() => void handleCopy(paymentLinkUrl)}>
              <CopyIcon />
              <span>Copiar enlace</span>
            </button>
          </div>
        </div>
      )}

      {confirmingCancel && (
        <div className="db-card v2-cancel-confirm" role="alert">
          <strong>¿Cancelar este cobro?</strong>
          <p className="db-muted">
            Si tu cliente ya escaneó el QR o autorizó la notificación en su banco, el pago podría acreditarse de todas formas y quedar registrado como pagado.
          </p>
          <div className="db-row-actions">
            <button
              type="button"
              className="db-btn-danger"
              disabled={cancelling}
              onClick={() => {
                setCancelling(true);
                void Promise.resolve(onCancelCharge()).finally(() => {
                  setCancelling(false);
                  setConfirmingCancel(false);
                });
              }}
            >
              {cancelling ? 'Cancelando…' : 'Sí, cancelar cobro'}
            </button>
            <button type="button" className="db-btn-secondary" disabled={cancelling} onClick={() => setConfirmingCancel(false)}>
              Seguir esperando
            </button>
          </div>
        </div>
      )}

      <div className="v2-active-footer">
        <button type="button" className="db-btn-secondary" onClick={onBack}>
          <CheckIcon />
          <span>Dejar pendiente y volver</span>
        </button>
        {!confirmingCancel && (
          <button type="button" className="db-btn-ghost v2-danger-text" onClick={() => setConfirmingCancel(true)}>
            Cancelar cobro
          </button>
        )}
      </div>
    </section>
  );
}
