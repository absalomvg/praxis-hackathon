import type { DashboardChargeDto, DashboardProfileDto } from '@platform/contracts';
import {
  PAYMENT_METHOD_LABELS,
  estimateCommissionSavingsCents,
  formatInstant,
  formatMxnCents,
} from '../domain/dashboard';
import { BoltIcon, CheckIcon, ShareIcon } from './DashboardIcons';

interface PaymentReceivedViewProps {
  readonly profile: DashboardProfileDto;
  readonly clabeLabel: string;
  readonly charge: DashboardChargeDto;
  readonly customerPhone?: string;
  readonly onNewCharge: () => void;
  readonly onViewHistory: () => void;
}

export function PaymentReceivedView({
  profile,
  clabeLabel,
  charge,
  customerPhone,
  onNewCharge,
  onViewHistory,
}: PaymentReceivedViewProps) {
  const businessName = profile.business.name.trim() || profile.name;
  const method = charge.paymentMethod ?? 'codi';
  const isCodi = method === 'codi';
  const savingsCents = estimateCommissionSavingsCents(charge.amountCents);
  const paidDateLabel = charge.paidAt ? formatInstant(charge.paidAt) : 'Justo ahora';
  const shortRef = charge.chargeId.slice(-8).toUpperCase();
  const receiptText = [
    `Comprobante de pago — ${businessName}`,
    `Cliente: ${charge.customerName}`,
    `Concepto: ${charge.concept}`,
    `Monto pagado: ${formatMxnCents(charge.amountCents)} MXN`,
    `Forma de pago: ${PAYMENT_METHOD_LABELS[method]}`,
    `Fecha: ${paidDateLabel}`,
    `Folio: ${shortRef}`,
    '¡Gracias por tu pago!',
  ].join('\n');
  const cleanDigits = customerPhone ? customerPhone.replace(/\D/g, '').slice(-10) : '';
  const whatsappHref = cleanDigits
    ? `https://wa.me/52${cleanDigits}?text=${encodeURIComponent(receiptText)}`
    : `https://wa.me/?text=${encodeURIComponent(receiptText)}`;

  return (
    <section className="v2-paid-shell" aria-label="Pago recibido">
      <article className="v2-paid-hero">
        <div className="v2-paid-check" aria-hidden="true">
          <CheckIcon />
        </div>
        <span className="v2-paid-eyebrow">
          <BoltIcon />
          <span>{isCodi ? 'Confirmado al instante · CoDi®' : `Pago confirmado · ${PAYMENT_METHOD_LABELS[method]}`}</span>
        </span>
        <h2>¡Pago recibido!</h2>
        <div className="v2-paid-amount tabular">{formatMxnCents(charge.amountCents)} MXN</div>
        <p className="v2-paid-sub">
          {isCodi ? `Depositado directo en tu CLABE ${clabeLabel}` : `Registrado en tu negocio ${businessName}`}
        </p>
        {isCodi && (
          <div className="v2-savings-pill">
            Ahorraste <strong>{formatMxnCents(savingsCents)}</strong> en comisiones (0% CoDi®)
          </div>
        )}
      </article>

      <article className="db-card v2-receipt-card">
        <h3>Comprobante del pago</h3>
        <dl className="v2-receipt-list">
          <div>
            <dt>Concepto</dt>
            <dd>{charge.concept}</dd>
          </div>
          <div>
            <dt>Cliente</dt>
            <dd>{charge.customerName}</dd>
          </div>
          <div>
            <dt>Forma de pago</dt>
            <dd>{isCodi ? `${PAYMENT_METHOD_LABELS[method]} · Banxico` : PAYMENT_METHOD_LABELS[method]}</dd>
          </div>
          <div>
            <dt>Folio</dt>
            <dd className="tabular">{shortRef}</dd>
          </div>
          <div>
            <dt>Fecha y hora</dt>
            <dd>{paidDateLabel}</dd>
          </div>
        </dl>
      </article>

      <div className="v2-paid-actions">
        <button type="button" className="db-btn-accent v2-btn-lg" onClick={onNewCharge}>
          <BoltIcon />
          <span>Hacer otro cobro rápido</span>
        </button>
        <div className="v2-paid-secondary-row">
          <a className="db-btn-secondary" href={whatsappHref} target="_blank" rel="noopener noreferrer">
            <ShareIcon />
            <span>Enviar comprobante</span>
          </a>
          <button type="button" className="db-btn-ghost" onClick={onViewHistory}>
            Ver historial de pagos
          </button>
        </div>
      </div>
    </section>
  );
}
