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
import { codiStatusCopy } from '../../../shared/codi-status';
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

type ChargeMethod = 'CODI_QR' | 'CODI_PUSH' | 'PAYMENT_LINK';
type FlowStep = 'amount' | 'concept' | 'client' | 'summary';

interface ChargeFlowState {
  readonly step: FlowStep;
  readonly amount: string;
  readonly concept: string;
  readonly payerId: string;
  readonly walkInPhone: string;
}

const FLOW_STEPS: readonly FlowStep[] = ['amount', 'concept', 'client', 'summary'];

function emptyFlow(payerId = ''): ChargeFlowState {
  return {
    step: 'amount',
    amount: '',
    concept: '',
    payerId,
    walkInPhone: '',
  };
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
  const conceptInputRef = useRef<HTMLInputElement>(null);
  const phoneInputRef = useRef<HTMLInputElement>(null);

  const [inFlow, setInFlow] = useState<boolean>(initialStep === 'amount');
  const [method, setMethod] = useState<ChargeMethod>(initialMethod);
  const paymentLinks = profile.business.paymentLinks === true;
  const [flow, setFlow] = useState<ChargeFlowState>(() =>
    emptyFlow(initialStep === 'amount' ? selectedCustomerId : ''),
  );

  const [sheet, setSheet] = useState<'closed' | 'picker' | 'new-client'>('closed');
  const [newName, setNewName] = useState('');
  const [newPhone, setNewPhone] = useState('');
  const [newEmail, setNewEmail] = useState('');
  const [savingClient, setSavingClient] = useState(false);
  const [clientError, setClientError] = useState<string | null>(null);

  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [phoneErrorVisible, setPhoneErrorVisible] = useState(false);

  const { step: flowStep, amount, concept, payerId, walkInPhone } = flow;

  const PHONE_REQUIRED_MESSAGE =
    'Ingresa el celular de 10 dígitos de tu cliente para enviar el Push CoDi®.';

  function patchFlow(patch: Partial<ChargeFlowState>) {
    setFlow((prev) => ({ ...prev, ...patch }));
  }

  const selectedCustomer = payerId ? customers.find((c) => c.customerId === payerId) : undefined;
  const selectedDetail = selectedCustomer ? customerDetails[selectedCustomer.customerId] : undefined;
  const selectedPhone = selectedDetail?.phone ?? '';

  const amountCents = pesosToCents(amount);
  const hasValidAmount = amountCents !== null && amountCents > 0;
  const exceedsCodiThreshold = amountCents !== null && amountCents > CODI_RECOMMENDED_MAX_CENTS;

  const needsInlinePhone = method === 'CODI_PUSH' && mxPhoneDigits(selectedPhone).length < MX_PHONE_DIGITS;
  const effectivePhone =
    mxPhoneDigits(selectedPhone).length === MX_PHONE_DIGITS
      ? mxPhoneDigits(selectedPhone)
      : mxPhoneDigits(walkInPhone);

  const trimmedConcept = concept.trim();
  const phoneOptional = method === 'CODI_QR' || method === 'PAYMENT_LINK';
  const canContinueClient = phoneOptional || effectivePhone.length === MX_PHONE_DIGITS;
  const canSubmitSummary = hasValidAmount && (phoneOptional || effectivePhone.length === MX_PHONE_DIGITS);
  const showInlinePhoneError =
    needsInlinePhone && phoneErrorVisible && effectivePhone.length < MX_PHONE_DIGITS;

  useEffect(() => {
    if (!inFlow) return;
    if (flowStep === 'amount') {
      const timer = window.setTimeout(() => amountInputRef.current?.focus(), 110);
      return () => window.clearTimeout(timer);
    }
    if (flowStep === 'concept') {
      const timer = window.setTimeout(() => conceptInputRef.current?.focus(), 110);
      return () => window.clearTimeout(timer);
    }
    if (flowStep === 'client' && needsInlinePhone) {
      const timer = window.setTimeout(() => phoneInputRef.current?.focus(), 110);
      return () => window.clearTimeout(timer);
    }
    if (flowStep === 'summary' && method === 'CODI_PUSH' && effectivePhone.length < MX_PHONE_DIGITS) {
      const timer = window.setTimeout(() => phoneInputRef.current?.focus(), 110);
      return () => window.clearTimeout(timer);
    }
  }, [inFlow, flowStep, method, needsInlinePhone, effectivePhone.length]);

  useEffect(() => {
    if (sheet === 'closed') return;
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') setSheet('closed');
    }
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [sheet]);

  const bankNotice = !profile.business.bankReady ? codiStatusCopy(profile.business.codiStatus).detail : null;

  useEffect(() => {
    if (!paymentLinks && method === 'PAYMENT_LINK') setMethod('CODI_QR');
  }, [paymentLinks, method]);

  function openFlow(nextMethod: ChargeMethod, customerId?: string) {
    setMethod(nextMethod);
    if (customerId !== undefined) {
      patchFlow({ payerId: customerId, step: 'amount' });
      if (customerId) onSelectCustomer(customerId);
    }
    setError(null);
    setPhoneErrorVisible(false);
    setInFlow(true);
  }

  function handleSwitchMethod(nextMethod: ChargeMethod) {
    if (busy || nextMethod === method) return;
    setMethod(nextMethod);
    setError(null);
    setPhoneErrorVisible(false);
  }

  function handleBackStep() {
    if (busy) return;
    setError(null);
    setPhoneErrorVisible(false);
    if (flowStep === 'amount') {
      setInFlow(false);
      return;
    }
    const idx = FLOW_STEPS.indexOf(flowStep);
    const prevStep = FLOW_STEPS[Math.max(idx - 1, 0)] ?? 'amount';
    patchFlow({ step: prevStep });
  }

  function handleCancelFlow() {
    if (busy) return;
    setError(null);
    setPhoneErrorVisible(false);
    patchFlow(emptyFlow());
    setInFlow(false);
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
    patchFlow({ amount: cleaned });
    setError(null);
  }

  function handleAdvanceFromAmount() {
    if (!hasValidAmount) return;
    setError(null);
    patchFlow({ step: 'concept' });
  }

  function handleAdvanceFromConcept() {
    setError(null);
    patchFlow({ step: 'client' });
  }

  function triggerPhoneRequiredFeedback() {
    setPhoneErrorVisible(true);
    setError(PHONE_REQUIRED_MESSAGE);
  }

  function handleAdvanceFromClient() {
    if (!canContinueClient) {
      triggerPhoneRequiredFeedback();
      phoneInputRef.current?.focus();
      return;
    }
    setError(null);
    setPhoneErrorVisible(false);
    patchFlow({ step: 'summary' });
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
      patchFlow({ payerId: created.customerId });
      onSelectCustomer(created.customerId);
      setNewName('');
      setNewPhone('');
      setNewEmail('');
      setSheet('closed');
      setPhoneErrorVisible(false);
      setError(null);
      if (!inFlow) {
        patchFlow({ payerId: created.customerId, step: 'amount' });
        setInFlow(true);
      }
    } catch (err) {
      setClientError(err instanceof Error ? err.message : 'No fue posible guardar el cliente.');
    } finally {
      setSavingClient(false);
    }
  }

  async function handleGenerateCharge() {
    if (submittingRef.current || busy) return;
    if (!profile.business.bankReady) {
      setError('Tu CLABE aún se está activando para recibir CoDi®. Revisa el estatus en tu Perfil.');
      return;
    }
    if (amountCents === null || amountCents < 1) {
      setError('Ingresa un monto mayor a $0.00 MXN.');
      patchFlow({ step: 'amount' });
      return;
    }
    if (method === 'CODI_PUSH' && effectivePhone.length !== MX_PHONE_DIGITS) {
      triggerPhoneRequiredFeedback();
      phoneInputRef.current?.focus();
      return;
    }

    submittingRef.current = true;
    setBusy(true);
    setError(null);
    try {
      const resolvedConcept =
        trimmedConcept.slice(0, CONCEPT_MAX_LENGTH) ||
        (method === 'PAYMENT_LINK' ? 'Cobro con enlace' : method === 'CODI_QR' ? 'Cobro QR CoDi' : 'Cobro CoDi');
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
      patchFlow(emptyFlow());
      setInFlow(false);
      onChargeCreated(result);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'No fue posible generar el cobro.');
    } finally {
      submittingRef.current = false;
      setBusy(false);
    }
  }

  function handleFormSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (flowStep === 'amount') {
      handleAdvanceFromAmount();
      return;
    }
    if (flowStep === 'concept') {
      handleAdvanceFromConcept();
      return;
    }
    if (flowStep === 'client') {
      handleAdvanceFromClient();
      return;
    }
    void handleGenerateCharge();
  }

  const repeatCustomers = customers.slice(0, 6);
  const stepIndex = FLOW_STEPS.indexOf(flowStep);

  return (
    <div className="v3-home-wrap">
      {!inFlow ? (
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
                onClick={() => openFlow('CODI_QR')}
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
                onClick={() => openFlow('CODI_PUSH')}
              >
                <span className="v3-method-ico" aria-hidden="true">
                  <SmartphoneIcon />
                </span>
                <div>
                  <strong>Push al celular</strong>
                  <span>Presencial o A Distancia</span>
                </div>
              </button>

              {paymentLinks && (
                <button type="button" className="v3-method-card" onClick={() => openFlow('PAYMENT_LINK')}>
                  <span className="v3-method-ico" aria-hidden="true">
                    <QrCodeIcon />
                  </span>
                  <div>
                    <strong>Enlace de tarjeta</strong>
                    <span>Pey cobra este pago. No llega a tu CLABE.</span>
                  </div>
                </button>
              )}
            </div>
          </section>

          {/* Repeat clients strip */}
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
                    onClick={() => openFlow('CODI_PUSH', customer.customerId)}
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
        /* PROGRESSIVE 4-STEP CHARGE FLOW (AMOUNT → CONCEPT → CLIENT → SUMMARY) */
        <form className="v3-amount-screen" onSubmit={handleFormSubmit} noValidate>
          <div className="v3-flow-header">
            <div className="v3-sub-topbar">
              <button
                type="button"
                className="v3-icon-btn"
                aria-label={flowStep === 'amount' ? 'Volver al inicio' : 'Paso anterior'}
                disabled={busy}
                onClick={handleBackStep}
              >
                <ArrowLeftIcon />
              </button>

              <div className="v3-method-switch" role="group" aria-label="Método de cobro">
                <button
                  type="button"
                  className={method === 'CODI_QR' ? 'is-active' : ''}
                  disabled={busy}
                  onClick={() => handleSwitchMethod('CODI_QR')}
                >
                  QR CoDi®
                </button>
                <button
                  type="button"
                  className={method === 'CODI_PUSH' ? 'is-active' : ''}
                  disabled={busy}
                  onClick={() => handleSwitchMethod('CODI_PUSH')}
                >
                  Push celular
                </button>
                {paymentLinks && (
                  <button
                    type="button"
                    className={method === 'PAYMENT_LINK' ? 'is-active' : ''}
                    disabled={busy}
                    onClick={() => handleSwitchMethod('PAYMENT_LINK')}
                  >
                    Enlace
                  </button>
                )}
              </div>

              <button
                type="button"
                className="v3-icon-btn"
                aria-label="Cancelar cobro"
                disabled={busy}
                onClick={handleCancelFlow}
              >
                <XIcon />
              </button>
            </div>

            <div className="v3-step-track" aria-hidden="true">
              {FLOW_STEPS.map((id, idx) => (
                <span
                  key={id}
                  className={`v3-step-seg${idx <= stepIndex ? ' is-filled' : ''}`}
                />
              ))}
            </div>
          </div>

          <div
            key={flowStep}
            className="v3-amount-body v3-step-panel"
            onClick={(event) => {
              if (
                flowStep === 'client' &&
                needsInlinePhone &&
                effectivePhone.length < MX_PHONE_DIGITS &&
                !(event.target instanceof HTMLElement && event.target.closest('button, input, label, a'))
              ) {
                triggerPhoneRequiredFeedback();
              }
            }}
          >
            {/* STEP 1: SOLO MONTO EN LETRAS GRANDES */}
            {flowStep === 'amount' && (
              <div className="v3-step-centered">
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
              </div>
            )}

            {/* STEP 2: MONTO PEQUEÑO ARRIBA + CONCEPTO (OPCIONAL) */}
            {flowStep === 'concept' && (
              <>
                <div className="v3-flow-recap">
                  <button
                    type="button"
                    className="v3-recap-line"
                    onClick={() => patchFlow({ step: 'amount' })}
                    title="Editar monto"
                  >
                    {amountCents !== null ? `${formatMxnCents(amountCents)} MXN` : '$0.00 MXN'}
                  </button>
                </div>

                <div className="v3-step-centered">
                  <div className="v3-field">
                    <label htmlFor={`${baseId}-concept`}>Concepto (opcional)</label>
                    <div className="v3-input-box">
                      <input
                        ref={conceptInputRef}
                        id={`${baseId}-concept`}
                        type="text"
                        maxLength={CONCEPT_MAX_LENGTH}
                        placeholder="Ej. Revisión eléctrica"
                        value={concept}
                        disabled={busy}
                        onChange={(event) => patchFlow({ concept: event.target.value })}
                      />
                    </div>
                    <span className="v3-field-hint">
                      {trimmedConcept.length}/{CONCEPT_MAX_LENGTH} caracteres · Si lo prefieres, puedes dejarlo vacío.
                    </span>
                  </div>
                </div>
              </>
            )}

            {/* STEP 3: MONTO + CONCEPTO ARRIBA + GUARDAR CLIENTE (OPCIONAL) [+ CELULAR SI PUSH] */}
            {flowStep === 'client' && (
              <>
                <div className="v3-flow-recap">
                  <button
                    type="button"
                    className="v3-recap-line"
                    onClick={() => patchFlow({ step: 'amount' })}
                    title="Editar monto"
                  >
                    {amountCents !== null ? `${formatMxnCents(amountCents)} MXN` : '$0.00 MXN'}
                  </button>
                  {trimmedConcept && (
                    <button
                      type="button"
                      className="v3-recap-line"
                      onClick={() => patchFlow({ step: 'concept' })}
                      title="Editar concepto"
                    >
                      {trimmedConcept}
                    </button>
                  )}
                </div>

                <div className="v3-step-centered">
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
                          onClick={() => patchFlow({ payerId: '' })}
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
                      <div className={`v3-input-box${showInlinePhoneError ? ' is-error' : ''}`}>
                        <span className="v3-prefix" aria-hidden="true">
                          +52
                        </span>
                        <input
                          ref={phoneInputRef}
                          id={`${baseId}-push-phone`}
                          type="tel"
                          inputMode="numeric"
                          maxLength={12}
                          placeholder="55 1234 5678"
                          aria-invalid={showInlinePhoneError}
                          value={formatMxPhone(mxPhoneDigits(walkInPhone))}
                          disabled={busy}
                          onBlur={(event) => {
                            const nextTarget = event.relatedTarget;
                            const staysInsideSafeAction =
                              nextTarget instanceof HTMLElement &&
                              Boolean(nextTarget.closest('.v3-payer-strip, .v3-flow-header, .v3-flow-recap'));
                            if (!staysInsideSafeAction && effectivePhone.length < MX_PHONE_DIGITS) {
                              triggerPhoneRequiredFeedback();
                            }
                          }}
                          onChange={(event) => {
                            const digits = mxPhoneDigits(event.target.value);
                            patchFlow({ walkInPhone: digits });
                            if (digits.length === MX_PHONE_DIGITS) {
                              setPhoneErrorVisible(false);
                              setError(null);
                            } else if (error) {
                              setError(null);
                            }
                          }}
                        />
                      </div>
                      <span className="v3-field-hint">
                        Necesario para enviar la notificación Push CoDi® directo a la app de su banco.
                      </span>
                    </div>
                  )}
                </div>
              </>
            )}

            {/* STEP 4: RESUMEN DEL COBRO + GENERAR QR / ENVIAR PUSH CODI® */}
            {flowStep === 'summary' && (
              <div className="v3-step-centered">
                <section className="v3-summary-card" aria-label="Resumen del cobro">
                  <div className="v3-summary-hero">
                    <span className="v3-summary-eyebrow">Resumen del cobro</span>
                    <strong className="v3-summary-amount">
                      {amountCents !== null ? formatMxnCents(amountCents) : '$0.00'} <span>MXN</span>
                    </strong>
                    <small>
                      {method === 'PAYMENT_LINK'
                        ? 'Enlace de tarjeta. Pey cobra este pago; no llega a tu CLABE.'
                        : `0% comisión con CoDi® · directo a tu ${clabeLabel}`}
                    </small>
                  </div>

                  <dl className="v3-summary-list">
                    <div className="v3-summary-row">
                      <dt>Método</dt>
                      <dd>
                        {method === 'PAYMENT_LINK'
                          ? 'Enlace de tarjeta'
                          : method === 'CODI_QR'
                            ? 'QR CoDi® presencial'
                            : 'Push CoDi® al celular'}
                      </dd>
                    </div>

                    {trimmedConcept && (
                      <div className="v3-summary-row">
                        <dt>Concepto</dt>
                        <dd>{trimmedConcept}</dd>
                      </div>
                    )}

                    <div className="v3-summary-row">
                      <dt>Cliente</dt>
                      <dd>{selectedCustomer ? selectedCustomer.name : 'Cliente general'}</dd>
                    </div>

                    {method === 'CODI_PUSH' && effectivePhone.length === MX_PHONE_DIGITS && (
                      <div className="v3-summary-row">
                        <dt>Celular destino</dt>
                        <dd className="tabular">+52 {formatMxPhone(effectivePhone)}</dd>
                      </div>
                    )}
                  </dl>
                </section>

                {needsInlinePhone && (
                  <div className="v3-field">
                    <label htmlFor={`${baseId}-summary-push-phone`}>Celular del cliente (10 dígitos)</label>
                    <div className={`v3-input-box${showInlinePhoneError ? ' is-error' : ''}`}>
                      <span className="v3-prefix" aria-hidden="true">
                        +52
                      </span>
                      <input
                        ref={phoneInputRef}
                        id={`${baseId}-summary-push-phone`}
                        type="tel"
                        inputMode="numeric"
                        maxLength={12}
                        placeholder="55 1234 5678"
                        aria-invalid={showInlinePhoneError}
                        value={formatMxPhone(mxPhoneDigits(walkInPhone))}
                        disabled={busy}
                        onBlur={(event) => {
                          const nextTarget = event.relatedTarget;
                          const staysInsideSafeAction =
                            nextTarget instanceof HTMLElement &&
                            Boolean(nextTarget.closest('.v3-flow-header'));
                          if (!staysInsideSafeAction && effectivePhone.length < MX_PHONE_DIGITS) {
                            triggerPhoneRequiredFeedback();
                          }
                        }}
                        onChange={(event) => {
                          const digits = mxPhoneDigits(event.target.value);
                          patchFlow({ walkInPhone: digits });
                          if (digits.length === MX_PHONE_DIGITS) {
                            setPhoneErrorVisible(false);
                            setError(null);
                          } else if (error) {
                            setError(null);
                          }
                        }}
                      />
                    </div>
                    <span className="v3-field-hint">
                      Agrega el celular vinculado a CoDi® para enviar el Push directo a la app de su banco.
                    </span>
                  </div>
                )}

                {method === 'CODI_PUSH' && (
                  <div className="v3-push-info" role="note" aria-label="Cómo funciona el cobro Push CoDi">
                    <span className="v3-push-info-ico" aria-hidden="true">
                      <SmartphoneIcon />
                    </span>
                    <div className="v3-push-info-copy">
                      <strong>Cobro directo a la app de su banco</strong>
                      <p>
                        Al tocar <b>Enviar Push CoDi®</b>, tu cliente recibe una notificación en su app bancaria para
                        revisar y autorizar el pago (su celular debe estar vinculado a CoDi®).{' '}
                        <b>Espera la confirmación aquí</b> antes de dar el pago por recibido.
                      </p>
                    </div>
                  </div>
                )}
              </div>
            )}

            {error && (
              <p role="alert" className="db-error-banner">
                {error}
              </p>
            )}
          </div>

          <div className="v3-amount-footer">
            {flowStep === 'amount' && (
              <button
                type="submit"
                className="v3-cta-primary"
                disabled={!hasValidAmount || busy}
              >
                Siguiente
              </button>
            )}

            {flowStep === 'concept' && (
              <button
                type="submit"
                className="v3-cta-primary"
                disabled={busy}
              >
                Siguiente
              </button>
            )}

            {flowStep === 'client' && (
              <button
                type="submit"
                className={`v3-cta-primary${!canContinueClient ? ' is-disabled' : ''}`}
                disabled={busy}
                aria-disabled={!canContinueClient || busy}
              >
                Continuar
              </button>
            )}

            {flowStep === 'summary' && (
              <button
                type="submit"
                className={`v3-cta-primary${!canSubmitSummary ? ' is-disabled' : ''}`}
                disabled={busy}
                aria-disabled={!canSubmitSummary || busy}
                aria-busy={busy}
              >
                {busy
                  ? 'Generando cobro…'
                  : method === 'PAYMENT_LINK'
                    ? 'Crear enlace de pago'
                    : method === 'CODI_QR'
                      ? 'Generar QR'
                      : 'Enviar Push CoDi®'}
              </button>
            )}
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
                    patchFlow({ payerId: '' });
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
                        patchFlow({ payerId: customer.customerId });
                        onSelectCustomer(customer.customerId);
                        setPhoneErrorVisible(false);
                        setError(null);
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
