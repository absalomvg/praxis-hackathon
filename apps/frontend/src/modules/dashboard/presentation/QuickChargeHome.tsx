import { useEffect, useId, useRef, useState, type FormEvent } from 'react';
import type {
  CustomerRowDto,
  DashboardProfileDto,
} from '@platform/contracts';
import type { CreatedChargeResult, NewChargeInput } from '../application/dashboard-gateway';
import {
  CODI_RECOMMENDED_MAX_CENTS,
  CONCEPT_MAX_LENGTH,
  MX_PHONE_DIGITS,
  formatMxnCents,
  pesosToCents,
  todayInMexico,
  type CustomerProfileRecord,
  type NewCustomerInput,
} from '../domain/dashboard';
import { formatMxPhone, mxPhoneDigits } from '../../../shared/phone';
import {
  ArrowLeftIcon,
  CalendarClockIcon,
  PrinterIcon,
  QrCodeIcon,
  SmartphoneIcon,
  UsersIcon,
  XIcon,
} from './DashboardIcons';

interface QuickChargeHomeProps {
  readonly profile: DashboardProfileDto;
  readonly customers: readonly CustomerRowDto[];
  readonly customerDetails: Readonly<Record<string, CustomerProfileRecord>>;
  readonly selectedCustomerId: string;
  readonly clabeLabel: string;
  readonly initialStep?: 'home' | 'amount';
  readonly initialMethod?: 'CODI_QR' | 'CODI_PUSH';
  readonly onSelectCustomer: (customerId: string) => void;
  readonly onCreateCharge: (input: NewChargeInput) => Promise<CreatedChargeResult>;
  readonly onQuickCreateCustomer: (input: NewCustomerInput) => Promise<CustomerProfileRecord>;
  readonly onChargeCreated: (result: CreatedChargeResult) => void;
  readonly onOpenGroups: () => void;
  readonly onOpenScheduleNew: () => void;
  readonly onOpenPoster: () => void;
  readonly onOpenClients: () => void;
  readonly onOpenProfile: () => void;
}

function initialsFor(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return 'C';
  if (parts.length === 1) return parts[0]!.slice(0, 2).toUpperCase();
  return `${parts[0]![0] ?? ''}${parts[1]![0] ?? ''}`.toUpperCase();
}

export function QuickChargeHome({
  profile,
  customers,
  customerDetails,
  selectedCustomerId,
  clabeLabel,
  initialStep = 'home',
  initialMethod = 'CODI_QR',
  onSelectCustomer,
  onCreateCharge,
  onQuickCreateCustomer,
  onChargeCreated,
  onOpenGroups,
  onOpenScheduleNew,
  onOpenPoster,
  onOpenClients,
  onOpenProfile,
}: QuickChargeHomeProps) {
  const baseId = useId();
  const submittingRef = useRef(false);
  const amountInputRef = useRef<HTMLInputElement>(null);

  const [step, setStep] = useState<'home' | 'amount'>(initialStep);
  const [method, setMethod] = useState<'CODI_QR' | 'CODI_PUSH'>(initialMethod);
  const [amount, setAmount] = useState('');
  const [concept, setConcept] = useState('');
  const [walkInPhone, setWalkInPhone] = useState('');
  const [payerId, setPayerId] = useState<string>(initialStep === 'amount' ? selectedCustomerId : '');

  const [sheet, setSheet] = useState<'closed' | 'picker' | 'new-client'>('closed');
  const [newName, setNewName] = useState('');
  const [newPhone, setNewPhone] = useState('');
  const [newEmail, setNewEmail] = useState('');
  const [savingClient, setSavingClient] = useState(false);
  const [clientError, setClientError] = useState<string | null>(null);

  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (step === 'amount') {
      const timer = window.setTimeout(() => amountInputRef.current?.focus(), 120);
      return () => window.clearTimeout(timer);
    }
  }, [step]);

  useEffect(() => {
    if (sheet === 'closed') return;
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') setSheet('closed');
    }
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [sheet]);

  const selectedCustomer = payerId ? customers.find((c) => c.customerId === payerId) : undefined;
  const selectedDetail = selectedCustomer ? customerDetails[selectedCustomer.customerId] : undefined;
  const selectedPhone = selectedDetail?.phone ?? '';

  const amountCents = pesosToCents(amount);
  const exceedsCodiThreshold = amountCents !== null && amountCents > CODI_RECOMMENDED_MAX_CENTS;

  const needsInlinePhone = method === 'CODI_PUSH' && mxPhoneDigits(selectedPhone).length < MX_PHONE_DIGITS;
  const effectivePhone = mxPhoneDigits(selectedPhone).length === MX_PHONE_DIGITS
    ? mxPhoneDigits(selectedPhone)
    : mxPhoneDigits(walkInPhone);

  const canGenerate =
    amountCents !== null &&
    amountCents > 0 &&
    (!needsInlinePhone || effectivePhone.length === MX_PHONE_DIGITS);

  const bankStatus = profile.business.codiStatus;
  const bankNotice = !profile.business.bankReady
    ? bankStatus === 'ERROR'
      ? 'Banxico rechazó la validación de tu CLABE. Entra a tu Perfil para revisarla.'
      : bankStatus === 'not_registered'
        ? 'Falta activar tu CLABE para recibir cobros CoDi®. Toca aquí para activarla.'
        : 'Tu CLABE está en validación ante Banxico (hasta 5 días hábiles). Revisa el estado aquí.'
    : null;

  function openAmountFlow(nextMethod: 'CODI_QR' | 'CODI_PUSH', customerId = '') {
    setMethod(nextMethod);
    setPayerId(customerId);
    if (customerId) onSelectCustomer(customerId);
    setError(null);
    setStep('amount');
  }

  function handleAmountInput(raw: string) {
    let cleaned = raw.replace(/[^\d.]/g, '');
    const parts = cleaned.split('.');
    if (parts.length > 2) {
      cleaned = `${parts[0]}.${parts.slice(1).join('')}`;
    }
    if (parts[1] && parts[1].length > 2) {
      cleaned = `${parts[0]}.${parts[1].slice(0, 2)}`;
    }
    setAmount(cleaned);
    setError(null);
  }

  async function handleQuickSaveClient(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (savingClient) return;
    const trimmedName = newName.trim();
    const digits = mxPhoneDigits(newPhone);
    if (trimmedName.length < 2) {
      setClientError('Escribe el nombre del cliente.');
      return;
    }
    if (digits.length !== MX_PHONE_DIGITS) {
      setClientError(`Ingresa un celular de ${MX_PHONE_DIGITS} dígitos.`);
      return;
    }

    setSavingClient(true);
    setClientError(null);
    try {
      const created = await onQuickCreateCustomer({
        entityType: 'individual',
        name: trimmedName,
        phone: digits,
        email: newEmail.trim(),
      });
      setPayerId(created.customerId);
      onSelectCustomer(created.customerId);
      setNewName('');
      setNewPhone('');
      setNewEmail('');
      setSheet('closed');
      if (step === 'home') {
        setStep('amount');
      }
    } catch (err) {
      setClientError(err instanceof Error ? err.message : 'No fue posible guardar el cliente.');
    } finally {
      setSavingClient(false);
    }
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (submittingRef.current || busy) return;
    if (!profile.business.bankReady) {
      setError('Tu CLABE aún se está activando para recibir CoDi®. Revisa el estatus en tu Perfil.');
      return;
    }
    if (amountCents === null || amountCents < 1) {
      setError('Ingresa un monto mayor a $0.00 MXN.');
      return;
    }
    if (method === 'CODI_PUSH' && effectivePhone.length !== MX_PHONE_DIGITS) {
      setError('Para cobrar por Push al celular ingresa un número de 10 dígitos.');
      return;
    }

    submittingRef.current = true;
    setBusy(true);
    setError(null);
    try {
      const resolvedConcept =
        concept.trim().slice(0, CONCEPT_MAX_LENGTH) ||
        (method === 'CODI_QR' ? 'Cobro QR CoDi' : 'Cobro CoDi');
      const result = await onCreateCharge({
        customerId: selectedCustomer?.customerId ?? '',
        clientName: selectedDetail?.name ?? selectedCustomer?.name ?? 'Cliente general',
        clientPhone: effectivePhone || undefined,
        clientEmail: selectedDetail?.email || undefined,
        concept: resolvedConcept,
        amountCents,
        dueDate: todayInMexico(),
        method,
      });
      onChargeCreated(result);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'No fue posible generar el cobro.');
    } finally {
      submittingRef.current = false;
      setBusy(false);
    }
  }

  const repeatCustomers = customers.slice(0, 6);

  return (
    <div className="v3-home-wrap">
      {step === 'home' ? (
        <div className="v3-home-screen">
          {bankNotice && (
            <button type="button" className="v3-status-banner" onClick={onOpenProfile}>
              <div>
                <strong>Cuenta CLABE en validación</strong>
                <span>{bankNotice}</span>
              </div>
              <span className="v3-chev" aria-hidden="true">
                ›
              </span>
            </button>
          )}

          {/* Hero Quick Charge card with 2 direct CoDi options */}
          <section className="v3-hero-box" aria-label="Cobro rápido">
            <span className="v3-zero-badge">0% COMISIÓN · CODI®</span>
            <div className="v3-hero-copy">
              <h1>Cobro rápido</h1>
              <p>Elige la forma de cobro</p>
            </div>

            <div className="v3-hero-grid">
              <button
                type="button"
                className="v3-method-card is-qr"
                onClick={() => openAmountFlow('CODI_QR')}
              >
                <span className="v3-method-ico" aria-hidden="true">
                  <QrCodeIcon />
                </span>
                <div>
                  <strong>Generar QR</strong>
                  <span>Presencial · tu cliente escanea</span>
                </div>
              </button>

              <button
                type="button"
                className="v3-method-card is-push"
                onClick={() => openAmountFlow('CODI_PUSH')}
              >
                <span className="v3-method-ico" aria-hidden="true">
                  <SmartphoneIcon />
                </span>
                <div>
                  <strong>Push al celular</strong>
                  <span>Presencial o A Distancia</span>
                </div>
              </button>
            </div>
          </section>

          {/* Repeat clients strip (PayPal "Send again" pattern) */}
          {repeatCustomers.length > 0 && (
            <section className="v3-section" aria-label="Cobrar de nuevo">
              <div className="v3-section-head">
                <h2>Cobrar de nuevo</h2>
                <button type="button" className="v3-text-link" onClick={onOpenClients}>
                  Ver todos ›
                </button>
              </div>
              <div className="v3-avatar-strip">
                {repeatCustomers.map((customer) => (
                  <button
                    key={customer.customerId}
                    type="button"
                    className="v3-avatar-action"
                    onClick={() => openAmountFlow('CODI_PUSH', customer.customerId)}
                  >
                    <span className="v3-avatar-dot" aria-hidden="true">
                      {initialsFor(customer.name)}
                    </span>
                    <span>{customer.name.split(/\s+/)[0]}</span>
                  </button>
                ))}
                <button
                  type="button"
                  className="v3-avatar-action"
                  onClick={() => {
                    setClientError(null);
                    setSheet('new-client');
                  }}
                >
                  <span className="v3-avatar-dot is-dark" aria-hidden="true">
                    +
                  </span>
                  <span>Nuevo</span>
                </button>
              </div>
            </section>
          )}

          {/* Compact secondary shortcuts */}
          <section className="v3-section" aria-label="Más formas de cobrar">
            <div className="v3-section-head">
              <h2>Más formas de cobrar</h2>
            </div>
            <div className="v3-shortcut-grid">
              <button type="button" className="v3-shortcut-tile" onClick={onOpenGroups}>
                <span className="v3-shortcut-ico" aria-hidden="true">
                  <UsersIcon />
                </span>
                <span>Grupos</span>
              </button>
              <button type="button" className="v3-shortcut-tile" onClick={onOpenScheduleNew}>
                <span className="v3-shortcut-ico" aria-hidden="true">
                  <CalendarClockIcon />
                </span>
                <span>Programados</span>
              </button>
              <button type="button" className="v3-shortcut-tile" onClick={onOpenPoster}>
                <span className="v3-shortcut-ico" aria-hidden="true">
                  <PrinterIcon />
                </span>
                <span>Cartel QR</span>
              </button>
            </div>
          </section>
        </div>
      ) : (
        /* STEP 2: GIANT AMOUNT CAPTURE (NO preset chips, NO redundant receive box) */
        <form className="v3-amount-screen" onSubmit={handleSubmit} noValidate>
          <div className="v3-sub-topbar">
            <button
              type="button"
              className="v3-icon-btn"
              aria-label="Volver al inicio"
              disabled={busy}
              onClick={() => setStep('home')}
            >
              <ArrowLeftIcon />
            </button>

            <div className="v3-method-switch" role="group" aria-label="Método CoDi">
              <button
                type="button"
                className={method === 'CODI_QR' ? 'is-active' : ''}
                disabled={busy}
                onClick={() => {
                  setMethod('CODI_QR');
                  setError(null);
                }}
              >
                QR CoDi®
              </button>
              <button
                type="button"
                className={method === 'CODI_PUSH' ? 'is-active' : ''}
                disabled={busy}
                onClick={() => {
                  setMethod('CODI_PUSH');
                  setError(null);
                }}
              >
                Push celular
              </button>
            </div>

            <button
              type="button"
              className="v3-icon-btn"
              aria-label="Cancelar cobro"
              disabled={busy}
              onClick={() => setStep('home')}
            >
              <XIcon />
            </button>
          </div>

          <div className="v3-amount-body">
            {method === 'CODI_PUSH' && (
              <div className="v3-push-info" role="note" aria-label="Cómo funciona el cobro Push CoDi">
                <span className="v3-push-info-ico" aria-hidden="true">
                  <SmartphoneIcon />
                </span>
                <div className="v3-push-info-copy">
                  <strong>Cobro directo a la app de su banco</strong>
                  <p>
                    Al tocar <b>Enviar Push CoDi®</b>, tu cliente recibe una notificación en su app bancaria para
                    revisar y autorizar el pago (su celular debe estar vinculado a CoDi®). <b>Espera la confirmación
                    aquí</b> antes de dar el pago por recibido.
                  </p>
                </div>
              </div>
            )}

            {/* Payer header + Save/Select client trigger */}
            <div>
              <div className="v3-payer-head">
                <span className="v3-payer-label">
                  {selectedCustomer ? selectedCustomer.name : 'Cliente general'}
                </span>
                {selectedCustomer && (
                  <button
                    type="button"
                    className="v3-text-link"
                    disabled={busy}
                    onClick={() => setPayerId('')}
                  >
                    Quitar
                  </button>
                )}
              </div>

              <button
                type="button"
                className="v3-payer-strip"
                disabled={busy}
                onClick={() => {
                  setClientError(null);
                  setSheet('picker');
                }}
              >
                <span className="v3-payer-left">
                  <span className="v3-payer-av" aria-hidden="true">
                    {selectedCustomer ? initialsFor(selectedCustomer.name) : '+'}
                  </span>
                  <span className="v3-payer-meta">
                    <strong>
                      {selectedCustomer ? selectedCustomer.name : 'Guardar cliente (opcional)'}
                    </strong>
                    <span>
                      {selectedCustomer
                        ? selectedPhone
                          ? `+52 ${formatMxPhone(mxPhoneDigits(selectedPhone))} · Toca para cambiar`
                          : 'Toca para cambiar de cliente'
                        : 'Toca para elegir uno guardado o registrar nuevo'}
                    </span>
                  </span>
                </span>
                <span className="v3-chev" aria-hidden="true">
                  ›
                </span>
              </button>
            </div>

            {needsInlinePhone && (
              <div className="v3-field">
                <label htmlFor={`${baseId}-push-phone`}>Celular del cliente (10 dígitos)</label>
                <div className="v3-input-box">
                  <span className="v3-prefix" aria-hidden="true">
                    +52
                  </span>
                  <input
                    id={`${baseId}-push-phone`}
                    type="tel"
                    inputMode="numeric"
                    maxLength={12}
                    placeholder="55 1234 5678"
                    value={formatMxPhone(mxPhoneDigits(walkInPhone))}
                    disabled={busy}
                    onChange={(event) => {
                      setWalkInPhone(mxPhoneDigits(event.target.value));
                      setError(null);
                    }}
                  />
                </div>
              </div>
            )}

            {/* Giant clean numeric amount (NO preset chips) */}
            <div className="v3-amount-block">
              <label htmlFor={`${baseId}-amount`} className="v3-amount-eyebrow">
                Monto a cobrar
              </label>
              <div className="v3-amount-row">
                <div className="v3-amount-left">
                  <span className="v3-amount-dollar" aria-hidden="true">
                    $
                  </span>
                  <input
                    ref={amountInputRef}
                    id={`${baseId}-amount`}
                    className="v3-amount-giant"
                    type="text"
                    inputMode="decimal"
                    placeholder="0.00"
                    value={amount}
                    disabled={busy}
                    onChange={(event) => handleAmountInput(event.target.value)}
                  />
                </div>
                <span className="v3-currency-pill">MXN</span>
              </div>
              <span className="v3-amount-footnote">
                0% comisión con CoDi® · directo a tu {clabeLabel}
              </span>
            </div>

            {exceedsCodiThreshold && (
              <p role="note" className="v2-threshold-notice">
                En montos mayores a $8,000 MXN, el banco de tu cliente puede aplicar su límite de transferencia
                (MTU).
              </p>
            )}

            <div className="v3-field">
              <label htmlFor={`${baseId}-concept`}>Concepto (opcional)</label>
              <div className="v3-input-box">
                <input
                  id={`${baseId}-concept`}
                  type="text"
                  maxLength={CONCEPT_MAX_LENGTH}
                  placeholder="Ej. Revisión eléctrica"
                  value={concept}
                  disabled={busy}
                  onChange={(event) => setConcept(event.target.value)}
                />
              </div>
            </div>

            {error && (
              <p role="alert" className="db-error-banner">
                {error}
              </p>
            )}
          </div>

          <div className="v3-amount-footer">
            <button
              type="submit"
              className="v3-cta-primary"
              disabled={!canGenerate || busy}
              aria-busy={busy}
            >
              {busy
                ? 'Generando cobro…'
                : method === 'CODI_QR'
                  ? amountCents
                    ? `Generar QR CoDi® · ${formatMxnCents(amountCents)}`
                    : 'Generar QR CoDi®'
                  : amountCents
                    ? `Enviar Push CoDi® · ${formatMxnCents(amountCents)}`
                    : 'Enviar Push CoDi®'}
            </button>
          </div>
        </form>
      )}

      {/* Client Picker & Quick New Client Bottom Sheet */}
      {sheet !== 'closed' && (
        <div
          className="v3-sheet-backdrop"
          role="dialog"
          aria-modal="true"
          aria-label={sheet === 'picker' ? 'Seleccionar cliente' : 'Nuevo cliente'}
          onClick={(event) => {
            if (event.target === event.currentTarget) setSheet('closed');
          }}
        >
          <div className="v3-sheet">
            {sheet === 'picker' ? (
              <>
                <div className="v3-sheet-head">
                  <strong>Clientes</strong>
                  <button
                    type="button"
                    className="v3-close-ico"
                    aria-label="Cerrar clientes"
                    onClick={() => setSheet('closed')}
                  >
                    <XIcon />
                  </button>
                </div>

                <button
                  type="button"
                  className="v3-new-client-row"
                  onClick={() => {
                    setClientError(null);
                    setSheet('new-client');
                  }}
                >
                  <span>+ Nuevo cliente</span>
                  <span className="v3-chev" aria-hidden="true">
                    ›
                  </span>
                </button>

                <button
                  type="button"
                  className={`v3-picker-row${payerId === '' ? ' is-selected' : ''}`}
                  onClick={() => {
                    setPayerId('');
                    setSheet('closed');
                  }}
                >
                  <span>Cliente general (sin registrar)</span>
                  <small>QR o teléfono</small>
                </button>

                {customers.map((customer) => {
                  const detail = customerDetails[customer.customerId];
                  return (
                    <button
                      key={customer.customerId}
                      type="button"
                      className={`v3-picker-row${payerId === customer.customerId ? ' is-selected' : ''}`}
                      onClick={() => {
                        setPayerId(customer.customerId);
                        onSelectCustomer(customer.customerId);
                        setSheet('closed');
                      }}
                    >
                      <span>{customer.name}</span>
                      <small>
                        {detail?.phone ? `+52 ${formatMxPhone(mxPhoneDigits(detail.phone))}` : 'Sin teléfono'}
                      </small>
                    </button>
                  );
                })}
              </>
            ) : (
              <form className="db-stack" onSubmit={handleQuickSaveClient} noValidate>
                <div className="v3-sheet-head">
                  <strong>Nuevo cliente</strong>
                  <button
                    type="button"
                    className="v3-close-ico"
                    aria-label="Cerrar"
                    disabled={savingClient}
                    onClick={() => setSheet('closed')}
                  >
                    <XIcon />
                  </button>
                </div>

                <div className="v3-field">
                  <label htmlFor={`${baseId}-nc-name`}>Nombre completo</label>
                  <div className="v3-input-box">
                    <input
                      id={`${baseId}-nc-name`}
                      type="text"
                      autoFocus
                      placeholder="Ej. Sofía Ramírez"
                      value={newName}
                      disabled={savingClient}
                      onChange={(event) => {
                        setNewName(event.target.value);
                        setClientError(null);
                      }}
                    />
                  </div>
                </div>

                <div className="v3-field">
                  <label htmlFor={`${baseId}-nc-phone`}>Celular (10 dígitos)</label>
                  <div className="v3-input-box">
                    <span className="v3-prefix" aria-hidden="true">
                      +52
                    </span>
                    <input
                      id={`${baseId}-nc-phone`}
                      type="tel"
                      inputMode="numeric"
                      maxLength={12}
                      placeholder="55 1122 3344"
                      value={formatMxPhone(mxPhoneDigits(newPhone))}
                      disabled={savingClient}
                      onChange={(event) => {
                        setNewPhone(mxPhoneDigits(event.target.value));
                        setClientError(null);
                      }}
                    />
                  </div>
                </div>

                <div className="v3-field">
                  <label htmlFor={`${baseId}-nc-email`}>Correo electrónico (opcional)</label>
                  <div className="v3-input-box">
                    <input
                      id={`${baseId}-nc-email`}
                      type="email"
                      inputMode="email"
                      placeholder="sofia@ejemplo.mx"
                      value={newEmail}
                      disabled={savingClient}
                      onChange={(event) => setNewEmail(event.target.value)}
                    />
                  </div>
                </div>

                {clientError && (
                  <p role="alert" className="db-error-banner">
                    {clientError}
                  </p>
                )}

                <button type="submit" className="v3-cta-primary" disabled={savingClient}>
                  {savingClient ? 'Guardando…' : 'Guardar y usar'}
                </button>
              </form>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
