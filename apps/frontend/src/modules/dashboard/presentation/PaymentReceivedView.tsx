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
  const savingsCents = estimateCommissionSavingsCents(charge.amountCents);
  const receiptText = `Comprobante de pago · ${businessName}\nMonto: ${formatMxnCents(charge.amountCents)}\nConcepto: ${charge.concept}\nEstatus: PAGADO vía ${PAYMENT_METHOD_LABELS[charge.paymentMethod ?? 'codi']}\nReferencia: ${charge.chargeId}`;
  const whatsappHref = customerPhone
    ? `https://wa.me/52${customerPhone}?text=${encodeURIComponent(receiptText)}`
    : `https://wa.me/?text=${encodeURIComponent(receiptText)}`;

  return (
    <section className="v2-paid-shell" aria-label="Pago recibido">
      <article className="v2-paid-hero">
        <div className="v2-paid-check" aria-hidden="true">
          <CheckIcon />
        </div>
        <span className="v2-paid-eyebrow">
          <BoltIcon />
          <span>Confirmado al instante · CoDi®</span>
        </span>
        <h2>¡Pago recibido!</h2>
        <div className="v2-paid-amount tabular">{formatMxnCents(charge.amountCents)}</div>
        <p className="v2-paid-sub">Liquidado directo en tu CLABE {clabeLabel}</p>
        <div className="v2-savings-pill">
          Ahorraste <strong>{formatMxnCents(savingsCents)}</strong> en comisiones (0% CoDi®)
        </div>
      </article>

      <article className="db-card v2-receipt-card">
        <h3>Detalle del movimiento</h3>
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
            <dt>Método</dt>
            <dd>{PAYMENT_METHOD_LABELS[charge.paymentMethod ?? 'codi']} · Banxico</dd>
          </div>
          <div>
            <dt>Referencia</dt>
            <dd className="tabular">{charge.chargeId}</dd>
          </div>
          <div>
            <dt>Fecha y hora</dt>
            <dd>{charge.paidAt ? formatInstant(charge.paidAt) : 'Justo ahora'}</dd>
          </div>
        </dl>
      </article>

      <div className="v2-paid-actions">
        <button type="button" className="db-btn-accent v2-btn-lg" onClick={onNewCharge}>
          <BoltIcon />
          <span>Hacer otro cobro rápido</span>
        </button>
        <div className="v2-paid-secondary-row">
          <a className="db-btn-secondary" href={whatsappHref} target="_blank" rel="noreferrer">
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
