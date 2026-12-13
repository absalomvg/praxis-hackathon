import { useId, useRef, useState, type FormEvent } from 'react';
import type {
  CustomerRowDto,
  DashboardChargeDto,
  DashboardProfileDto,
  DashboardSummaryDto,
  DashboardTrendDto,
  PaymentMethodDto,
} from '@platform/contracts';
import type { CreatedChargeResult, NewChargeInput } from '../application/dashboard-gateway';
import {
  CHARGE_BADGE_LABELS,
  CODI_RECOMMENDED_MAX_CENTS,
  CONCEPT_MAX_LENGTH,
  QUICK_AMOUNT_PESOS,
  QUICK_CONCEPTS,
  SCHEDULE_CHANNEL_LABELS,
  SCHEDULE_FREQUENCY_LABELS,
  chargeBadge,
  customerDisplayLabel,
  formatDate,
  formatInstant,
  formatMxnCents,
  pesosToCents,
  todayInMexico,
  type ClientGroup,
  type CustomerProfileRecord,
  type ScheduledCharge,
} from '../domain/dashboard';
import {
  ArrowRightIcon,
  BoltIcon,
  CalendarClockIcon,
  QrCodeIcon,
  ShieldCheckIcon,
  SmartphoneIcon,
  UsersIcon,
} from './DashboardIcons';

interface QuickChargeHomeProps {
  readonly profile: DashboardProfileDto;
  readonly summary: DashboardSummaryDto;
  readonly trend: DashboardTrendDto | null;
  readonly recentCharges: readonly DashboardChargeDto[];
  readonly customers: readonly CustomerRowDto[];
  readonly customerDetails: Readonly<Record<string, CustomerProfileRecord>>;
  readonly groups: readonly ClientGroup[];
  readonly schedules: readonly ScheduledCharge[];
  readonly selectedCustomerId: string;
  readonly clabeLabel: string;
  readonly onSelectCustomer: (customerId: string) => void;
  readonly onCreateCharge: (input: NewChargeInput) => Promise<CreatedChargeResult>;
  readonly onChargeGroup: (group: ClientGroup, method: PaymentMethodDto) => Promise<void>;
  readonly onChargeCreated: (result: CreatedChargeResult) => void;
  readonly onOpenGroups: () => void;
  readonly onOpenScheduleNew: (prefill?: { customerId?: string; groupId?: string; concept?: string; amountPesos?: string }) => void;
  readonly onOpenCharges: (filter?: 'all' | 'pending' | 'overdue') => void;
  readonly onOpenQuickAddClient: () => void;
  readonly onOpenProfile: () => void;
}

function TrendChart({ trend }: { readonly trend: DashboardTrendDto | null }) {
  if (!trend || trend.buckets.length === 0) return null;
  const max = Math.max(1, ...trend.buckets.map((bucket) => Math.max(bucket.collectedCents, bucket.issuedCents)));
  return (
    <section className="v2-trend" aria-label="Cobrado frente a solicitado en el periodo">
      <div className="v2-trend-head">
        <span className="v2-kpi-eyebrow">COBRADO VS. SOLICITADO</span>
        <span className="v2-trend-legend">
          <span className="v2-trend-key is-collected">Cobrado</span>
          <span className="v2-trend-key is-issued">Solicitado</span>
        </span>
      </div>
      <div className="v2-trend-bars">
        {trend.buckets.map((bucket) => (
          <div
            key={`${bucket.start}-${bucket.end}`}
            className="v2-trend-col"
            title={`${bucket.start}: cobrado ${formatMxnCents(bucket.collectedCents)}, emitido ${formatMxnCents(bucket.issuedCents)}`}
          >
            <span className="v2-trend-bar is-collected" style={{ height: `${Math.max((bucket.collectedCents / max) * 100, bucket.collectedCents > 0 ? 4 : 0)}%` }} />
            <span className="v2-trend-bar is-issued" style={{ height: `${Math.max((bucket.issuedCents / max) * 100, bucket.issuedCents > 0 ? 4 : 0)}%` }} />
          </div>
        ))}
      </div>
    </section>
  );
}

const BADGE_CLASS: Record<string, string> = {
  pending: 'is-pending',
  overdue: 'is-overdue',
  paid: 'is-paid',
  cancelled: 'is-cancelled',
};

export function QuickChargeHome({
  profile,
  summary,
  trend,
  recentCharges,
  customers,
  customerDetails,
  groups,
  schedules,
  selectedCustomerId,
  clabeLabel,
  onSelectCustomer,
  onCreateCharge,
  onChargeGroup,
  onChargeCreated,
  onOpenGroups,
  onOpenScheduleNew,
  onOpenCharges,
  onOpenQuickAddClient,
  onOpenProfile,
}: QuickChargeHomeProps) {
  const baseId = useId();
  const submittingRef = useRef(false);
  const [amount, setAmount] = useState('500');
  const [concept, setConcept] = useState<string>(QUICK_CONCEPTS[0]);
  const [method, setMethod] = useState<'CODI_QR' | 'CODI_PUSH'>('CODI_QR');
  const [recipientValue, setRecipientValue] = useState<string>(selectedCustomerId);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // Sync recipient if user jumped here from a specific client card.
  const effectiveRecipient =
    recipientValue.startsWith('group:') || customers.some((row) => row.customerId === recipientValue)
      ? recipientValue
      : selectedCustomerId;

  const selectedGroup = effectiveRecipient.startsWith('group:')
    ? groups.find((g) => g.groupId === effectiveRecipient.slice(6))
    : undefined;
  const selectedCustomer = !selectedGroup ? customers.find((c) => c.customerId === effectiveRecipient) : undefined;

  const amountCents = pesosToCents(amount);
  const displayAmount = amountCents !== null ? formatMxnCents(amountCents) : '$0.00';

  const activeSchedule = schedules
    .filter((item) => item.active)
    .sort((a, b) => a.nextRunDate.localeCompare(b.nextRunDate))[0];

  function handleRecipientChange(next: string) {
    setRecipientValue(next);
    setError(null);
    if (next.startsWith('group:')) {
      const grp = groups.find((g) => g.groupId === next.slice(6));
      if (grp) {
        setConcept(grp.defaultConcept);
        setAmount(String(grp.unitAmountCents / 100));
      }
      return;
    }
    if (next) onSelectCustomer(next);
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (submittingRef.current || busy) return;
    if (!profile.business.bankReady) {
      setError('Tu CLABE aún se está activando para recibir CoDi®. Revisa el estatus en tu Perfil.');
      return;
    }
    if (amountCents === null) {
      setError('Ingresa un monto mayor a $0.00 MXN y hasta $1,000,000.00 MXN.');
      return;
    }
    if (!concept.trim()) {
      setError('Escribe un concepto corto para identificar el cobro.');
      return;
    }
    if (selectedGroup) {
      submittingRef.current = true;
      setBusy(true);
      setError(null);
      try {
        await onChargeGroup(
          {
            ...selectedGroup,
            defaultConcept: concept.trim(),
            unitAmountCents: amountCents,
          },
          method,
        );
      } catch (err) {
        setError(err instanceof Error ? err.message : 'No fue posible generar los cobros del grupo.');
      } finally {
        submittingRef.current = false;
        setBusy(false);
      }
      return;
    }
    if (!selectedCustomer) {
      setError('Elige un cliente guardado para generar el cobro.');
      return;
    }
    const detail = customerDetails[selectedCustomer.customerId];
    if (method === 'CODI_PUSH' && !detail?.phone) {
      setError('Para cobrar por CoDi® al celular elige un cliente con teléfono de 10 dígitos.');
      return;
    }

    submittingRef.current = true;
    setBusy(true);
    setError(null);
    try {
      const result = await onCreateCharge({
        customerId: selectedCustomer.customerId,
        clientName: detail?.name ?? selectedCustomer.name,
        clientPhone: detail?.phone,
        clientEmail: detail?.email,
        concept: concept.trim(),
        amountCents,
        dueDate: todayInMexico(),
        method,
      });
      onChargeCreated(result);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'No fue posible crear el cobro.');
    } finally {
      submittingRef.current = false;
      setBusy(false);
    }
  }

  const activeGroupMemberCount = selectedGroup
    ? selectedGroup.memberIds.filter((id) => customers.some((c) => c.customerId === id)).length
    : 0;
  const exceedsCodiThreshold = amountCents !== null && amountCents > CODI_RECOMMENDED_MAX_CENTS;

  const ctaLabel = busy
    ? 'Generando cobro…'
    : selectedGroup
      ? `Cobrar ${displayAmount} a ${selectedGroup.name} (${activeGroupMemberCount})`
      : method === 'CODI_QR'
        ? `Cobrar ${displayAmount} con QR CoDi®`
        : `Enviar cobro ${displayAmount} por CoDi® al celular`;

  const businessTitle = profile.business.name.trim() || profile.name;
  const bankStatus = profile.business.codiStatus;
  const bankNotice = !profile.business.bankReady
    ? bankStatus === 'ERROR'
      ? 'Banxico rechazó la validación de tu CLABE. Entra a tu Perfil para revisarla y volver a registrarla.'
      : bankStatus === 'not_registered'
        ? 'Falta activar tu cuenta CLABE para recibir cobros CoDi®. Entra a tu Perfil para activarla.'
        : 'Tu CLABE está en validación ante Banxico (puede tomar desde unos minutos hasta 5 días hábiles). En cuanto quede lista podrás cobrar con CoDi®.'
    : null;

  return (
    <div className="v2-home-grid">
      {/* LEFT / MAIN COLUMN: Quick Charge */}
      <div className="v2-home-primary">
        {bankNotice && (
          <div className="v2-bank-banner" role="status">
            <div>
              <strong>Activación de CLABE pendiente</strong>
              <p>{bankNotice}</p>
            </div>
            <button type="button" className="db-btn-secondary" onClick={onOpenProfile}>
              Revisar en Perfil
            </button>
          </div>
        )}
        {/* Compact mobile pulse bar (visible on mobile; desktop uses the right column cards) */}
        <section className="v2-mobile-pulse" aria-label="Resumen rápido del día">
          <button type="button" className="v2-pulse-stat" onClick={() => onOpenCharges('all')}>
            <span className="v2-pulse-label">Cobrado</span>
            <strong className="v2-pulse-val tabular">{formatMxnCents(summary.collected.amountCents)}</strong>
          </button>
          <span className="v2-pulse-divider" aria-hidden="true" />
          <button type="button" className="v2-pulse-stat" onClick={() => onOpenCharges('pending')}>
            <span className="v2-pulse-label">Pendientes</span>
            <strong className="v2-pulse-val is-warn tabular">
              {summary.outstanding.count} · {formatMxnCents(summary.outstanding.amountCents)}
            </strong>
          </button>
          <span className="db-badge is-paid">0% CoDi</span>
        </section>

        <form className="v2-terminal-card" onSubmit={handleSubmit} noValidate aria-label="Terminal de cobro rápido">
          <div className="v2-terminal-head">
            <div>
              <span className="v2-eyebrow">COBRO RÁPIDO</span>
              <h2>¿Cuánto vas a cobrar?</h2>
            </div>
            <span className="v2-trust-pill">
              <ShieldCheckIcon />
              <span>0% comisión CoDi®</span>
            </span>
          </div>

          {/* HERO AMOUNT BOX */}
          <div className="v2-amount-hero">
            <label htmlFor={`${baseId}-amount`} className="db-sr-only">
              Monto a cobrar en pesos mexicanos
            </label>
            <div className="v2-amount-input-wrap">
              <span className="v2-amount-currency" aria-hidden="true">
                $
              </span>
              <input
                id={`${baseId}-amount`}
                className="v2-amount-input tabular"
                type="number"
                min="0.01"
                step="0.01"
                inputMode="decimal"
                placeholder="0.00"
                value={amount}
                onChange={(event) => {
                  setAmount(event.target.value);
                  setError(null);
                }}
                required
              />
              <span className="v2-amount-code">MXN</span>
            </div>

            <div className="v2-preset-row" role="group" aria-label="Montos rápidos en pesos">
              {QUICK_AMOUNT_PESOS.map((preset) => (
                <button
                  key={preset}
                  type="button"
                  className="v2-preset-chip tabular"
                  aria-pressed={Number(amount) === preset}
                  onClick={() => {
                    setAmount(String(preset));
                    setError(null);
                  }}
                >
                  ${preset.toLocaleString('es-MX')}
                </button>
              ))}
            </div>
          </div>

          {/* RECIPIENT + CONCEPT ROW */}
          <div className="v2-terminal-fields">
            <div className="form-field">
              <div className="v2-field-label-row">
                <label htmlFor={`${baseId}-recipient`}>Cliente o grupo</label>
                <button type="button" className="v2-inline-action" onClick={onOpenQuickAddClient}>
                  + Nuevo cliente
                </button>
              </div>
              <select
                id={`${baseId}-recipient`}
                value={effectiveRecipient}
                onChange={(event) => handleRecipientChange(event.target.value)}
                disabled={busy}
              >
                {!effectiveRecipient && <option value="">Elige un cliente guardado</option>}
                {customers.length > 0 && (
                  <optgroup label="Clientes registrados">
                    {customers.map((row) => {
                      const detail = customerDetails[row.customerId];
                      return (
                        <option key={row.customerId} value={row.customerId}>
                          {detail ? customerDisplayLabel(detail) : row.name}
                        </option>
                      );
                    })}
                  </optgroup>
                )}
                {groups.length > 0 && (
                  <optgroup label="Grupos (varios clientes)">
                    {groups.map((grp) => {
                      const activeCount = grp.memberIds.filter((id) =>
                        customers.some((c) => c.customerId === id),
                      ).length;
                      return (
                        <option key={grp.groupId} value={`group:${grp.groupId}`}>
                          Grupo: {grp.name} ({activeCount} {activeCount === 1 ? 'cliente' : 'clientes'})
                        </option>
                      );
                    })}
                  </optgroup>
                )}
              </select>
            </div>

            <div className="form-field">
              <label htmlFor={`${baseId}-concept`}>Concepto (máx. {CONCEPT_MAX_LENGTH} caracteres)</label>
              <input
                id={`${baseId}-concept`}
                type="text"
                maxLength={CONCEPT_MAX_LENGTH}
                placeholder="Ej. Revisión eléctrica, Mensualidad"
                value={concept}
                onChange={(event) => {
                  setConcept(event.target.value);
                  setError(null);
                }}
                required
              />
              <div className="v2-concept-chips" role="group" aria-label="Conceptos sugeridos">
                {QUICK_CONCEPTS.map((preset) => (
                  <button
                    key={preset}
                    type="button"
                    className="v2-mini-chip"
                    aria-pressed={concept === preset}
                    onClick={() => setConcept(preset)}
                  >
                    {preset}
                  </button>
                ))}
              </div>
            </div>
          </div>

          {/* 2-WAY CODI METHOD SELECTOR (100% sin custodia · pey.mx/legal) */}
          <div className="v2-method-section">
            <span className="v2-method-heading">¿Cómo quieres cobrar?</span>
            <div className="v2-method-grid v2-method-grid-2" role="group" aria-label="Método de cobro CoDi">
              <button
                type="button"
                className="v2-method-tile"
                aria-pressed={method === 'CODI_QR'}
                onClick={() => {
                  setMethod('CODI_QR');
                  setError(null);
                }}
              >
                <QrCodeIcon />
                <strong>QR CoDi®</strong>
                <span>Presencial · 0% comisión</span>
              </button>
              <button
                type="button"
                className="v2-method-tile"
                aria-pressed={method === 'CODI_PUSH'}
                onClick={() => {
                  setMethod('CODI_PUSH');
                  setError(null);
                }}
              >
                <SmartphoneIcon />
                <strong>CoDi® al celular</strong>
                <span>Llega a la app bancaria · 0%</span>
              </button>
            </div>
          </div>

          {exceedsCodiThreshold && (
            <p role="note" className="v2-threshold-notice">
              Aviso CoDi®: algunos bancos limitan pagos CoDi® a $8,000 MXN por operación o al tope digital (MTU ~ $12,800 MXN) configurado por tu cliente. Si su banco lo rechaza, divide el cobro en parcialidades.
            </p>
          )}

          {error && (
            <p role="alert" className="db-error-banner">
              {error}
            </p>
          )}

          {/* PRIMARY CTA + SCHEDULE SHORTCUT */}
          <div className="v2-terminal-cta-row">
            <button type="submit" className="db-btn-accent v2-btn-lg v2-cta-main" disabled={busy}>
              <BoltIcon />
              <span>{ctaLabel}</span>
              <ArrowRightIcon />
            </button>
            <button
              type="button"
              className="db-btn-secondary v2-btn-lg v2-cta-schedule"
              onClick={() =>
                onOpenScheduleNew({
                  customerId: selectedCustomer?.customerId,
                  groupId: selectedGroup?.groupId,
                  concept: concept.trim(),
                  amountPesos: amount,
                })
              }
            >
              <CalendarClockIcon />
              <span>Programar</span>
            </button>
          </div>

          <p className="v2-terminal-footnote">
            <ShieldCheckIcon />
            <span>
              Llega directo a la CLABE {clabeLabel} de <strong>{businessTitle}</strong> · Sin custodia de fondos.
            </span>
          </p>
        </form>

        {/* Mobile shortcuts for Groups & Scheduled */}
        <section className="v2-mobile-shortcuts" aria-label="Accesos rápidos de cobro">
          <button type="button" className="v2-shortcut-btn" onClick={onOpenGroups}>
            <UsersIcon />
            <span>Cobrar a grupo ({groups.length})</span>
          </button>
          <button type="button" className="v2-shortcut-btn" onClick={() => onOpenScheduleNew()}>
            <CalendarClockIcon />
            <span>Programados ({schedules.filter((s) => s.active).length})</span>
          </button>
        </section>
      </div>

      {/* RIGHT COLUMN (Desktop sidebar / Mobile below fold): Pulse + Next Scheduled + Recent Activity */}
      <aside className="v2-home-aside" aria-label="Pulso del día y actividad reciente">
        <div className="v2-aside-kpis">
          <button type="button" className="v2-kpi-tile" onClick={() => onOpenCharges('all')}>
            <span className="v2-kpi-eyebrow">COBRADO ESTE MES</span>
            <strong className="v2-kpi-num tabular">{formatMxnCents(summary.collected.amountCents)}</strong>
            <span className="v2-kpi-sub is-ok">
              {summary.collected.count} pagos · Ahorro {formatMxnCents(summary.commissionSavings.amountCents)}
            </span>
          </button>
          <button type="button" className="v2-kpi-tile" onClick={() => onOpenCharges('pending')}>
            <span className="v2-kpi-eyebrow">POR COBRAR</span>
            <strong className="v2-kpi-num is-warn tabular">{formatMxnCents(summary.outstanding.amountCents)}</strong>
            <span className="v2-kpi-sub">
              {summary.outstanding.count} pendientes
              {summary.overdue.count > 0 ? ` · ${summary.overdue.count} vencidos` : ' · Al día'}
            </span>
          </button>
        </div>

        <TrendChart trend={trend} />

        <article className="v2-next-schedule-card">
          <div className="v2-next-schedule-head">
            <span className="v2-next-eyebrow">PRÓXIMO COBRO PROGRAMADO</span>
            {activeSchedule && (
              <span className="v2-dark-pill">{SCHEDULE_FREQUENCY_LABELS[activeSchedule.frequency]}</span>
            )}
          </div>
          {activeSchedule ? (
            <>
              <strong>{activeSchedule.title}</strong>
              <p>
                {formatDate(activeSchedule.nextRunDate)} · {activeSchedule.runTime} hrs ·{' '}
                <span className="tabular">{formatMxnCents(activeSchedule.totalAmountCents)}</span> (
                {SCHEDULE_CHANNEL_LABELS[activeSchedule.channel]})
              </p>
            </>
          ) : (
            <>
              <strong>Automatiza tus cobros recurrentes</strong>
              <p>Programa cobros semanales o mensuales a clientes y grupos en 1 minuto.</p>
            </>
          )}
          <button type="button" className="v2-dark-btn" onClick={() => onOpenScheduleNew()}>
            <CalendarClockIcon />
            <span>{activeSchedule ? 'Ver o programar otro' : 'Programar primer cobro'}</span>
          </button>
        </article>

        <article className="db-card v2-recent-card">
          <div className="db-section-header">
            <h3>Actividad reciente</h3>
            <button type="button" className="v2-inline-action" onClick={() => onOpenCharges('all')}>
              Ver todos ›
            </button>
          </div>
          {recentCharges.length === 0 ? (
            <p className="db-muted">
              Aún no registras cobros. Genera tu primer QR CoDi o enlace desde la terminal.
            </p>
          ) : (
            <ul className="v2-recent-list">
              {recentCharges.slice(0, 4).map((charge) => {
                const badge = chargeBadge(charge);
                return (
                  <li key={charge.chargeId} className="v2-recent-row">
                    <div>
                      <strong>{charge.customerName}</strong>
                      <p className="db-muted">
                        {charge.concept} ·{' '}
                        {charge.status === 'paid' && charge.paidAt
                          ? formatInstant(charge.paidAt)
                          : `Vence ${formatDate(charge.dueDate)}`}
                      </p>
                    </div>
                    <div className="v2-recent-right">
                      <strong className="tabular">{formatMxnCents(charge.amountCents)}</strong>
                      <span className={`db-badge ${BADGE_CLASS[badge]}`}>{CHARGE_BADGE_LABELS[badge]}</span>
                    </div>
                  </li>
                );
              })}
            </ul>
          )}
        </article>
      </aside>
    </div>
  );
}
