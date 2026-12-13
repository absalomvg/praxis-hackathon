import { useId, useState, type FormEvent } from 'react';
import type { CustomerRowDto, PaymentMethodDto } from '@platform/contracts';
import {
  CONCEPT_MAX_LENGTH,
  SCHEDULE_FREQUENCY_LABELS,
  customerDisplayLabel,
  formatMxnCents,
  pesosToCents,
  type ClientGroup,
  type ClientGroupInput,
  type CustomerProfileRecord,
  type ScheduleFrequency,
} from '../domain/dashboard';
import {
  BoltIcon,
  CalendarClockIcon,
  EditIcon,
  PlusIcon,
  RepeatIcon,
  TrashIcon,
  UsersIcon,
  XIcon,
} from './DashboardIcons';

interface GroupsViewProps {
  readonly groups: readonly ClientGroup[];
  readonly customers: readonly CustomerRowDto[];
  readonly customerDetails: Readonly<Record<string, CustomerProfileRecord>>;
  readonly onCreateGroup: (input: ClientGroupInput) => Promise<void>;
  readonly onUpdateGroup: (groupId: string, input: ClientGroupInput) => Promise<void>;
  readonly onDeleteGroup: (groupId: string) => Promise<void>;
  readonly onChargeGroup: (group: ClientGroup, method: PaymentMethodDto) => Promise<void>;
  readonly onScheduleGroup: (group: ClientGroup) => void;
}

export function GroupsView({
  groups,
  customers,
  customerDetails,
  onCreateGroup,
  onUpdateGroup,
  onDeleteGroup,
  onChargeGroup,
  onScheduleGroup,
}: GroupsViewProps) {
  const baseId = useId();
  const [formOpen, setFormOpen] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [defaultConcept, setDefaultConcept] = useState('Mensualidad');
  const [unitAmount, setUnitAmount] = useState('500');
  const [frequency, setFrequency] = useState<ScheduleFrequency>('monthly');
  const [memberIds, setMemberIds] = useState<string[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [listError, setListError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [chargingGroupId, setChargingGroupId] = useState<string | null>(null);

  function openNew() {
    setEditingId(null);
    setName('');
    setDescription('');
    setDefaultConcept('Mensualidad');
    setUnitAmount('500');
    setFrequency('monthly');
    setMemberIds(customers.slice(0, 3).map((c) => c.customerId));
    setError(null);
    setFormOpen(true);
  }

  function openEdit(group: ClientGroup) {
    setEditingId(group.groupId);
    setName(group.name);
    setDescription(group.description);
    setDefaultConcept(group.defaultConcept);
    setUnitAmount(String(group.unitAmountCents / 100));
    setFrequency(group.defaultFrequency ?? 'monthly');
    setMemberIds([...group.memberIds]);
    setError(null);
    setFormOpen(true);
  }

  function toggleMember(customerId: string) {
    setMemberIds((prev) =>
      prev.includes(customerId) ? prev.filter((id) => id !== customerId) : [...prev, customerId],
    );
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (saving) return;
    const amountCents = pesosToCents(unitAmount);
    if (!name.trim()) {
      setError('Escribe un nombre para el grupo (ej. Clase Pilates Martes).');
      return;
    }
    if (!defaultConcept.trim()) {
      setError('Escribe el concepto de cobro para este grupo.');
      return;
    }
    if (amountCents === null) {
      setError('Ingresa una cuota por integrante mayor a $0.00.');
      return;
    }
    if (memberIds.length === 0) {
      setError('Selecciona al menos un cliente para integrar el grupo.');
      return;
    }
    const payload: ClientGroupInput = {
      name: name.trim(),
      description: description.trim(),
      defaultConcept: defaultConcept.trim(),
      unitAmountCents: amountCents,
      memberIds,
      defaultFrequency: frequency,
    };
    setSaving(true);
    setError(null);
    try {
      if (editingId) await onUpdateGroup(editingId, payload);
      else await onCreateGroup(payload);
      setFormOpen(false);
      setEditingId(null);
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'No fue posible guardar el grupo.');
    } finally {
      setSaving(false);
    }
  }

  async function handleRunGroupCharge(group: ClientGroup) {
    if (chargingGroupId) return;
    setListError(null);
    setChargingGroupId(group.groupId);
    try {
      await onChargeGroup(group, 'CODI_PUSH');
    } catch (caught) {
      setListError(caught instanceof Error ? caught.message : 'No fue posible generar los cobros del grupo.');
    } finally {
      setChargingGroupId(null);
    }
  }

  return (
    <div className="db-stack">
      <div className="db-section-header">
        <div>
          <h2>Grupos de cobro</h2>
          <p className="db-muted">
            Agrupa clientes con la misma cuota (clases, mantenimientos, mensualidades) y créales sus cobros CoDi® con un toque.
          </p>
        </div>
        <button
          type="button"
          className="db-btn-primary"
          onClick={() => (formOpen ? setFormOpen(false) : openNew())}
        >
          {formOpen ? <XIcon /> : <PlusIcon />}
          <span>{formOpen ? 'Cerrar' : 'Crear grupo'}</span>
        </button>
      </div>

      {listError && (
        <p role="alert" className="db-error-banner">
          {listError}
        </p>
      )}

      {formOpen && (
        <form className="db-card db-stack" onSubmit={handleSubmit} noValidate aria-label="Formulario de grupo">
          <div>
            <h3>{editingId ? 'Editar grupo' : 'Nuevo grupo de cobro'}</h3>
            <p className="db-muted">Define la tarifa por integrante y selecciona quiénes pertenecen al grupo.</p>
          </div>

          <div className="db-form-grid">
            <div className="form-field">
              <label htmlFor={`${baseId}-name`}>Nombre del grupo *</label>
              <input
                id={`${baseId}-name`}
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="Ej. Clase Pilates Martes"
                required
              />
            </div>
            <div className="form-field">
              <label htmlFor={`${baseId}-concept`}>Concepto predeterminado *</label>
              <input
                id={`${baseId}-concept`}
                maxLength={CONCEPT_MAX_LENGTH}
                value={defaultConcept}
                onChange={(e) => setDefaultConcept(e.target.value)}
                placeholder="Ej. Mensualidad Pilates"
                required
              />
            </div>
            <div className="form-field">
              <label htmlFor={`${baseId}-amount`}>Cuota por cliente (MXN) *</label>
              <input
                id={`${baseId}-amount`}
                type="number"
                min="0.01"
                step="0.01"
                inputMode="decimal"
                value={unitAmount}
                onChange={(e) => setUnitAmount(e.target.value)}
                required
              />
            </div>
            <div className="form-field">
              <label htmlFor={`${baseId}-freq`}>Frecuencia sugerida</label>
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
            <div className="form-field db-field-full">
              <label htmlFor={`${baseId}-desc`}>Descripción (opcional)</label>
              <input
                id={`${baseId}-desc`}
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                placeholder="Ej. Sesiones de martes y jueves 7:00 PM"
              />
            </div>
          </div>

          <div className="db-stack" style={{ gap: '8px' }}>
            <span className="v2-method-heading">
              Integrantes del grupo ({memberIds.length} seleccionados)
            </span>
            {customers.length === 0 ? (
              <p className="db-muted">Primero registra al menos un cliente en la pestaña Clientes.</p>
            ) : (
              <div className="v2-member-picker">
                {customers.map((row) => {
                  const detail = customerDetails[row.customerId];
                  const checked = memberIds.includes(row.customerId);
                  return (
                    <label key={row.customerId} className={`v2-member-option${checked ? ' is-selected' : ''}`}>
                      <input
                        type="checkbox"
                        checked={checked}
                        onChange={() => toggleMember(row.customerId)}
                      />
                      <span>{detail ? customerDisplayLabel(detail) : row.name}</span>
                    </label>
                  );
                })}
              </div>
            )}
          </div>

          {error && (
            <p role="alert" className="db-error-banner">
              {error}
            </p>
          )}

          <div className="db-row-actions">
            <button type="submit" className="db-btn-accent" disabled={saving}>
              <UsersIcon />
              <span>{saving ? 'Guardando…' : editingId ? 'Guardar cambios' : 'Guardar grupo'}</span>
            </button>
            <button type="button" className="db-btn-secondary" disabled={saving} onClick={() => setFormOpen(false)}>
              Cancelar
            </button>
          </div>
        </form>
      )}

      {groups.length === 0 ? (
        <div className="db-card db-empty-state">
          <strong>Aún no tienes grupos de cobro</strong>
          <p className="db-muted">
            Crea un grupo para cobrar una misma cuota a varios clientes al mismo tiempo o programarlo cada mes.
          </p>
          <button type="button" className="db-btn-accent" onClick={openNew}>
            <PlusIcon />
            <span>Crear mi primer grupo</span>
          </button>
        </div>
      ) : (
        <div className="v2-cards-grid">
          {groups.map((group) => {
            const validMembers = group.memberIds.filter((id) =>
              customers.some((c) => c.customerId === id),
            );
            const memberCount = validMembers.length;
            const totalCents = group.unitAmountCents * memberCount;
            const busy = chargingGroupId === group.groupId;

            return (
              <article key={group.groupId} className="db-card v2-group-card">
                <div className="v2-group-top">
                  <div>
                    <h3>{group.name}</h3>
                    <p className="db-muted">{group.description || group.defaultConcept}</p>
                  </div>
                  {group.defaultFrequency && (
                    <span className="v2-badge-purple">
                      <RepeatIcon />
                      <span>{SCHEDULE_FREQUENCY_LABELS[group.defaultFrequency]}</span>
                    </span>
                  )}
                </div>

                <div className="v2-group-stats">
                  <div>
                    <span>Integrantes</span>
                    <strong className="tabular">
                      {memberCount} {memberCount === 1 ? 'cliente' : 'clientes'}
                    </strong>
                  </div>
                  <div>
                    <span>Cuota c/u</span>
                    <strong className="tabular">{formatMxnCents(group.unitAmountCents)}</strong>
                  </div>
                  <div>
                    <span>Total del grupo</span>
                    <strong className="tabular v2-ok-text">{formatMxnCents(totalCents)}</strong>
                  </div>
                </div>

                <div className="v2-group-actions">
                  <button
                    type="button"
                    className="db-btn-accent"
                    disabled={busy}
                    onClick={() => void handleRunGroupCharge(group)}
                  >
                    <BoltIcon />
                    <span>{busy ? 'Generando…' : 'Cobrar con CoDi®'}</span>
                  </button>
                  <button type="button" className="db-btn-secondary" onClick={() => onScheduleGroup(group)}>
                    <CalendarClockIcon />
                    <span>Programar</span>
                  </button>
                  <button
                    type="button"
                    className="db-btn-ghost"
                    aria-label={`Editar grupo ${group.name}`}
                    onClick={() => openEdit(group)}
                  >
                    <EditIcon />
                  </button>
                  <button
                    type="button"
                    className="db-btn-ghost v2-danger-text"
                    aria-label={`Eliminar grupo ${group.name}`}
                    onClick={() => {
                      if (
                        window.confirm(
                          `¿Eliminar el grupo "${group.name}"? También se eliminarán los cobros programados ligados a este grupo.`,
                        )
                      ) {
                        void onDeleteGroup(group.groupId);
                      }
                    }}
                  >
                    <TrashIcon />
                  </button>
                </div>
              </article>
            );
          })}
        </div>
      )}
    </div>
  );
}
