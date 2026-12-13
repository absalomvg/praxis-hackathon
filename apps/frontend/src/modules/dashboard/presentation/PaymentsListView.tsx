import { Fragment, type JSX } from 'react';
import type {
  ActivityItemDto,
  DashboardChargeDetailDto,
  DashboardChargeDto,
  DashboardChargesDto,
  DashboardSummaryDto,
  DashboardTrendDto,
} from '@platform/contracts';
import {
  CHARGE_BADGE_LABELS,
  CHARGE_FILTERS,
  PAYMENT_METHOD_LABELS,
  canEdit,
  chargeBadge,
  formatDate,
  formatInstant,
  formatMxnCents,
  type ChargeBadge,
  type ChargeFilter,
} from '../domain/dashboard';
import { BellIcon, CheckIcon, EditIcon, PlusIcon, QrCodeIcon, XIcon } from './DashboardIcons';

export type ChargeActionKind = 'reminder' | 'payment' | 'cancel' | 'edit';

interface PaymentsListViewProps {
  readonly charges: DashboardChargesDto;
  readonly summary?: DashboardSummaryDto | null;
  readonly trend?: DashboardTrendDto | null;
  readonly filter: ChargeFilter;
  readonly filterCounts: Record<ChargeFilter, number>;
  readonly search: string;
  readonly onFilterChange: (next: ChargeFilter) => void;
  readonly onSearchChange: (next: string) => void;
  readonly onOpenAction: (kind: ChargeActionKind, charge: DashboardChargeDto) => void;
  readonly onOpenCharge?: (charge: DashboardChargeDto) => void;
  readonly onCreatePayment: () => void;
  /** Row to highlight, e.g. the charge just created. */
  readonly highlightedChargeId?: string | null;
  readonly activityItems: readonly ActivityItemDto[];
  readonly activityNextCursor: string | null;
  readonly activityLoadingMore: boolean;
  readonly onLoadMoreActivity: () => void;
  readonly historyChargeId: string | null;
  readonly historyDetail: DashboardChargeDetailDto | null;
  readonly historyError: string | null;
  readonly historyLoading: boolean;
  readonly onOpenHistory: (chargeId: string, toggle?: boolean) => void;
}

const ACTIVITY_LABELS: Record<ActivityItemDto['type'], string> = {
  payment_received: 'Pago recibido',
  charge_created: 'Cobro creado',
  reminder_sent: 'Recordatorio',
  charge_cancelled: 'Cobro cancelado',
  charge_updated: 'Cobro actualizado',
};

const BADGE_CLASS: Record<ChargeBadge, string> = {
  pending: 'is-pending',
  overdue: 'is-overdue',
  paid: 'is-paid',
  cancelled: 'is-cancelled',
};

function statusDetail(charge: DashboardChargeDto): string {
  if (charge.status === 'paid' && charge.paidAt) {
    return `${PAYMENT_METHOD_LABELS[charge.paymentMethod ?? 'other']} · ${formatInstant(charge.paidAt)}`;
  }
  if (charge.status === 'cancelled' && charge.cancelledAt) {
    return `Cancelado · ${formatInstant(charge.cancelledAt)}`;
  }
  if (charge.status === 'pending' && charge.paidCents > 0) {
    const dueLabel = charge.dueDate ? ` · vence ${formatDate(charge.dueDate)}` : '';
    return `Abono ${formatMxnCents(charge.paidCents)} · saldo ${formatMxnCents(Math.max(charge.amountCents - charge.paidCents, 0))}${dueLabel}`;
  }
  return charge.dueDate ? `Vence ${formatDate(charge.dueDate)}` : 'Sin vencimiento';
}

function privateMeta(charge: DashboardChargeDto): string | null {
  const parts: string[] = [];
  if (charge.note) parts.push(charge.note);
  if (charge.tags.length > 0) parts.push(charge.tags.join(' · '));
  return parts.length > 0 ? parts.join(' · ') : null;
}

export function PaymentsListView({
  charges,
  summary,
  trend,
  filter,
  filterCounts,
  search,
  onFilterChange,
  onSearchChange,
  onOpenAction,
  onOpenCharge,
  onCreatePayment,
  highlightedChargeId,
  activityItems,
  activityNextCursor,
  activityLoadingMore,
  onLoadMoreActivity,
  historyChargeId,
  historyDetail,
  historyError,
  historyLoading,
  onOpenHistory,
}: PaymentsListViewProps) {
  /** Direct 1-tap Reminder + Mark Paid for pending charges; Edit/Cancel in "⋯". */
  function renderActions(charge: DashboardChargeDto) {
    const canOpenEdit = (['concept', 'dueDate', 'amountCents', 'note', 'tags'] as const).some((field) => canEdit(charge, field));
    const editAction = { kind: 'edit' as const, label: 'Editar', icon: <EditIcon /> };
    const secondary: { kind: ChargeActionKind; label: string; icon: JSX.Element }[] =
      charge.status === 'pending'
        ? [...(canOpenEdit ? [editAction] : []), { kind: 'cancel' as const, label: 'Cancelar cobro', icon: <XIcon /> }]
        : canOpenEdit
          ? [editAction]
          : [];
    return (
      <div className="db-row-actions db-row-actions-compact">
        <button type="button" className="db-action-btn" aria-expanded={historyChargeId === charge.chargeId} onClick={() => onOpenHistory(charge.chargeId, true)}>
          <span>Historial</span>
        </button>
        {charge.status === 'pending' && (
          <>
            {onOpenCharge && (
              <button type="button" className="db-action-btn" onClick={() => onOpenCharge(charge)}>
                <QrCodeIcon />
                <span>Ver QR</span>
              </button>
            )}
            <button type="button" className="db-action-btn is-remind" onClick={() => onOpenAction('reminder', charge)}>
              <BellIcon />
              <span>Recordar</span>
            </button>
            <button type="button" className="db-action-btn is-ok" onClick={() => onOpenAction('payment', charge)}>
              <CheckIcon />
              <span>Pagado</span>
            </button>
          </>
        )}
        {secondary.length > 0 && (
          <details className="db-row-menu">
            <summary className="db-action-btn" aria-label={`Más acciones para ${charge.concept} de ${charge.customerName}`}>
              ⋯
            </summary>
            <div className="db-row-menu-list">
              {secondary.map((item) => (
                <button
                  key={item.kind}
                  type="button"
                  onClick={(event) => {
                    event.currentTarget.closest('details')?.removeAttribute('open');
                    onOpenAction(item.kind, charge);
                  }}
                >
                  {item.icon}
                  <span>{item.label}</span>
                </button>
              ))}
            </div>
          </details>
        )}
      </div>
    );
  }

  function renderHistory() {
    if (historyLoading) return <p className="db-muted">Cargando historial…</p>;
    if (historyError) {
      return (
        <p role="alert" className="db-error-banner">
          {historyError}
        </p>
      );
    }
    const meta = historyDetail ? privateMeta(historyDetail.charge) : null;
    if (!historyDetail || (historyDetail.timeline.length === 0 && !meta)) {
      return <p className="db-muted">Este cobro todavía no tiene movimientos.</p>;
    }
    return (
      <div className="db-stack">
        {meta && <p className="db-muted">{meta}</p>}
      <ol className="db-stack">
        {historyDetail.timeline.map((item) => (
          <li key={item.id}>
            <strong>{ACTIVITY_LABELS[item.type]}</strong>
            <span className="db-muted">
              {' '}
              · {formatInstant(item.occurredAt)} · {formatMxnCents(item.amountCents)}
            </span>
          </li>
        ))}
      </ol>
      </div>
    );
  }

  const trendMax =
    trend && trend.buckets.length > 0
      ? Math.max(1, ...trend.buckets.map((bucket) => Math.max(bucket.collectedCents, bucket.issuedCents)))
      : 1;

  return (
    <div className="db-stack">
      <div className="db-section-header">
        <div>
          <h2>Movimientos y balance</h2>
          <p className="db-muted">
            {charges.totals.count} {charges.totals.count === 1 ? 'cobro' : 'cobros'} · {formatMxnCents(charges.totals.amountCents)}
          </p>
        </div>
        <button type="button" className="db-btn-accent" onClick={onCreatePayment}>
          <PlusIcon />
          <span>Nuevo cobro</span>
        </button>
      </div>

      {summary && (
        <section className="v3-balance-strip" aria-label="Resumen financiero">
          <div className="v3-balance-grid">
            <div className="v3-balance-card">
              <span>Cobrado en el periodo</span>
              <strong>{formatMxnCents(summary.collected.amountCents)}</strong>
              <small>
                {summary.collected.count} {summary.collected.count === 1 ? 'pago' : 'pagos'}
              </small>
            </div>
            <div className="v3-balance-card">
              <span>Por cobrar</span>
              <strong className={summary.outstanding.amountCents > 0 ? 'is-warn' : ''}>
                {formatMxnCents(summary.outstanding.amountCents)}
              </strong>
              <small>
                {summary.outstanding.count} {summary.outstanding.count === 1 ? 'pendiente' : 'pendientes'}
                {summary.overdue.count > 0 ? ` · ${summary.overdue.count} venc.` : ''}
              </small>
            </div>
          </div>

          {trend && trend.buckets.length > 0 && (
            <div className="v2-trend" aria-label="Cobrado frente a solicitado en el periodo">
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
                    title={`${bucket.start}: cobrado ${formatMxnCents(bucket.collectedCents)}, solicitado ${formatMxnCents(bucket.issuedCents)}`}
                  >
                    <span
                      className="v2-trend-bar is-collected"
                      style={{ height: `${Math.max((bucket.collectedCents / trendMax) * 100, bucket.collectedCents > 0 ? 4 : 0)}%` }}
                    />
                    <span
                      className="v2-trend-bar is-issued"
                      style={{ height: `${Math.max((bucket.issuedCents / trendMax) * 100, bucket.issuedCents > 0 ? 4 : 0)}%` }}
                    />
                  </div>
                ))}
              </div>
            </div>
          )}
        </section>
      )}

      <section className="db-card db-stack" aria-label="Listado de cobros">
        <div className="db-section-header">
          <div className="db-filter-row" role="group" aria-label="Filtrar pagos por estatus">
            {CHARGE_FILTERS.map(({ id, label }) => (
              <button
                key={id}
                type="button"
                aria-pressed={filter === id}
                className="db-filter-pill"
                onClick={() => onFilterChange(id)}
              >
                {label} ({filterCounts[id]})
              </button>
            ))}
          </div>

          <input
            type="search"
            value={search}
            onChange={(event) => onSearchChange(event.target.value)}
            placeholder="Buscar cliente o concepto..."
            aria-label="Buscar pagos"
            className="db-search-input"
          />
        </div>

        {filterCounts.all === 0 ? (
          <div className="db-empty-state">
            <strong>Aún no tienes cobros</strong>
            <p className="db-muted">Crea tu primer cobro y aparecerá aquí con su estatus.</p>
            <button type="button" className="db-btn-accent" onClick={onCreatePayment}>
              <PlusIcon />
              <span>Crear mi primer cobro</span>
            </button>
          </div>
        ) : charges.charges.length === 0 ? (
          <p className="db-muted">No hay cobros que coincidan con este estatus o búsqueda.</p>
        ) : (
          <>
            {/* Mobile-first Cards (< 768px) */}
            <div className="db-charges-cards">
              {charges.charges.map((charge) => {
                const badge = chargeBadge(charge);
                return (
                  <article key={charge.chargeId} className={`db-charge-card${charge.chargeId === highlightedChargeId ? ' is-new' : ''}`}>
                    <div className="db-charge-card-top">
                      <div>
                        <strong>{charge.customerName}</strong>
                        <p className="db-muted">{charge.concept}</p>
                        <p className="db-muted">{statusDetail(charge)}</p>
                        {privateMeta(charge) && <p className="db-muted">{privateMeta(charge)}</p>}
                      </div>
                      <div style={{ textAlign: 'right' }}>
                        <div className="db-charge-amount">{formatMxnCents(charge.amountCents)}</div>
                        <span className={`db-badge ${BADGE_CLASS[badge]}`}>{CHARGE_BADGE_LABELS[badge]}</span>
                      </div>
                    </div>
                    {renderActions(charge)}
                    {historyChargeId === charge.chargeId && renderHistory()}
                  </article>
                );
              })}
            </div>

            {/* Desktop Table (>= 768px) */}
            <div className="db-table-wrap">
              <table className="db-table">
                <thead>
                  <tr>
                    <th>Cliente</th>
                    <th>Concepto</th>
                    <th className="text-right">Monto</th>
                    <th>Estatus</th>
                    <th className="text-right">Acciones</th>
                  </tr>
                </thead>
                <tbody>
                  {charges.charges.map((charge) => {
                    const badge = chargeBadge(charge);
                    return (
                      <Fragment key={charge.chargeId}>
                      <tr className={charge.chargeId === highlightedChargeId ? 'is-new' : undefined}>
                        <td>
                          <strong>{charge.customerName}</strong>
                        </td>
                        <td>
                          {charge.concept}
                          {privateMeta(charge) && <div className="db-muted">{privateMeta(charge)}</div>}
                        </td>
                        <td className="text-right tabular">
                          <strong>{formatMxnCents(charge.amountCents)}</strong>
                        </td>
                        <td>
                          <span className={`db-badge ${BADGE_CLASS[badge]}`}>{CHARGE_BADGE_LABELS[badge]}</span>
                          <div className="db-muted">{statusDetail(charge)}</div>
                        </td>
                        <td className="text-right">{renderActions(charge)}</td>
                      </tr>
                      {historyChargeId === charge.chargeId && (
                        <tr>
                          <td colSpan={5}>{renderHistory()}</td>
                        </tr>
                      )}
                      </Fragment>
                    );
                  })}
                </tbody>
              </table>
            </div>
          </>
        )}
      </section>

      <section className="db-card db-stack" aria-label="Movimientos recientes">
        <h3>Movimientos recientes</h3>
        {activityItems.length === 0 ? (
          <p className="db-muted">Aún no hay movimientos registrados.</p>
        ) : (
          <ul className="v2-activity-list">
            {activityItems.map((item) => (
              <li key={item.id}>
                <button type="button" className="v2-activity-row" onClick={() => onOpenHistory(item.chargeId)}>
                  <span>
                    <strong>{ACTIVITY_LABELS[item.type]}</strong> · {item.customerName} · {item.concept}
                  </span>
                  <span className="db-muted tabular">
                    {formatMxnCents(item.amountCents)} · {formatInstant(item.occurredAt)}
                  </span>
                </button>
              </li>
            ))}
          </ul>
        )}
        {activityNextCursor && (
          <button type="button" className="db-btn-secondary" disabled={activityLoadingMore} onClick={onLoadMoreActivity}>
            {activityLoadingMore ? 'Cargando…' : 'Cargar más movimientos'}
          </button>
        )}
      </section>
    </div>
  );
}
