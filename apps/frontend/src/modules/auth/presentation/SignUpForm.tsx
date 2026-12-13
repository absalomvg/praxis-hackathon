import { useId, useState, type FormEvent } from 'react';
import { AuthError, type AuthGateway } from '../application/auth-gateway';
import {
  formatMxPhone,
  isValidEmail,
  isValidPin,
  MX_PHONE_DIGITS,
  mxPhoneDigits,
  PIN_LENGTH,
  type Account,
  type FieldErrors,
} from '../domain/auth';
import { AuthLayout } from './AuthLayout';

interface SignUpFormProps {
  readonly gateway: AuthGateway;
  readonly onAuthenticated: (account: Account) => void;
  readonly onGoToLogin: () => void;
}

type SignUpStep = 1 | 2 | 3;

function isObviousPin(pin: string): boolean {
  if (pin.length < PIN_LENGTH) return false;
  if (/^(\d)\1{5}$/.test(pin)) return true;
  return '0123456789'.includes(pin) || '9876543210'.includes(pin);
}

export function SignUpForm({ gateway, onAuthenticated, onGoToLogin }: SignUpFormProps) {
  const [step, setStep] = useState<SignUpStep>(1);
  const [email, setEmail] = useState('');
  const [phoneDigits, setPhoneDigits] = useState('');
  const [pin, setPin] = useState('');
  const [confirmPin, setConfirmPin] = useState('');
  const [showPin, setShowPin] = useState(false);
  const [showConfirmPin, setShowConfirmPin] = useState(false);
  const [acceptedPrivacy, setAcceptedPrivacy] = useState(true);
  const [errors, setErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  const baseId = useId();
  const formId = `${baseId}-signup-step-${step}`;

  function clearError(field: string) {
    setErrors((prev) => {
      if (!prev[field]) return prev;
      const next = { ...prev };
      delete next[field];
      return next;
    });
    setFormError(null);
  }

  const emailValid = isValidEmail(email) && email.trim().length <= 255;
  const phoneValid = phoneDigits.length === MX_PHONE_DIGITS;
  const pinLenOk = isValidPin(pin);
  const pinObvious = isObviousPin(pin);
  const pinSeqOk = pinLenOk && !pinObvious;
  const pinMatchOk = pinLenOk && confirmPin.length === PIN_LENGTH && pin === confirmPin;
  const canSubmitFinal = pinLenOk && pinSeqOk && pinMatchOk && acceptedPrivacy;

  function handleNextFromEmail(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!emailValid) {
      setErrors({ email: 'Ingresa un correo electrónico válido.' });
      return;
    }
    setErrors({});
    setStep(2);
  }

  function handleNextFromPhone(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!phoneValid) {
      setErrors({ phone: `Ingresa un celular de ${MX_PHONE_DIGITS} dígitos.` });
      return;
    }
    setErrors({});
    setStep(3);
  }

  async function handleCreateAccount(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (submitting || !canSubmitFinal) return;

    setSubmitting(true);
    setErrors({});
    setFormError(null);
    try {
      const account = await gateway.signUp({
        email: email.trim(),
        phone: `+52${phoneDigits}`,
        pin,
      });
      onAuthenticated(account);
    } catch (error) {
      if (error instanceof AuthError) {
        setErrors(error.fields);
        setFormError(error.message);
        if (error.fields.email) {
          setStep(1);
        } else if (error.fields.phone) {
          setStep(2);
        }
      } else {
        setFormError('No fue posible crear tu cuenta. Inténtalo de nuevo.');
      }
    } finally {
      setSubmitting(false);
    }
  }

  const progress = (
    <div className="flow-progress-segments" aria-label={`Paso ${step} de 3`}>
      {[1, 2, 3].map((segment) => (
        <span
          key={segment}
          className={`flow-seg${segment < step ? ' is-done' : segment === step ? ' is-current' : ''}`}
        />
      ))}
    </div>
  );

  const backAction =
    step === 1 ? onGoToLogin : () => setStep((prev) => (prev === 3 ? 2 : 1));

  return (
    <AuthLayout
      topLeft={
        <button
          type="button"
          className="flow-icon-btn"
          aria-label="Volver"
          disabled={submitting}
          onClick={backAction}
        >
          ←
        </button>
      }
      topCenter={progress}
      footer={
        <>
          {step === 1 && (
            <button type="submit" form={formId} className="flow-cta-btn" disabled={!emailValid}>
              Continuar
            </button>
          )}
          {step === 2 && (
            <button type="submit" form={formId} className="flow-cta-btn" disabled={!phoneValid}>
              Continuar
            </button>
          )}
          {step === 3 && (
            <button
              type="submit"
              form={formId}
              className="flow-cta-btn"
              disabled={!canSubmitFinal || submitting}
              aria-busy={submitting}
            >
              {submitting ? 'Creando cuenta…' : 'Crear cuenta'}
            </button>
          )}
          {step === 1 && (
            <button
              type="button"
              className="flow-link-btn is-center"
              onClick={onGoToLogin}
              disabled={submitting}
            >
              ¿Ya tienes cuenta? Entra aquí
            </button>
          )}
        </>
      }
    >
      {step === 1 && (
        <form id={formId} className="flow-step-wrap" onSubmit={handleNextFromEmail} noValidate>
          <header className="flow-head">
            <h1>Empecemos con tu correo</h1>
            <p>Lo usaremos para verificar tu cuenta y ayudarte si olvidas tu PIN.</p>
          </header>

          <div className="flow-field">
            <label htmlFor={`${baseId}-email`}>Correo electrónico</label>
            <div className={`flow-input-box${errors.email ? ' is-error' : emailValid ? ' is-valid' : ''}`}>
              <input
                id={`${baseId}-email`}
                name="email"
                type="email"
                inputMode="email"
                autoComplete="email"
                autoFocus
                placeholder="ana@correo.mx"
                value={email}
                aria-required="true"
                aria-invalid={Boolean(errors.email)}
                onChange={(event) => {
                  setEmail(event.target.value);
                  clearError('email');
                }}
              />
            </div>
            {errors.email && (
              <small role="alert" className="flow-error">
                {errors.email}
              </small>
            )}
          </div>

          {formError && !errors.email && (
            <p role="alert" className="flow-alert">
              {formError}
            </p>
          )}
        </form>
      )}

      {step === 2 && (
        <form id={formId} className="flow-step-wrap" onSubmit={handleNextFromPhone} noValidate>
          <header className="flow-head">
            <h1>¿Cuál es tu celular?</h1>
            <p>También podrás iniciar sesión rápido con tus 10 dígitos.</p>
          </header>

          <div className="flow-field">
            <label htmlFor={`${baseId}-phone`}>Teléfono celular</label>
            <div className={`flow-input-box${errors.phone ? ' is-error' : phoneValid ? ' is-valid' : ''}`}>
              <span className="flow-prefix-pill" aria-hidden="true">
                +52
              </span>
              <input
                id={`${baseId}-phone`}
                name="phone"
                className="is-mono"
                type="tel"
                inputMode="numeric"
                autoComplete="tel-national"
                autoFocus
                placeholder="55 1234 5678"
                value={formatMxPhone(phoneDigits)}
                aria-required="true"
                aria-invalid={Boolean(errors.phone)}
                onChange={(event) => {
                  setPhoneDigits(mxPhoneDigits(event.target.value));
                  clearError('phone');
                }}
              />
            </div>
            {errors.phone && (
              <small role="alert" className="flow-error">
                {errors.phone}
              </small>
            )}
          </div>

          {formError && !errors.phone && (
            <p role="alert" className="flow-alert">
              {formError}
            </p>
          )}
        </form>
      )}

      {step === 3 && (
        <form id={formId} className="flow-step-wrap" onSubmit={handleCreateAccount} noValidate>
          <header className="flow-head">
            <h1>Crea tu PIN de acceso</h1>
            <p>6 números fáciles de recordar para proteger tus cobros.</p>
          </header>

          <div className="flow-field-stack">
            <div className="flow-field">
              <label htmlFor={`${baseId}-pin`}>PIN de 6 dígitos</label>
              <div className={`flow-input-box${pinObvious || errors.pin ? ' is-error' : pinSeqOk ? ' is-valid' : ''}`}>
                <input
                  id={`${baseId}-pin`}
                  name="pin"
                  className="is-pin"
                  type={showPin ? 'text' : 'password'}
                  inputMode="numeric"
                  maxLength={PIN_LENGTH}
                  autoComplete="new-password"
                  autoFocus
                  placeholder="••••••"
                  value={pin}
                  disabled={submitting}
                  onChange={(event) => {
                    setPin(event.target.value.replace(/\D/g, '').slice(0, PIN_LENGTH));
                    clearError('pin');
                  }}
                />
                <button
                  type="button"
                  className="flow-inline-toggle"
                  aria-label={showPin ? 'Ocultar PIN' : 'Mostrar PIN'}
                  aria-pressed={showPin}
                  disabled={submitting}
                  onClick={() => setShowPin((prev) => !prev)}
                >
                  {showPin ? 'Ocultar' : 'Mostrar'}
                </button>
              </div>
              {errors.pin && (
                <small role="alert" className="flow-error">
                  {errors.pin}
                </small>
              )}
            </div>

            <div className="flow-field">
              <label htmlFor={`${baseId}-pin2`}>Confirma tu PIN</label>
              <div
                className={`flow-input-box${
                  confirmPin.length === PIN_LENGTH && !pinMatchOk ? ' is-error' : pinMatchOk ? ' is-valid' : ''
                }`}
              >
                <input
                  id={`${baseId}-pin2`}
                  name="confirmPin"
                  className="is-pin"
                  type={showConfirmPin ? 'text' : 'password'}
                  inputMode="numeric"
                  maxLength={PIN_LENGTH}
                  autoComplete="new-password"
                  placeholder="••••••"
                  value={confirmPin}
                  disabled={submitting}
                  onChange={(event) => {
                    setConfirmPin(event.target.value.replace(/\D/g, '').slice(0, PIN_LENGTH));
                    clearError('confirmPin');
                  }}
                />
                <button
                  type="button"
                  className="flow-inline-toggle"
                  aria-label={showConfirmPin ? 'Ocultar confirmación' : 'Mostrar confirmación'}
                  aria-pressed={showConfirmPin}
                  disabled={submitting}
                  onClick={() => setShowConfirmPin((prev) => !prev)}
                >
                  {showConfirmPin ? 'Ocultar' : 'Mostrar'}
                </button>
              </div>
            </div>

            <ul className="flow-checklist" aria-live="polite">
              <li className={pinLenOk ? 'is-ok' : ''}>
                <span className="flow-dot" aria-hidden="true">
                  {pinLenOk ? '✓' : ''}
                </span>
                Exactamente 6 dígitos
              </li>
              <li className={pinObvious ? 'is-bad' : pinSeqOk ? 'is-ok' : ''}>
                <span className="flow-dot" aria-hidden="true">
                  {pinObvious ? '!' : pinSeqOk ? '✓' : ''}
                </span>
                Sin secuencias obvias (ej. 123456 o 000000)
              </li>
              <li className={pinMatchOk ? 'is-ok' : confirmPin.length === PIN_LENGTH ? 'is-bad' : ''}>
                <span className="flow-dot" aria-hidden="true">
                  {pinMatchOk ? '✓' : confirmPin.length === PIN_LENGTH ? '!' : ''}
                </span>
                Ambos PIN coinciden
              </li>
            </ul>

            <label className="flow-consent-row">
              <input
                type="checkbox"
                checked={acceptedPrivacy}
                disabled={submitting}
                onChange={(event) => setAcceptedPrivacy(event.target.checked)}
              />
              <span>
                Acepto el <strong>Aviso de Privacidad</strong> de Kobra.la y entiendo que los pagos van directo a mi
                cuenta bancaria.
              </span>
            </label>

            {formError && (
              <p role="alert" className="flow-alert">
                {formError}
              </p>
            )}
          </div>
        </form>
      )}
    </AuthLayout>
  );
}
