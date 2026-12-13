import { useEffect, type FormEvent } from 'react';
import type { DashboardChargeDto, ManualPaymentMethod } from '@platform/contracts';
import {
  CHARGE_FIELD_LABELS,
  CONCEPT_MAX_LENGTH,
  MANUAL_PAYMENT_METHODS,
  NOTE_MAX_LENGTH,
  PAYMENT_METHOD_LABELS,
  TAG_MAX_LENGTH,
  canEdit,
  formatMxnCents,
} from '../domain/dashboard';
import type { ChargeActionKind } from './PaymentsListView';

export type ActiveChargeModal = { kind: ChargeActionKind; charge: DashboardChargeDto };

interface ChargeActionModalProps {
  readonly modal: ActiveChargeModal | null;
  readonly modalErrors: Record<string, string>;
  readonly busy: boolean;
  readonly onClose: () => void;
  readonly onSendReminder: (charge: DashboardChargeDto) => void;
  readonly onManualPayment: (event: FormEvent<HTMLFormElement>, charge: DashboardChargeDto) => void;
  readonly onCancelCharge: (event: FormEvent<HTMLFormElement>, charge: DashboardChargeDto) => void;
  readonly onEditCharge: (event: FormEvent<HTMLFormElement>, charge: DashboardChargeDto) => void;
}

const MODAL_TITLES: Record<ChargeActionKind, string> = {
  reminder: 'Recordatorio por WhatsApp',
  payment: 'Registrar pago manual',
  cancel: 'Cancelar cobro',
  edit: 'Editar cobro',
};

export function ChargeActionModal({
  modal,
  modalErrors,
  busy,
  onClose,
  onSendReminder,
  onManualPayment,
  onCancelCharge,
  onEditCharge,
}: ChargeActionModalProps) {
  useEffect(() => {
    if (!modal) return;
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') onClose();
    }
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [modal, onClose]);

  if (!modal) return null;

  return (
    <div
      className="db-modal-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="dashboard-modal-title"
      onClick={(event) => {
        if (event.target === event.currentTarget) onClose();
      }}
    >
      <div className="db-modal db-stack">
        <div>
          <h3 id="dashboard-modal-title">{MODAL_TITLES[modal.kind]}</h3>
          <p className="db-muted">
            <strong>{modal.charge.customerName}</strong> · {modal.charge.concept} ·{' '}
            <strong className="tabular">{formatMxnCents(modal.charge.amountCents)}</strong>
          </p>
        </div>

        {modalErrors.form && (
          <p role="alert" className="db-error-banner">
            {modalErrors.form}
          </p>
        )}

        {modal.kind === 'reminder' && (
          <div className="db-row-actions">
            <button
              type="button"
              disabled={busy}
              className="db-btn-accent"
              onClick={() => onSendReminder(modal.charge)}
            >
              Abrir borrador de WhatsApp
            </button>
            <button type="button" className="db-btn-secondary" onClick={onClose}>
              Cerrar
            </button>
          </div>
        )}

        {modal.kind === 'payment' && (
          <form className="db-stack" onSubmit={(event) => onManualPayment(event, modal.charge)}>
            <p className="db-muted">
              Saldo pendiente{' '}
              <strong className="tabular">
                {formatMxnCents(Math.max(modal.charge.amountCents - modal.charge.paidCents, 0))}
              </strong>
              {modal.charge.paidCents > 0 ? ` · ya abonado ${formatMxnCents(modal.charge.paidCents)}` : ''}
            </p>
            <div className="form-field">
              <label htmlFor="manual-amount">Monto recibido (MXN)</label>
              <input
                id="manual-amount"
                name="amount"
                type="number"
                inputMode="decimal"
                min="0.01"
                step="0.01"
                defaultValue={Math.max(modal.charge.amountCents - modal.charge.paidCents, 0) / 100}
              />
              {modalErrors.amountCents && (
                <span role="alert" className="field-error">
                  {modalErrors.amountCents}
                </span>
              )}
            </div>
            <div className="form-field">
              <label htmlFor="manual-method">Método de pago recibido</label>
              <select id="manual-method" name="method" defaultValue={'cash' satisfies ManualPaymentMethod}>
                {MANUAL_PAYMENT_METHODS.map((method) => (
                  <option key={method} value={method}>
                    {PAYMENT_METHOD_LABELS[method]}
                  </option>
                ))}
              </select>
            </div>
            <div className="form-field">
              <label htmlFor="manual-note">Nota privada (opcional)</label>
              <textarea id="manual-note" name="note" maxLength={NOTE_MAX_LENGTH} rows={2} defaultValue={modal.charge.note ?? ''} />
            </div>
            <div className="db-row-actions">
              <button type="submit" disabled={busy} className="db-btn-accent">
                {busy ? 'Guardando...' : 'Registrar pago'}
              </button>
              <button type="button" className="db-btn-secondary" onClick={onClose}>
                Cerrar
              </button>
            </div>
          </form>
        )}

        {modal.kind === 'cancel' && (
          <form className="db-stack" onSubmit={(event) => onCancelCharge(event, modal.charge)}>
            <div className="form-field">
              <label htmlFor="cancel-reason">Motivo de cancelación (opcional)</label>
              <input id="cancel-reason" name="reason" maxLength={NOTE_MAX_LENGTH} placeholder="Ej. Cambio de fecha con el cliente" />
            </div>
            <div className="db-row-actions">
              <button type="submit" disabled={busy} className="db-btn-danger">
                {busy ? 'Cancelando…' : 'Confirmar cancelación'}
              </button>
              <button type="button" className="db-btn-secondary" onClick={onClose}>
                Volver
              </button>
            </div>
          </form>
        )}

        {modal.kind === 'edit' && (
          <form className="db-stack" onSubmit={(event) => onEditCharge(event, modal.charge)}>
            {!canEdit(modal.charge, 'concept') &&
              !canEdit(modal.charge, 'dueDate') &&
              !canEdit(modal.charge, 'amountCents') &&
              (canEdit(modal.charge, 'note') || canEdit(modal.charge, 'tags')) && (
                <p className="db-muted">El concepto, el monto y la fecha ya no se pueden cambiar.</p>
              )}
            <div className="form-field">
              <label htmlFor="edit-concept">{CHARGE_FIELD_LABELS.concept}</label>
              <input
                id="edit-concept"
                name="concept"
                maxLength={CONCEPT_MAX_LENGTH}
                defaultValue={modal.charge.concept}
                disabled={!canEdit(modal.charge, 'concept')}
              />
              {modalErrors.concept && <span className="field-error">{modalErrors.concept}</span>}
            </div>
            <div className="db-form-grid">
              <div className="form-field">
                <label htmlFor="edit-amount">{CHARGE_FIELD_LABELS.amountCents} (MXN)</label>
                <input
                  id="edit-amount"
                  name="amount"
                  type="number"
                  min="0.01"
                  step="0.01"
                  defaultValue={modal.charge.amountCents / 100}
                  disabled={!canEdit(modal.charge, 'amountCents')}
                />
                {modalErrors.amountCents && <span className="field-error">{modalErrors.amountCents}</span>}
              </div>
              <div className="form-field">
                <label htmlFor="edit-due">{CHARGE_FIELD_LABELS.dueDate}</label>
                <input
                  id="edit-due"
                  name="dueDate"
                  type="date"
                  defaultValue={modal.charge.dueDate ?? ''}
                  disabled={!canEdit(modal.charge, 'dueDate')}
                />
                {modalErrors.dueDate && <span className="field-error">{modalErrors.dueDate}</span>}
              </div>
            </div>
            <div className="form-field">
              <label htmlFor="edit-note">{CHARGE_FIELD_LABELS.note}</label>
              <textarea
                id="edit-note"
                name="note"
                maxLength={NOTE_MAX_LENGTH}
                rows={2}
                defaultValue={modal.charge.note ?? ''}
                disabled={!canEdit(modal.charge, 'note')}
              />
              {modalErrors.note && <span className="field-error">{modalErrors.note}</span>}
            </div>
            <div className="form-field">
              <label htmlFor="edit-tags">{CHARGE_FIELD_LABELS.tags}</label>
              <input
                id="edit-tags"
                name="tags"
                maxLength={TAG_MAX_LENGTH * 10}
                defaultValue={modal.charge.tags.join(', ')}
                placeholder="obra, mensualidad"
                disabled={!canEdit(modal.charge, 'tags')}
              />
              {modalErrors.tags && <span className="field-error">{modalErrors.tags}</span>}
            </div>
            <div className="db-row-actions">
              <button type="submit" disabled={busy} className="db-btn-accent">
                {busy ? 'Guardando...' : 'Guardar cambios'}
              </button>
              <button type="button" className="db-btn-secondary" onClick={onClose}>
                Cerrar
              </button>
            </div>
          </form>
        )}
      </div>
    </div>
  );
}
