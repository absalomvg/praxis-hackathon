import { useId, useRef, useState, type FormEvent } from 'react';
import { AuthError, type AuthGateway } from '../application/auth-gateway';
import { PIN_LENGTH, validateLogIn, type Account, type FieldErrors } from '../domain/auth';
import { AuthLayout } from './AuthLayout';

interface LoginFormProps {
  readonly gateway: AuthGateway;
  readonly onAuthenticated: (account: Account) => void;
  readonly onGoToSignUp: () => void;
  readonly onGoToRecover: () => void;
  readonly onGoToWelcome?: () => void;
}

export function LoginForm({
  gateway,
  onAuthenticated,
  onGoToSignUp,
  onGoToRecover,
  onGoToWelcome,
}: LoginFormProps) {
  const [identifier, setIdentifier] = useState('');
  const [pin, setPin] = useState('');
  const [showPin, setShowPin] = useState(false);
  const [errors, setErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  const formRef = useRef<HTMLFormElement>(null);
  const baseId = useId();

  function focusField(name: string) {
    requestAnimationFrame(() => {
      const element = formRef.current?.elements.namedItem(name) as HTMLElement | null;
      element?.focus();
    });
  }

  async function handleSubmit(event?: FormEvent<HTMLFormElement>) {
    event?.preventDefault();
    if (submitting) return;

    const validation = validateLogIn({ identifier, pin });
    setErrors(validation);
    setFormError(null);
    if (Object.keys(validation).length > 0) {
      focusField(Object.keys(validation)[0]!);
      return;
    }

    setSubmitting(true);
    try {
      const account = await gateway.logIn({ identifier: identifier.trim(), pin });
      onAuthenticated(account);
    } catch (error) {
      if (error instanceof AuthError) {
        if (Object.keys(error.fields).length > 0) {
          setErrors(error.fields);
          focusField(Object.keys(error.fields)[0]!);
        }
        setFormError(error.message);
      } else {
        setFormError('No fue posible iniciar sesión. Inténtalo de nuevo.');
      }
    } finally {
      setSubmitting(false);
    }
  }

  const identifierId = `${baseId}-identifier`;
  const pinId = `${baseId}-pin`;
  const formId = `${baseId}-login-form`;

  return (
    <AuthLayout
      topLeft={
        onGoToWelcome ? (
          <button
            type="button"
            className="flow-icon-btn"
            aria-label="Ver bienvenida"
            onClick={onGoToWelcome}
            disabled={submitting}
          >
            ←
          </button>
        ) : undefined
      }
      topCenter={<span className="flow-topbar-title">Iniciar sesión</span>}
      showPrivacyFooter
      footer={
        <>
          <button
            type="submit"
            form={formId}
            className="flow-cta-btn"
            disabled={submitting}
            aria-busy={submitting}
          >
            {submitting ? 'Entrando…' : 'Entrar'}
          </button>
          <button
            type="button"
            className="flow-cta-secondary"
            onClick={onGoToSignUp}
            disabled={submitting}
          >
            Crear cuenta nueva
          </button>
        </>
      }
    >
      <div className="flow-brand-lockup">
        <img
          src="/brand/logo-mark-dark.png"
          alt=""
          className="flow-brand-mark"
          width={36}
          height={36}
          aria-hidden="true"
        />
        <span className="flow-brand-name">
          Kobra<span className="flow-brand-dot">.la</span>
        </span>
      </div>

      <header className="flow-head">
        <h1>Entra a tu cuenta</h1>
        <p>Cobra con CoDi® directo a tu banco y sin comisiones.</p>
      </header>

      <form id={formId} ref={formRef} className="flow-field-stack" onSubmit={handleSubmit} noValidate>
        <div className="flow-field">
          <label htmlFor={identifierId}>Correo o celular</label>
          <div className={`flow-input-box${errors.identifier ? ' is-error' : ''}`}>
            <input
              id={identifierId}
              name="identifier"
              type="text"
              autoComplete="username"
              placeholder="ana@correo.mx o 55 1234 5678"
              value={identifier}
              disabled={submitting}
              aria-required="true"
              aria-invalid={Boolean(errors.identifier)}
              onChange={(event) => {
                setIdentifier(event.target.value);
                setErrors((prev) => ({ ...prev, identifier: '' }));
                setFormError(null);
              }}
            />
          </div>
          {errors.identifier && (
            <small role="alert" className="flow-error">
              {errors.identifier}
            </small>
          )}
        </div>

        <div className="flow-field">
          <label htmlFor={pinId}>PIN de 6 dígitos</label>
          <div className={`flow-input-box${errors.pin ? ' is-error' : ''}`}>
            <input
              id={pinId}
              name="pin"
              className="is-pin"
              type={showPin ? 'text' : 'password'}
              inputMode="numeric"
              pattern="[0-9]{6}"
              maxLength={PIN_LENGTH}
              autoComplete="current-password"
              placeholder="••••••"
              value={pin}
              disabled={submitting}
              aria-required="true"
              aria-invalid={Boolean(errors.pin)}
              onChange={(event) => {
                setPin(event.target.value.replace(/\D/g, '').slice(0, PIN_LENGTH));
                setErrors((prev) => ({ ...prev, pin: '' }));
                setFormError(null);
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

        <button
          type="button"
          className="flow-link-btn"
          onClick={onGoToRecover}
          disabled={submitting}
        >
          ¿Olvidaste tu PIN?
        </button>

        {formError && (
          <p role="alert" className="flow-alert">
            {formError}
          </p>
        )}
      </form>
    </AuthLayout>
  );
}
