import { useEffect, useState } from 'react';
import type { DashboardProfileDto, PaymentMethodDto } from '@platform/contracts';
import type { CreatedChargeResult } from '../application/dashboard-gateway';
import { formatMxnCents } from '../domain/dashboard';
import { useCodiQrSrc } from './ChargeDeliveryPanels';
import {
  ArrowLeftIcon,
  BoltIcon,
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
  readonly onSimulatePaid?: () => void;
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
  return method === 'CODI_QR' ? INITIAL_QR_SECONDS : 0;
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
  onSimulatePaid,
  onCancelCharge,
  onRequestAttempt,
  onNotify,
}: ActiveChargeViewProps) {
  const [remainingSeconds, setRemainingSeconds] = useState(INITIAL_QR_SECONDS);
  const [renewing, setRenewing] = useState(false);
  const qrSrc = useCodiQrSrc(activeCharge.codiQrImage, activeCharge.codiQrString);
  const businessTitle = profile.business.name.trim() || profile.name;
  const { charge, method, paymentLinkUrl, simulated, attempt } = activeCharge;
  const attemptExpired = attempt?.status === 'expired';
  const expiresAt = attempt?.expiresAt;

  useEffect(() => {
    const initial = secondsUntil(expiresAt, method);
    setRemainingSeconds(initial);
    if (method !== 'CODI_QR' || initial === 0) return;
    const timer = window.setInterval(() => {
      setRemainingSeconds((prev) => (prev > 0 ? prev - 1 : 0));
    }, 1000);
    return () => window.clearInterval(timer);
  }, [charge.chargeId, method, expiresAt]);

  async function handleRenew() {
    if (renewing) return;
    setRenewing(true);
    try {
      await onRequestAttempt();
    } finally {
      setRenewing(false);
    }
  }

  const shareMessage = `Hola ${charge.customerName}, te comparto tu cobro por ${formatMxnCents(charge.amountCents)} (${charge.concept}) a ${businessTitle}.${paymentLinkUrl ? ` Paga aquí: ${paymentLinkUrl}` : ''}`;
  const whatsappHref = customerPhone
    ? `https://wa.me/52${customerPhone}?text=${encodeURIComponent(shareMessage)}`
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
            {method === 'CODI_QR'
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
              Comparte este enlace para que tu cliente pague con CoDi®, tarjeta, Apple Pay o Google Pay.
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
            <strong>Solicitud CoDi enviada al celular</strong>
            <p className="db-muted">
              {charge.customerName} recibió la notificación bancaria
              {customerPhone ? ` en +52 ${customerPhone}` : ''}. Cuando autorice el pago lo verás aquí al instante.
            </p>
          </div>
        )}

        {attemptExpired && (
          <button type="button" className="db-btn-accent" disabled={renewing} onClick={() => void handleRenew()}>
            {renewing ? 'Generando código…' : 'Generar nuevo código'}
          </button>
        )}

        <div className="v2-clabe-reassure">
          <ShieldCheckIcon />
          <span>
            Depósito directo a tu CLABE {clabeLabel} · 0% comisión CoDi®
            {simulated ? ' (Modo demo local)' : ' vía Pey / Banxico'}
          </span>
        </div>
      </article>

      <div className="v2-share-card">
        <p className="v2-share-title">
          {method === 'PAYMENT_LINK' ? 'Enviar enlace ahora' : '¿Tu cliente prefiere pagar por mensaje?'}
        </p>
        <div className="v2-share-actions">
          <a className="v2-btn-whatsapp" href={whatsappHref} target="_blank" rel="noreferrer">
            <ShareIcon />
            <span>Enviar por WhatsApp</span>
          </a>
          {paymentLinkUrl && (
            <button type="button" className="db-btn-secondary" onClick={() => void handleCopy(paymentLinkUrl)}>
              <CopyIcon />
              <span>Copiar enlace</span>
            </button>
          )}
        </div>
      </div>

      {onSimulatePaid && (
        <div className="v2-webhook-sim-card">
          <div>
            <strong>Demo de confirmación en tiempo real</strong>
            <p className="db-muted">
              Prueba cómo reacciona Praxis al recibir el webhook de Pey cuando tu cliente liquida el cobro.
            </p>
          </div>
          <button type="button" className="db-btn-accent" onClick={onSimulatePaid}>
            <BoltIcon />
            <span>Simular pago CoDi recibido</span>
          </button>
        </div>
      )}

      <div className="v2-active-footer">
        <button type="button" className="db-btn-secondary" onClick={onBack}>
          <CheckIcon />
          <span>Dejar pendiente y volver</span>
        </button>
        <button type="button" className="db-btn-ghost v2-danger-text" onClick={onCancelCharge}>
          Cancelar cobro
        </button>
      </div>
    </section>
  );
}
