import { useId, useState, type FormEvent } from 'react';
import type { CustomerRowDto } from '@platform/contracts';
import {
  CONCEPT_MAX_LENGTH,
  SCHEDULE_CHANNEL_LABELS,
  SCHEDULE_FREQUENCY_LABELS,
  scheduleChannelOptions,
  customerDisplayLabel,
  formatDate,
  formatMxnCents,
  pesosToCents,
  todayInMexico,
  type ClientGroup,
  type CustomerProfileRecord,
  type ScheduleDeliveryChannel,
  type ScheduleFrequency,
  type ScheduledCharge,
  type ScheduledChargeInput,
} from '../domain/dashboard';
import {
  BoltIcon,
  CalendarClockIcon,
  PlusIcon,
  RepeatIcon,
  TrashIcon,
  XIcon,
} from './DashboardIcons';

export interface SchedulePrefill {
  readonly customerId?: string;
  readonly groupId?: string;
  readonly concept?: string;
  readonly amountPesos?: string;
}

interface ScheduledChargesViewProps {
  readonly schedules: readonly ScheduledCharge[];
  readonly customers: readonly CustomerRowDto[];
  readonly customerDetails: Readonly<Record<string, CustomerProfileRecord>>;
  readonly groups: readonly ClientGroup[];
  readonly prefill?: SchedulePrefill | null;
  readonly paymentLinks: boolean;
  readonly onClearPrefill: () => void;
  readonly onCreateSchedule: (input: ScheduledChargeInput) => Promise<void>;
  readonly onUpdateSchedule: (scheduleId: string, input: ScheduledChargeInput) => Promise<void>;
  readonly onToggleSchedule: (scheduleId: string) => Promise<void>;
  readonly onRunNow: (schedule: ScheduledCharge) => Promise<void>;
  readonly onDeleteSchedule: (scheduleId: string) => Promise<void>;
}

export function ScheduledChargesView({
  schedules,
  customers,
  customerDetails,
  groups,
  prefill,
  paymentLinks,
  onClearPrefill,
  onCreateSchedule,
  onUpdateSchedule,
  onToggleSchedule,
  onRunNow,
  onDeleteSchedule,
}: ScheduledChargesViewProps) {
  const baseId = useId();
  const initialTarget = prefill?.groupId
    ? `group:${prefill.groupId}`
    : prefill?.customerId
      ? `client:${prefill.customerId}`
      : groups[0]
        ? `group:${groups[0].groupId}`
        : customers[0]
          ? `client:${customers[0].customerId}`
          : '';

  const [formOpen, setFormOpen] = useState(Boolean(prefill));
  const [editingId, setEditingId] = useState<string | null>(null);
  const [targetKey, setTargetKey] = useState(initialTarget);
  const [title, setTitle] = useState('');
  const [concept, setConcept] = useState(prefill?.concept || 'Mensualidad');
  const [amount, setAmount] = useState(prefill?.amountPesos || '500');
  const [frequency, setFrequency] = useState<ScheduleFrequency>('monthly');
  const [nextRunDate, setNextRunDate] = useState(todayInMexico());
  const [runTime, setRunTime] = useState('09:00');
  const [channel, setChannel] = useState<ScheduleDeliveryChannel>('CODI_PUSH');
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [runningId, setRunningId] = useState<string | null>(null);

  const nextActive = schedules
    .filter((s) => s.active)
    .sort((a, b) => a.nextRunDate.localeCompare(b.nextRunDate))[0];

  function handleTargetChange(next: string) {
    setTargetKey(next);
    if (next.startsWith('group:')) {
      const grp = groups.find((g) => g.groupId === next.slice(6));
      if (grp) {
        setConcept(grp.defaultConcept);
        setAmount(String(grp.unitAmountCents / 100));
        if (grp.defaultFrequency) setFrequency(grp.defaultFrequency);
      }
    }
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (saving) return;
    const amountCents = pesosToCents(amount);
    if (!targetKey) {
      setError('Selecciona un cliente o grupo para programar el cobro.');
      return;
    }
    if (!concept.trim()) {
      setError('Escribe un concepto para el cobro programado.');
      return;
    }
    if (amountCents === null) {
      setError('Ingresa un monto mayor a $0.00 MXN.');
      return;
    }
    if (!nextRunDate) {
      setError('Selecciona la fecha del próximo cobro.');
      return;
    }

    const isGroup = targetKey.startsWith('group:');
    const rawId = targetKey.slice(targetKey.indexOf(':') + 1);
    const group = isGroup ? groups.find((g) => g.groupId === rawId) : undefined;
    const client = !isGroup ? customers.find((c) => c.customerId === rawId) : undefined;
    const targetName = group?.name ?? client?.name ?? 'Destinatario';
    const activeMembers = group
      ? group.memberIds.filter((id) => customers.some((c) => c.customerId === id)).length
      : 1;
    const memberCount = Math.max(1, activeMembers);

    const input: ScheduledChargeInput = {
      title: title.trim() || `${concept.trim()} · ${targetName}`,
      targetType: isGroup ? 'group' : 'client',
      targetId: rawId,
      targetName,
      memberCount,
      concept: concept.trim(),
      unitAmountCents: amountCents,
      frequency,
      nextRunDate,
      runTime,
      channel,
    };
    setSaving(true);
    setError(null);
    try {
      if (editingId) await onUpdateSchedule(editingId, input);
      else await onCreateSchedule(input);
      setFormOpen(false);
      setEditingId(null);
      setTitle('');
      setError(null);
      onClearPrefill();
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'No fue posible guardar el cobro programado.');
    } finally {
      setSaving(false);
    }
  }

  function startEdit(item: ScheduledCharge) {
    const offered = scheduleChannelOptions(paymentLinks).some((option) => option.id === item.channel);
    setEditingId(item.scheduleId);
    setTargetKey(`${item.targetType}:${item.targetId}`);
    setTitle(item.title);
    setConcept(item.concept);
    setAmount((item.unitAmountCents / 100).toFixed(2));
    setFrequency(item.frequency);
    setNextRunDate(item.nextRunDate);
    setRunTime(item.runTime);
    setChannel(offered ? item.channel : 'CODI_PUSH');
    setFormOpen(true);
    setError(null);
  }

  async function handleExecuteNow(schedule: ScheduledCharge) {
    setRunningId(schedule.scheduleId);
    try {
      await onRunNow(schedule);
    } finally {
      setRunningId(null);
    }
  }

  return (
    <div className="db-stack">
      <div className="db-section-header">
        <div>
          <h2>Cobros programados</h2>
          <p className="db-muted">
            Guarda tus cobros recurrentes por CoDi® y genéralos con un toque cuando llegue la fecha.
          </p>
        </div>
        <button
          type="button"
          className="db-btn-accent"
          onClick={() => {
            setFormOpen((open) => {
              if (open) setEditingId(null);
              return !open;
            });
            setError(null);
          }}
        >
          {formOpen ? <XIcon /> : <PlusIcon />}
          <span>{formOpen ? 'Cerrar' : 'Programar cobro'}</span>
        </button>
      </div>

      {nextActive && (
        <article className="v2-next-schedule-card v2-next-schedule-wide">
          <div>
            <div className="v2-next-schedule-head">
              <span className="v2-next-eyebrow">PRÓXIMO COBRO PROGRAMADO</span>
              <span className="v2-dark-pill">{SCHEDULE_FREQUENCY_LABELS[nextActive.frequency]}</span>
            </div>
            <strong>
              {formatDate(nextActive.nextRunDate)} · {nextActive.runTime} hrs — {nextActive.title}
            </strong>
            <p>
              {nextActive.targetType === 'group'
                ? `Grupo ${nextActive.targetName} (${nextActive.memberCount} clientes)`
                : nextActive.targetName}{' '}
              · <span className="tabular">{formatMxnCents(nextActive.totalAmountCents)}</span> vía{' '}
              {SCHEDULE_CHANNEL_LABELS[nextActive.channel]}
            </p>
          </div>
          <CalendarClockIcon />
        </article>
      )}

      {formOpen && (
        <form className="db-card db-stack" onSubmit={handleSubmit} noValidate aria-label={editingId ? 'Editar cobro programado' : 'Nuevo cobro programado'}>
          <div>
            <h3>{editingId ? 'Editar cobro programado' : 'Nueva plantilla de cobro recurrente'}</h3>
            <p className="db-muted">Elige un cliente o grupo, la frecuencia y el canal. Guardar no cobra a nadie.</p>
          </div>

          <div className="db-form-grid">
            <div className="form-field db-field-full">
              <label htmlFor={`${baseId}-target`}>Destinatario (cliente o grupo) *</label>
              <select
                id={`${baseId}-target`}
                value={targetKey}
                onChange={(e) => handleTargetChange(e.target.value)}
              >
                <option value="">Selecciona cliente o grupo…</option>
                {groups.length > 0 && (
                  <optgroup label="Grupos de cobro">
                    {groups.map((grp) => (
                      <option key={grp.groupId} value={`group:${grp.groupId}`}>
                        Grupo: {grp.name} ({grp.memberIds.length} clientes · {formatMxnCents(grp.unitAmountCents)} c/u)
                      </option>
                    ))}
                  </optgroup>
                )}
                {customers.length > 0 && (
                  <optgroup label="Clientes individuales">
                    {customers.map((row) => {
                      const detail = customerDetails[row.customerId];
                      return (
                        <option key={row.customerId} value={`client:${row.customerId}`}>
                          {detail ? customerDisplayLabel(detail) : row.name}
                        </option>
                      );
                    })}
                  </optgroup>
                )}
              </select>
            </div>

            <div className="form-field">
              <label htmlFor={`${baseId}-concept`}>Concepto *</label>
              <input
                id={`${baseId}-concept`}
                maxLength={CONCEPT_MAX_LENGTH}
                value={concept}
                onChange={(e) => setConcept(e.target.value)}
                required
              />
            </div>

            <div className="form-field">
              <label htmlFor={`${baseId}-amount`}>Monto por cliente (MXN) *</label>
              <input
                id={`${baseId}-amount`}
                type="number"
                min="0.01"
                step="0.01"
                inputMode="decimal"
                value={amount}
                onChange={(e) => setAmount(e.target.value)}
                required
              />
            </div>

            <div className="form-field">
              <label htmlFor={`${baseId}-freq`}>Frecuencia</label>
              <select
                id={`${baseId}-freq`}
                value={frequency}
                onChange={(e) => setFrequency(e.target.value as ScheduleFrequency)}
              >
                {Object.entries(SCHEDULE_FREQUENCY_LABELS).map(([key, label]) => (
                  <option key={key} value={key}>
                    {label}
                  </option>
                ))}
              </select>
            </div>

            <div className="form-field">
              <label htmlFor={`${baseId}-channel`}>Canal</label>
              <select
                id={`${baseId}-channel`}
                value={channel}
                onChange={(e) => setChannel(e.target.value as ScheduleDeliveryChannel)}
              >
                {scheduleChannelOptions(paymentLinks).map((item) => (
                  <option key={item.id} value={item.id}>
                    {item.label}
                  </option>
                ))}
              </select>
            </div>

            <div className="form-field">
              <label htmlFor={`${baseId}-date`}>Próxima fecha *</label>
              <input
                id={`${baseId}-date`}
                type="date"
                min={todayInMexico()}
                value={nextRunDate}
                onChange={(e) => setNextRunDate(e.target.value)}
                required
              />
            </div>

            <div className="form-field">
              <label htmlFor={`${baseId}-time`}>Hora de envío</label>
              <input
                id={`${baseId}-time`}
                type="time"
                value={runTime}
                onChange={(e) => setRunTime(e.target.value)}
              />
            </div>

            <div className="form-field db-field-full">
              <label htmlFor={`${baseId}-title`}>Etiqueta interna (opcional)</label>
              <input
                id={`${baseId}-title`}
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                placeholder="Ej. Mensualidad Pilates · Día 1"
              />
            </div>
          </div>

          {error && (
            <p role="alert" className="db-error-banner">
              {error}
            </p>
          )}

          <div className="db-row-actions">
            <button type="submit" className="db-btn-accent" disabled={saving}>
              <CalendarClockIcon />
              <span>{saving ? 'Guardando…' : editingId ? 'Guardar cambios' : 'Guardar programación'}</span>
            </button>
            <button
              type="button"
              className="db-btn-secondary"
              disabled={saving}
              onClick={() => {
                setFormOpen(false);
                setEditingId(null);
                onClearPrefill();
              }}
            >
              Cancelar
            </button>
          </div>
        </form>
      )}

      {schedules.length === 0 ? (
        <div className="db-card db-empty-state">
          <strong>Aún no tienes cobros programados</strong>
          <p className="db-muted">
            Programa mensualidades, igualas o cobros futuros a clientes y grupos para evitar olvidos.
          </p>
          <button type="button" className="db-btn-accent" onClick={() => setFormOpen(true)}>
            <PlusIcon />
            <span>Programar primer cobro</span>
          </button>
        </div>
      ) : (
        <div className="v2-cards-grid">
          {schedules.map((item) => {
            const busy = runningId === item.scheduleId;
            return (
              <article key={item.scheduleId} className={`db-card v2-schedule-card${item.active ? '' : ' is-paused'}`}>
                <div className="v2-group-top">
                  <div>
                    <h3>{item.title}</h3>
                    <p className="db-muted">
                      {item.targetType === 'group'
                        ? `Grupo: ${item.targetName} (${item.memberCount} clientes)`
                        : `Cliente: ${item.targetName}`}
                    </p>
                  </div>
                  <strong className="v2-schedule-amount tabular">{formatMxnCents(item.totalAmountCents)}</strong>
                </div>

                <div className="v2-schedule-badges">
                  <span className="v2-badge-purple">
                    <RepeatIcon />
                    <span>{SCHEDULE_FREQUENCY_LABELS[item.frequency]}</span>
                  </span>
                  <span className="v2-badge-info">{SCHEDULE_CHANNEL_LABELS[item.channel]}</span>
                  <span className={`db-badge ${item.active ? 'is-paid' : 'is-cancelled'}`}>
                    {item.active ? 'Activo' : 'Pausado'}
                  </span>
                </div>

                <div className="v2-schedule-footer">
                  <span className="db-muted">
                    Siguiente: <strong>{formatDate(item.nextRunDate)} · {item.runTime} hrs</strong>
                  </span>
                  <div className="v2-schedule-actions">
                    <button
                      type="button"
                      className="db-action-btn is-ok"
                      disabled={busy}
                      onClick={() => void handleExecuteNow(item)}
                    >
                      <BoltIcon />
                      <span>{busy ? 'Generando…' : 'Generar ahora'}</span>
                    </button>
                    <button type="button" className="db-action-btn" onClick={() => startEdit(item)}>
                      Editar
                    </button>
                    <button
                      type="button"
                      className="db-action-btn"
                      onClick={() => onToggleSchedule(item.scheduleId)}
                    >
                      {item.active ? 'Pausar' : 'Activar'}
                    </button>
                    <button
                      type="button"
                      className="db-action-btn v2-danger-text"
                      aria-label={`Eliminar programación ${item.title}`}
                      onClick={() => {
                        if (window.confirm(`¿Eliminar el cobro programado "${item.title}"?`)) {
                          void onDeleteSchedule(item.scheduleId);
                        }
                      }}
                    >
                      <TrashIcon />
                    </button>
                  </div>
                </div>
              </article>
            );
          })}
        </div>
      )}
    </div>
  );
}
