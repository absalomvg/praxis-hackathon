import { useId, useState, type FormEvent } from 'react';
import { AuthError, type AuthGateway } from '../application/auth-gateway';
import {
  isValidIdentifier,
  PIN_LENGTH,
  validateRecoverPin,
  type Account,
  type AuthConfig,
  type FieldErrors,
} from '../domain/auth';
import { AuthLayout } from './AuthLayout';
import { OtpInput } from './OtpInput';

interface RecoverPinFormProps {
  readonly gateway: AuthGateway;
  readonly config: AuthConfig;
  readonly onAuthenticated: (account: Account) => void;
  readonly onGoToLogin: () => void;
}

export function RecoverPinForm({
  gateway,
  config,
  onAuthenticated,
  onGoToLogin,
}: RecoverPinFormProps) {
  const requiresCode = config.pinResetRequiresCode;
  const [step, setStep] = useState<'request' | 'confirm'>(requiresCode ? 'request' : 'confirm');
  const [identifier, setIdentifier] = useState('');
  const [code, setCode] = useState('');
  const [pin, setPin] = useState('');
  const [confirmPin, setConfirmPin] = useState('');
  const [showPin, setShowPin] = useState(false);
  const [showConfirmPin, setShowConfirmPin] = useState(false);
  const [errors, setErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  const baseId = useId();
  const formId = `${baseId}-recover-${step}`;

  function clearError(field: string) {
    setErrors((prev) => {
      if (!prev[field]) return prev;
      const next = { ...prev };
      delete next[field];
      return next;
    });
    setFormError(null);
  }

  async function handleStart(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (submitting) return;
    if (!identifier.trim()) {
      setErrors({ identifier: 'Este campo es obligatorio.' });
      return;
    }
    if (!isValidIdentifier(identifier)) {
      setErrors({ identifier: 'Ingresa un correo o un teléfono de 10 dígitos.' });
      return;
    }

    setSubmitting(true);
    setErrors({});
    setFormError(null);
    try {
      await gateway.startPinRecovery(identifier.trim());
      setStep('confirm');
    } catch (error) {
      if (error instanceof AuthError) {
        if (Object.keys(error.fields).length > 0) setErrors(error.fields);
        setFormError(error.message);
      } else {
        setFormError('No fue posible iniciar la recuperación.');
      }
    } finally {
      setSubmitting(false);
    }
  }

  async function handleConfirm(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (submitting) return;

    const validation = validateRecoverPin({ identifier, code, pin, confirmPin, requiresCode });
    setErrors(validation);
    setFormError(null);
    if (Object.keys(validation).length > 0) return;

    setSubmitting(true);
    try {
      const account = await gateway.confirmPinRecovery({
        identifier: identifier.trim(),
        ...(requiresCode ? { code: code.trim() } : {}),
        pin,
      });
      onAuthenticated(account);
    } catch (error) {
      if (error instanceof AuthError) {
        if (Object.keys(error.fields).length > 0) setErrors(error.fields);
        setFormError(error.message);
      } else {
        setFormError('No fue posible actualizar tu PIN.');
      }
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <AuthLayout
      topLeft={
        <button
          type="button"
          className="flow-icon-btn"
          aria-label="Volver"
          disabled={submitting}
          onClick={requiresCode && step === 'confirm' ? () => setStep('request') : onGoToLogin}
        >
          ←
        </button>
      }
      topCenter={<span className="flow-topbar-title">Recuperar PIN</span>}
      footer={
        <>
          <button
            type="submit"
            form={formId}
            className="flow-cta-btn"
            disabled={submitting}
            aria-busy={submitting}
          >
            {requiresCode && step === 'request'
              ? submitting
                ? 'Enviando…'
                : 'Enviar código'
              : submitting
                ? 'Guardando PIN…'
                : 'Guardar nuevo PIN'}
          </button>
          <button
            type="button"
            className="flow-link-btn is-center"
            onClick={onGoToLogin}
            disabled={submitting}
          >
            Volver a iniciar sesión
          </button>
        </>
      }
    >
      <header className="flow-head">
        <h1>{requiresCode && step === 'request' ? '¿Cuál es tu correo o celular?' : 'Crea un PIN nuevo'}</h1>
        <p>
          {requiresCode && step === 'request'
            ? 'Te enviaremos un código de 6 dígitos para crear un PIN nuevo.'
            : 'Asigna un PIN de 6 dígitos nuevo para volver a entrar a tu cuenta.'}
        </p>
      </header>

      {requiresCode && step === 'request' ? (
        <form id={formId} className="flow-field-stack" onSubmit={handleStart} noValidate>
          <div className="flow-field">
            <label htmlFor={`${baseId}-id`}>Correo o celular registrado</label>
            <div className={`flow-input-box${errors.identifier ? ' is-error' : ''}`}>
              <input
                id={`${baseId}-id`}
                name="identifier"
                type="text"
                autoComplete="username"
                autoFocus
                placeholder="ana@correo.mx o 55 1234 5678"
                value={identifier}
                disabled={submitting}
                onChange={(event) => {
                  setIdentifier(event.target.value);
                  clearError('identifier');
                }}
              />
            </div>
            {errors.identifier && (
              <small role="alert" className="flow-error">
                {errors.identifier}
              </small>
            )}
          </div>
          {formError && (
            <p role="alert" className="flow-alert">
              {formError}
            </p>
          )}
        </form>
      ) : (
        <form id={formId} className="flow-field-stack" onSubmit={handleConfirm} noValidate>
          {requiresCode ? (
            <p className="flow-status" role="status">
              Si existe una cuenta con ese dato, enviamos un código de 6 dígitos a su correo.
            </p>
          ) : (
            <div className="flow-field">
              <label htmlFor={`${baseId}-id`}>Correo o celular de tu cuenta</label>
              <div className={`flow-input-box${errors.identifier ? ' is-error' : ''}`}>
                <input
                  id={`${baseId}-id`}
                  name="identifier"
                  type="text"
                  autoComplete="username"
                  placeholder="ana@correo.mx o 55 1234 5678"
                  value={identifier}
                  disabled={submitting}
                  onChange={(event) => {
                    setIdentifier(event.target.value);
                    clearError('identifier');
                  }}
                />
              </div>
              {errors.identifier && (
                <small role="alert" className="flow-error">
                  {errors.identifier}
                </small>
              )}
            </div>
          )}

          {requiresCode && (
            <div className="flow-field">
              <label>Código de 6 dígitos</label>
              <OtpInput
                idPrefix={baseId}
                value={code}
                disabled={submitting}
                hasError={Boolean(errors.code)}
                onChange={(next) => {
                  setCode(next);
                  clearError('code');
                }}
              />
              {errors.code && (
                <small role="alert" className="flow-error">
                  {errors.code}
                </small>
              )}
            </div>
          )}

          <div className="flow-field">
            <label htmlFor={`${baseId}-pin`}>PIN nuevo de 6 dígitos</label>
            <div className={`flow-input-box${errors.pin ? ' is-error' : ''}`}>
              <input
                id={`${baseId}-pin`}
                name="pin"
                className="is-pin"
                type={showPin ? 'text' : 'password'}
                inputMode="numeric"
                maxLength={PIN_LENGTH}
                autoComplete="new-password"
                placeholder="••••••"
                value={pin}
                disabled={submitting}
                onChange={(event) => {
                  setPin(event.target.value.replace(/\D/g, '').slice(0, PIN_LENGTH));
                  clearError('pin');
                  clearError('confirmPin');
                }}
              />
              <button
                type="button"
                className="flow-inline-toggle"
                onClick={() => setShowPin((prev) => !prev)}
                disabled={submitting}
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
            <label htmlFor={`${baseId}-pin2`}>Confirma tu PIN nuevo</label>
            <div className={`flow-input-box${errors.confirmPin ? ' is-error' : ''}`}>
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
                onClick={() => setShowConfirmPin((prev) => !prev)}
                disabled={submitting}
              >
                {showConfirmPin ? 'Ocultar' : 'Mostrar'}
              </button>
            </div>
            {errors.confirmPin && (
              <small role="alert" className="flow-error">
                {errors.confirmPin}
              </small>
            )}
          </div>

          {formError && (
            <p role="alert" className="flow-alert">
              {formError}
            </p>
          )}
        </form>
      )}
    </AuthLayout>
  );
}
