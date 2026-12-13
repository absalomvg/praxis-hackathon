import { useEffect, useId, useRef, useState, type FormEvent } from 'react';
import { OnboardingError, type OnboardingGateway } from '../application/onboarding-gateway';
import {
  BUSINESS_ACTIVITIES,
  MX_PHONE_DIGITS,
  OTHER_BUSINESS_ACTIVITY,
  detectMxBank,
  findFirstErrorStep,
  formatMxPhone,
  isValidClabe,
  mxPhoneDigits,
  normalizeClabe,
  validateOnboarding,
  type FieldErrors,
  type Onboarding,
  type OnboardingInput,
  type OnboardingStepNumber,
} from '../domain/onboarding';
import './onboarding.css';

interface OnboardingFormProps {
  readonly gateway: OnboardingGateway;
  readonly accountEmail?: string;
  readonly emailVerified?: boolean;
  readonly onVerifyEmail?: () => void;
  readonly onSignOut?: () => void;
  readonly onCreated?: (id: string) => void;
  readonly onAlreadyOnboarded?: () => void;
  readonly onAuthInvalid?: () => void;
}

type Phase = 'edu' | OnboardingStepNumber | 'creating' | 'ready';

const PROFESSION_CHIPS = [
  'Electricista',
  'Plomero',
  'Carpintero',
  'Clases particulares',
  'Consultoría',
  'Técnico A/C',
] as const;

export function OnboardingForm({
  gateway,
  accountEmail,
  emailVerified = true,
  onVerifyEmail,
  onSignOut,
  onCreated,
  onAlreadyOnboarded,
  onAuthInvalid,
}: OnboardingFormProps) {
  const [phase, setPhase] = useState<Phase>('edu');
  const [name, setName] = useState('');
  const [profession, setProfession] = useState('');
  const [clabe, setClabe] = useState('');
  const [showClabeHelp, setShowClabeHelp] = useState(false);
  const [clabeSavedMorph, setClabeSavedMorph] = useState(false);

  const [businessName, setBusinessName] = useState('');
  const [businessActivity, setBusinessActivity] = useState('');
  const [businessActivityOther, setBusinessActivityOther] = useState('');
  const [rfc, setRfc] = useState('');
  const [taxRegime, setTaxRegime] = useState('');
  const [showBizMore, setShowBizMore] = useState(false);

  const [clientName, setClientName] = useState('');
  const [clientPhone, setClientPhone] = useState('');
  const [clientEmail, setClientEmail] = useState('');

  const [errors, setErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState<string | null>(null);
  const [creatingStage, setCreatingStage] = useState<0 | 1 | 2 | 3>(0);
  const [createdRecord, setCreatedRecord] = useState<Onboarding | null>(null);
  const [skippedClientOnSubmit, setSkippedClientOnSubmit] = useState(false);

  const clabeTimerRef = useRef<number | null>(null);
  const baseId = useId();

  useEffect(() => {
    return () => {
      if (clabeTimerRef.current !== null) {
        window.clearTimeout(clabeTimerRef.current);
      }
    };
  }, []);

  function clearFieldError(field: string) {
    setErrors((prev) => {
      if (!prev[field]) return prev;
      const next = { ...prev };
      delete next[field];
      return next;
    });
    setFormError(null);
  }

  const normalizedClabe = normalizeClabe(clabe);
  const clabeLenOk = normalizedClabe.length === 18;
  const clabeValid = isValidClabe(normalizedClabe);
  const detectedBank = clabeValid ? detectMxBank(normalizedClabe) : null;

  const whoValid = name.trim().length >= 2 && profession.trim().length >= 2;
  const clientFilledValid =
    clientName.trim().length >= 2 && mxPhoneDigits(clientPhone).length === MX_PHONE_DIGITS;

  function buildInput(includeClient: boolean): OnboardingInput {
    const resolvedActivity =
      businessActivity === OTHER_BUSINESS_ACTIVITY
        ? businessActivityOther.trim()
        : businessActivity.trim();
    const trimmedRegime = taxRegime.trim();
    return {
      name: name.trim(),
      profession: profession.trim(),
      clabe: normalizedClabe,
      businessName: businessName.trim(),
      businessActivity: resolvedActivity,
      rfc: rfc.trim().toUpperCase(),
      ...(trimmedRegime ? { taxRegime: trimmedRegime } : {}),
      ...(includeClient
        ? {
            client: {
              name: clientName.trim(),
              phone: mxPhoneDigits(clientPhone),
              email: clientEmail.trim(),
            },
          }
        : {}),
    };
  }

  function handleSaveClabe(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!clabeValid || clabeSavedMorph) return;
    setErrors({});
    setFormError(null);
    setClabeSavedMorph(true);
    clabeTimerRef.current = window.setTimeout(() => {
      setClabeSavedMorph(false);
      setPhase(3);
    }, 1100);
  }

  function handleNextFromBiz(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const validation = validateOnboarding(buildInput(false));
    const bizErrors: FieldErrors = {};
    for (const key of ['businessName', 'businessActivity', 'rfc', 'taxRegime']) {
      if (validation[key]) bizErrors[key] = validation[key];
    }
    if (Object.keys(bizErrors).length > 0) {
      setErrors(bizErrors);
      setShowBizMore(true);
      return;
    }
    setErrors({});
    setPhase(4);
  }

  async function submitOnboarding(skipClient: boolean) {
    const input = buildInput(!skipClient);
    const validation = validateOnboarding(input);
    if (Object.keys(validation).length > 0) {
      setErrors(validation);
      setPhase(findFirstErrorStep(validation));
      return;
    }

    setErrors({});
    setFormError(null);
    setSkippedClientOnSubmit(skipClient);
    setCreatingStage(0);
    setPhase('creating');

    const t1 = window.setTimeout(() => setCreatingStage(1), 450);
    const t2 = window.setTimeout(() => setCreatingStage(2), 1050);
    const t3 = window.setTimeout(() => setCreatingStage(3), 1650);
    const minAnimation = new Promise<void>((resolve) => window.setTimeout(resolve, 2200));

    try {
      const [created] = await Promise.all([gateway.create(input), minAnimation]);
      setCreatedRecord(created);
      setPhase('ready');
    } catch (error) {
      window.clearTimeout(t1);
      window.clearTimeout(t2);
      window.clearTimeout(t3);
      if (error instanceof OnboardingError) {
        if (error.status === 401 || error.status === 403) {
          onAuthInvalid?.();
          return;
        }
        if (error.status === 409 && error.code === 'already_onboarded') {
          onAlreadyOnboarded?.();
          return;
        }
        setErrors(error.fields);
        setFormError(error.message);
        if (Object.keys(error.fields).length > 0) {
          setPhase(findFirstErrorStep(error.fields));
        } else {
          setPhase(4);
        }
      } else {
        setFormError('No fue posible guardar tu registro. Inténtalo de nuevo.');
        setPhase(4);
      }
    }
  }

  function renderProgress(step: OnboardingStepNumber) {
    return (
      <div className="flow-progress-segments" aria-label={`Paso ${step} de 4`}>
        {[1, 2, 3, 4].map((segment) => (
          <span
            key={segment}
            className={`flow-seg${segment < step ? ' is-done' : segment === step ? ' is-current' : ''}`}
          />
        ))}
      </div>
    );
  }

  if (phase === 'creating') {
    const widthPct = creatingStage === 0 ? '14%' : creatingStage === 1 ? '44%' : creatingStage === 2 ? '76%' : '100%';
    return (
      <div className="flow-stage">
        <section className="flow-shell" aria-busy="true" aria-live="polite">
          <div className="ob-creating">
            <div className="ob-creating-badge" aria-hidden="true">
              P
            </div>
            <h1>Preparando tu cuenta</h1>
            <div className="ob-creating-bar">
              <div className="ob-creating-fill" style={{ width: widthPct }} />
            </div>
            <ul className="ob-creating-steps">
              <li className={creatingStage >= 1 ? 'is-done' : ''}>
                {creatingStage >= 1 ? '✓ Perfil profesional guardado' : '○ Guardando tu perfil profesional'}
              </li>
              <li className={creatingStage >= 2 ? 'is-done' : ''}>
                {creatingStage >= 2 ? '✓ CLABE vinculada con CoDi® / Pey' : '○ Vinculando tu CLABE con CoDi® / Pey'}
              </li>
              <li className={creatingStage >= 3 ? 'is-done' : ''}>
                {creatingStage >= 3 ? '✓ Espacio de cobro listo' : '○ Preparando tu espacio de cobro'}
              </li>
            </ul>
          </div>
        </section>
      </div>
    );
  }

  if (phase === 'ready' && createdRecord) {
    const firstName = createdRecord.name.trim().split(/\s+/)[0] || 'Listo';
    const last4 = createdRecord.clabeLast4 || normalizedClabe.slice(-4);
    const isBankReady = Boolean(createdRecord.bankReady);
    const statusText = isBankReady
      ? 'Activa para cobrar'
      : createdRecord.codiStatus === 'PENDING' || createdRecord.codiStatus === 'PROCESSING'
        ? 'En validación (hasta 5 días)'
        : 'Pendiente de activar en Perfil';

    return (
      <div className="flow-stage">
        <section className="flow-shell">
          <div className="flow-content">
            <div className="ob-ready-photo">
              <img
                src="/onboarding/ready-celebration.jpg"
                alt="Profesional y clienta confirmando un cobro en Kobra.la"
              />
            </div>

            <div className="ob-ready-head">
              <div className="ob-ready-check" aria-hidden="true">
                ✓
              </div>
              <div className="flow-head">
                <h1>¡Listo, {firstName}!</h1>
                <p>Ya puedes explorar Kobra.la y preparar tus cobros.</p>
              </div>
            </div>

            <div className="ob-ready-card">
              <div className="ob-ready-row">
                <span>Cuenta destino</span>
                <strong>CLABE •••• {last4}</strong>
              </div>
              <div className="ob-ready-row">
                <span>Activación Banxico / Pey</span>
                <span className={`ob-status-pill${isBankReady ? ' is-active' : ''}`}>{statusText}</span>
              </div>
              <div className="ob-ready-row">
                <span>Primer cliente</span>
                <strong>
                  {!skippedClientOnSubmit && clientName.trim()
                    ? clientName.trim()
                    : 'Omitido (lo puedes agregar al cobrar)'}
                </strong>
              </div>
            </div>

            <div className="flow-trust-strip">
              <span aria-hidden="true">⚡</span>
              <span>
                {isBankReady
                  ? 'Tu cuenta ya puede recibir cobros por QR CoDi® o al celular directo a tu banco.'
                  : 'En cuanto Banxico active tu CLABE, podrás cobrar por QR CoDi® o al celular sin comisiones.'}
              </span>
            </div>
          </div>

          <div className="flow-footer-cta">
            <button
              type="button"
              className="flow-cta-btn"
              onClick={() => onCreated?.(createdRecord.id)}
            >
              Ir a mi Home
            </button>
          </div>
        </section>
      </div>
    );
  }

  return (
    <div className="flow-stage">
      <section className="flow-shell">
        {/* Topbar */}
        <div className="flow-topbar">
          <div className="flow-topbar-slot is-left">
            {phase === 'edu' ? (
              <span className="flow-spacer-44" />
            ) : (
              <button
                type="button"
                className="flow-icon-btn"
                aria-label="Volver"
                disabled={clabeSavedMorph}
                onClick={() => {
                  if (phase === 1) setPhase('edu');
                  else if (phase === 2) setPhase(1);
                  else if (phase === 3) setPhase(2);
                  else if (phase === 4) setPhase(3);
                }}
              >
                ←
              </button>
            )}
          </div>

          <div className="flow-topbar-slot is-center">
            {phase === 'edu' ? (
              <span className="flow-topbar-title">Cómo cobras en Kobra.la</span>
            ) : typeof phase === 'number' ? (
              renderProgress(phase)
            ) : null}
          </div>

          <div className="flow-topbar-slot is-right">
            {phase === 'edu' && onSignOut ? (
              <button type="button" className="flow-skip-btn" onClick={onSignOut}>
                Salir
              </button>
            ) : phase === 3 ? (
              <button type="button" className="flow-skip-btn" onClick={() => setPhase(4)}>
                Omitir
              </button>
            ) : phase === 4 ? (
              <button type="button" className="flow-skip-btn" onClick={() => void submitOnboarding(true)}>
                Omitir
              </button>
            ) : (
              <span className="flow-spacer-44" />
            )}
          </div>
        </div>

        {/* Phase 0: Educational CoDi interlude */}
        {phase === 'edu' && (
          <>
            <div className="flow-content">
              <span className="ob-edu-badge">✓ Cuenta creada · 1 minuto más</span>

              <div className="ob-edu-art">
                <img
                  src="/onboarding/edu-codi-direct.jpg"
                  alt="Pago QR CoDi directo de tu celular a tu cuenta bancaria sin intermediarios"
                />
              </div>

              <header className="flow-head">
                <h1>Tu dinero va directo a tu banco</h1>
                <p>
                  Al conectar tu CLABE, cada pago con QR CoDi® o al celular cae en tu cuenta sin pasar por
                  terceros.
                </p>
              </header>

              <ul className="ob-edu-benefits">
                <li>
                  <span className="ob-edu-tick" aria-hidden="true">
                    ✓
                  </span>
                  0% de comisión con CoDi® de Banxico
                </li>
                <li>
                  <span className="ob-edu-tick" aria-hidden="true">
                    ✓
                  </span>
                  Sin retenciones ni saldos atrapados
                </li>
                <li>
                  <span className="ob-edu-tick" aria-hidden="true">
                    ✓
                  </span>
                  Configuras tu CLABE una sola vez
                </li>
              </ul>

              {accountEmail && (
                <div className="ob-account-pill">
                  <span>Sesión: {accountEmail}</span>
                  {!emailVerified && onVerifyEmail && (
                    <button type="button" className="ob-account-link" onClick={onVerifyEmail}>
                      Verificar correo
                    </button>
                  )}
                </div>
              )}
            </div>

            <div className="flow-footer-cta">
              <button type="button" className="flow-cta-btn" onClick={() => setPhase(1)}>
                Configurar mi cuenta
              </button>
            </div>
          </>
        )}

        {/* Step 1/4: Who are you */}
        {phase === 1 && (
          <>
            <div className="flow-content is-balanced">
              <form
                id={`${baseId}-step-1`}
                className="flow-step-wrap"
                onSubmit={(event) => {
                  event.preventDefault();
                  if (!whoValid) return;
                  setErrors({});
                  setPhase(2);
                }}
                noValidate
              >
                <header className="flow-head">
                  <h1>¿Cómo te llamas y a qué te dedicas?</h1>
                  <p>Así te reconocerán tus clientes al momento de pagarte.</p>
                </header>

                <div className="flow-field-stack">
                  <div className="flow-field">
                    <label htmlFor={`${baseId}-name`}>Tu nombre completo</label>
                    <div className={`flow-input-box${errors.name ? ' is-error' : ''}`}>
                      <input
                        id={`${baseId}-name`}
                        name="name"
                        type="text"
                        autoComplete="name"
                        autoFocus
                        placeholder="Ej. Ana García López"
                        value={name}
                        onChange={(event) => {
                          setName(event.target.value);
                          clearFieldError('name');
                        }}
                      />
                    </div>
                    {errors.name && (
                      <small role="alert" className="flow-error">
                        {errors.name}
                      </small>
                    )}
                  </div>

                  <div className="flow-field">
                    <label htmlFor={`${baseId}-profession`}>Tu oficio o servicio</label>
                    <div className={`flow-input-box${errors.profession ? ' is-error' : ''}`}>
                      <input
                        id={`${baseId}-profession`}
                        name="profession"
                        type="text"
                        placeholder="Ej. Electricista, clases de inglés"
                        value={profession}
                        onChange={(event) => {
                          setProfession(event.target.value);
                          clearFieldError('profession');
                        }}
                      />
                    </div>
                    {errors.profession && (
                      <small role="alert" className="flow-error">
                        {errors.profession}
                      </small>
                    )}
                  </div>

                  <div className="ob-chip-row" aria-label="Sugerencias rápidas de oficio">
                    {PROFESSION_CHIPS.map((chip) => {
                      const selected = profession.trim().toLowerCase() === chip.toLowerCase();
                      return (
                        <button
                          key={chip}
                          type="button"
                          className={`ob-chip${selected ? ' is-selected' : ''}`}
                          onClick={() => {
                            setProfession(chip);
                            clearFieldError('profession');
                          }}
                        >
                          {chip}
                        </button>
                      );
                    })}
                  </div>
                </div>
              </form>
            </div>

            <div className="flow-footer-cta">
              <button
                type="submit"
                form={`${baseId}-step-1`}
                className="flow-cta-btn"
                disabled={!whoValid}
              >
                Continuar
              </button>
            </div>
          </>
        )}

        {/* Step 2/4: Dedicated CLABE */}
        {phase === 2 && (
          <>
            <div className="flow-content is-balanced">
              <form
                id={`${baseId}-step-2`}
                className="flow-step-wrap"
                onSubmit={handleSaveClabe}
                noValidate
              >
                <header className="flow-head">
                  <h1>¿Dónde recibes tus pagos?</h1>
                  <p>
                    Tus cobros CoDi® caen directo a tu banco con <strong>0% de comisión</strong>.
                  </p>
                </header>

                <div className="flow-field-stack">
                  <div className="flow-field">
                    <div className="flow-field-label-row">
                      <label htmlFor={`${baseId}-clabe`}>CLABE interbancaria (18 dígitos)</label>
                      <button
                        type="button"
                        className="ob-help-btn"
                        aria-label="¿Dónde encuentro mi CLABE?"
                        aria-expanded={showClabeHelp}
                        onClick={() => setShowClabeHelp((prev) => !prev)}
                      >
                        ?
                      </button>
                    </div>
                    <div
                      className={`flow-input-box${
                        errors.clabe || (clabeLenOk && !clabeValid)
                          ? ' is-error'
                          : clabeValid
                            ? ' is-valid'
                            : ''
                      }`}
                    >
                      <input
                        id={`${baseId}-clabe`}
                        name="clabe"
                        className="is-mono"
                        type="text"
                        inputMode="numeric"
                        maxLength={22}
                        autoFocus
                        placeholder="000000000000000000"
                        value={clabe}
                        disabled={clabeSavedMorph}
                        onChange={(event) => {
                          setClabe(event.target.value.replace(/[^\d\s-]/g, '').slice(0, 22));
                          clearFieldError('clabe');
                        }}
                      />
                    </div>
                    {errors.clabe && (
                      <small role="alert" className="flow-error">
                        {errors.clabe}
                      </small>
                    )}
                  </div>

                  {showClabeHelp && (
                    <div className="ob-help-popover" role="region" aria-label="Ayuda para encontrar tu CLABE">
                      <strong>¿Dónde encuentro mi CLABE?</strong>
                      <span>
                        Abre la app de tu banco → entra a tu cuenta → busca{' '}
                        <em>&ldquo;CLABE interbancaria&rdquo;</em> (son <strong>18 dígitos</strong>, no los 16
                        de tu tarjeta).
                      </span>
                      <div className="ob-help-visual">
                        <span>CLABE (18 dígitos)</span>
                        <strong>0020 1007 •••• •••• 71</strong>
                      </div>
                    </div>
                  )}

                  <ul className="flow-checklist" aria-live="polite">
                    <li className={clabeLenOk ? 'is-ok' : ''}>
                      <span className="flow-dot" aria-hidden="true">
                        {clabeLenOk ? '✓' : ''}
                      </span>
                      18 dígitos numéricos ({normalizedClabe.length}/18)
                    </li>
                    <li className={clabeValid ? 'is-ok' : clabeLenOk ? 'is-bad' : ''}>
                      <span className="flow-dot" aria-hidden="true">
                        {clabeValid ? '✓' : clabeLenOk ? '!' : ''}
                      </span>
                      {clabeValid
                        ? detectedBank
                          ? `CLABE válida · ${detectedBank}`
                          : 'CLABE válida ante Banxico'
                        : clabeLenOk
                          ? 'El dígito verificador no coincide, revisa los números'
                          : 'Dígito verificador Banxico válido'}
                    </li>
                  </ul>

                  {formError && (
                    <p role="alert" className="flow-alert">
                      {formError}
                    </p>
                  )}

                  <div className="flow-trust-strip">
                    <span aria-hidden="true">🔒</span>
                    <span>
                      Kobra.la nunca retiene ni custodia tu dinero. Solo guardamos los últimos 4 dígitos para
                      mostrarlos en tu perfil.
                    </span>
                  </div>
                </div>
              </form>
            </div>

            <div className="flow-footer-cta">
              <button
                type="submit"
                form={`${baseId}-step-2`}
                className={`flow-cta-btn${clabeSavedMorph ? ' is-saved' : ''}`}
                disabled={!clabeValid || clabeSavedMorph}
              >
                {clabeSavedMorph ? '✓ CLABE guardada · ¡Ya casi terminamos!' : 'Guardar CLABE'}
              </button>
            </div>
          </>
        )}

        {/* Step 3/4: Business (optional + Skip) */}
        {phase === 3 && (
          <>
            <div className="flow-content is-balanced">
              <form
                id={`${baseId}-step-3`}
                className="flow-step-wrap"
                onSubmit={handleNextFromBiz}
                noValidate
              >
                <header className="flow-head">
                  <h1>¿Usas nombre de negocio?</h1>
                  <p>Si trabajas por tu cuenta a tu nombre, puedes omitir este paso y editarlo después.</p>
                </header>

                <div className="flow-field-stack">
                  <div className="flow-field">
                    <label htmlFor={`${baseId}-businessName`}>Nombre comercial (opcional)</label>
                    <div className={`flow-input-box${errors.businessName ? ' is-error' : ''}`}>
                      <input
                        id={`${baseId}-businessName`}
                        name="businessName"
                        type="text"
                        autoComplete="organization"
                        placeholder="Ej. Instalaciones Eléctricas García"
                        value={businessName}
                        onChange={(event) => {
                          setBusinessName(event.target.value);
                          clearFieldError('businessName');
                        }}
                      />
                    </div>
                    {errors.businessName && (
                      <small role="alert" className="flow-error">
                        {errors.businessName}
                      </small>
                    )}
                  </div>

                  <button
                    type="button"
                    className="ob-accordion-btn"
                    aria-expanded={showBizMore}
                    onClick={() => setShowBizMore((prev) => !prev)}
                  >
                    {showBizMore
                      ? '− Ocultar datos fiscales'
                      : '+ Agregar giro, RFC y régimen fiscal (opcional)'}
                  </button>

                  {showBizMore && (
                    <div className="ob-extra-fields">
                      <div className="flow-field">
                        <label htmlFor={`${baseId}-activity`}>Giro del negocio</label>
                        <div className="flow-input-box">
                          <select
                            id={`${baseId}-activity`}
                            name="businessActivity"
                            value={businessActivity}
                            onChange={(event) => {
                              setBusinessActivity(event.target.value);
                              if (event.target.value !== OTHER_BUSINESS_ACTIVITY) {
                                setBusinessActivityOther('');
                              }
                              clearFieldError('businessActivity');
                            }}
                          >
                            <option value="">Sin especificar</option>
                            {BUSINESS_ACTIVITIES.map((option) => (
                              <option key={option} value={option}>
                                {option}
                              </option>
                            ))}
                            <option value={OTHER_BUSINESS_ACTIVITY}>{OTHER_BUSINESS_ACTIVITY}</option>
                          </select>
                        </div>
                        {businessActivity === OTHER_BUSINESS_ACTIVITY && (
                          <div className="flow-input-box">
                            <input
                              name="businessActivityOther"
                              type="text"
                              aria-label="Escribe el giro del negocio"
                              placeholder="Escribe el giro del negocio"
                              value={businessActivityOther}
                              onChange={(event) => setBusinessActivityOther(event.target.value)}
                            />
                          </div>
                        )}
                      </div>

                      <div className="flow-field">
                        <label htmlFor={`${baseId}-rfc`}>RFC</label>
                        <div className={`flow-input-box${errors.rfc ? ' is-error' : ''}`}>
                          <input
                            id={`${baseId}-rfc`}
                            name="rfc"
                            className="is-mono"
                            type="text"
                            maxLength={13}
                            placeholder="Ej. GALA900101XXX"
                            value={rfc}
                            onChange={(event) => {
                              setRfc(event.target.value.toUpperCase());
                              clearFieldError('rfc');
                            }}
                          />
                        </div>
                        {errors.rfc && (
                          <small role="alert" className="flow-error">
                            {errors.rfc}
                          </small>
                        )}
                      </div>

                      <div className="flow-field">
                        <label htmlFor={`${baseId}-taxRegime`}>Régimen fiscal</label>
                        <div className="flow-input-box">
                          <input
                            id={`${baseId}-taxRegime`}
                            name="taxRegime"
                            type="text"
                            placeholder="Ej. RESICO"
                            value={taxRegime}
                            onChange={(event) => {
                              setTaxRegime(event.target.value);
                              clearFieldError('taxRegime');
                            }}
                          />
                        </div>
                      </div>
                    </div>
                  )}
                </div>
              </form>
            </div>

            <div className="flow-footer-cta">
              <button type="submit" form={`${baseId}-step-3`} className="flow-cta-btn">
                Continuar
              </button>
            </div>
          </>
        )}

        {/* Step 4/4: First client (optional + Skip) */}
        {phase === 4 && (
          <>
            <div className="flow-content is-balanced">
              <form
                id={`${baseId}-step-4`}
                className="flow-step-wrap"
                onSubmit={(event) => {
                  event.preventDefault();
                  void submitOnboarding(false);
                }}
                noValidate
              >
                <header className="flow-head">
                  <h1>¿Quieres agregar a tu primer cliente?</h1>
                  <p>
                    Te ahorra tiempo al cobrar. Si prefieres explorar la app primero, puedes omitirlo y
                    agregarlo al momento de cobrar.
                  </p>
                </header>

                <div className="flow-field-stack">
                  <div className="flow-field">
                    <label htmlFor={`${baseId}-cl-name`}>Nombre del cliente</label>
                    <div className={`flow-input-box${errors['client.name'] ? ' is-error' : ''}`}>
                      <input
                        id={`${baseId}-cl-name`}
                        name="client.name"
                        type="text"
                        placeholder="Ej. Carlos Mendoza"
                        value={clientName}
                        onChange={(event) => {
                          setClientName(event.target.value);
                          clearFieldError('client.name');
                        }}
                      />
                    </div>
                    {errors['client.name'] && (
                      <small role="alert" className="flow-error">
                        {errors['client.name']}
                      </small>
                    )}
                  </div>

                  <div className="flow-field">
                    <label htmlFor={`${baseId}-cl-phone`}>Celular (10 dígitos)</label>
                    <div className={`flow-input-box${errors['client.phone'] ? ' is-error' : ''}`}>
                      <span className="flow-prefix-pill" aria-hidden="true">
                        +52
                      </span>
                      <input
                        id={`${baseId}-cl-phone`}
                        name="client.phone"
                        className="is-mono"
                        type="tel"
                        inputMode="numeric"
                        maxLength={12}
                        placeholder="55 9876 5432"
                        value={formatMxPhone(clientPhone)}
                        onChange={(event) => {
                          setClientPhone(mxPhoneDigits(event.target.value));
                          clearFieldError('client.phone');
                        }}
                      />
                    </div>
                    {errors['client.phone'] && (
                      <small role="alert" className="flow-error">
                        {errors['client.phone']}
                      </small>
                    )}
                  </div>

                  <div className="flow-field">
                    <label htmlFor={`${baseId}-cl-email`}>Correo electrónico (opcional)</label>
                    <div className={`flow-input-box${errors['client.email'] ? ' is-error' : ''}`}>
                      <input
                        id={`${baseId}-cl-email`}
                        name="client.email"
                        type="email"
                        inputMode="email"
                        placeholder="carlos@ejemplo.mx"
                        value={clientEmail}
                        onChange={(event) => {
                          setClientEmail(event.target.value);
                          clearFieldError('client.email');
                        }}
                      />
                    </div>
                    {errors['client.email'] && (
                      <small role="alert" className="flow-error">
                        {errors['client.email']}
                      </small>
                    )}
                  </div>

                  {formError && (
                    <p role="alert" className="flow-alert">
                      {formError}
                    </p>
                  )}
                </div>
              </form>
            </div>

            <div className="flow-footer-cta">
              <button
                type="submit"
                form={`${baseId}-step-4`}
                className="flow-cta-btn"
                disabled={!clientFilledValid}
              >
                Guardar cliente y continuar
              </button>
              <button
                type="button"
                className="flow-cta-secondary"
                onClick={() => void submitOnboarding(true)}
              >
                Omitir y explorar Kobra.la
              </button>
            </div>
          </>
        )}
      </section>
    </div>
  );
}
