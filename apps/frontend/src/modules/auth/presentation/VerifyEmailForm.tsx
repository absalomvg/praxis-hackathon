import { useEffect, useId, useRef, useState, type FormEvent } from 'react';
import { AuthError, type AuthGateway } from '../application/auth-gateway';
import { isValidPin, type Account, type AuthConfig } from '../domain/auth';
import { AuthLayout } from './AuthLayout';
import { OtpInput } from './OtpInput';

interface VerifyEmailFormProps {
  readonly gateway: AuthGateway;
  readonly account: Account;
  readonly config: AuthConfig;
  readonly onVerified: (account: Account) => void;
  readonly onContinueWithoutVerify?: () => void;
  readonly onSignOut: () => void;
}

export function VerifyEmailForm({
  gateway,
  account,
  config,
  onVerified,
  onContinueWithoutVerify,
  onSignOut,
}: VerifyEmailFormProps) {
  const [code, setCode] = useState('');
  const [codeError, setCodeError] = useState<string | null>(null);
  const [formError, setFormError] = useState<string | null>(null);
  const [cooldown, setCooldown] = useState(0);
  const [submitting, setSubmitting] = useState<'confirm' | 'resend' | null>(null);
  const [statusMessage, setStatusMessage] = useState<string | null>(null);

  const requestedInitial = useRef(false);
  const baseId = useId();
  const formId = `${baseId}-verify-form`;

  useEffect(() => {
    if (cooldown <= 0) return;
    const timer = window.setInterval(() => {
      setCooldown((prev) => (prev > 1 ? prev - 1 : 0));
    }, 1000);
    return () => window.clearInterval(timer);
  }, [cooldown]);

  useEffect(() => {
    if (requestedInitial.current || account.emailVerified) return;
    requestedInitial.current = true;
    gateway
      .sendEmailCode()
      .then(() => {
        setCooldown(60);
      })
      .catch((error: unknown) => {
        if (error instanceof AuthError && error.status === 429) {
          setCooldown(error.retryAfterSeconds ?? 60);
        }
      });
  }, [gateway, account.emailVerified]);

  async function handleConfirm(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (submitting) return;
    if (!isValidPin(code)) {
      setCodeError('Ingresa el código de 6 dígitos.');
      return;
    }

    setSubmitting('confirm');
    setCodeError(null);
    setFormError(null);
    try {
      const updated = await gateway.confirmEmail(code);
      onVerified(updated);
    } catch (error) {
      if (error instanceof AuthError) {
        setCodeError(error.fields.code ?? error.message);
      } else {
        setFormError('No fue posible verificar el código.');
      }
    } finally {
      setSubmitting(null);
    }
  }

  async function handleResend() {
    if (submitting || cooldown > 0) return;
    setSubmitting('resend');
    setFormError(null);
    setStatusMessage(null);
    try {
      await gateway.sendEmailCode();
      setCooldown(60);
      setStatusMessage('Enviamos un código nuevo a tu correo.');
    } catch (error) {
      if (error instanceof AuthError && error.status === 429) {
        setCooldown(error.retryAfterSeconds ?? 60);
        setFormError(error.message);
      } else {
        setFormError('No fue posible reenviar el código.');
      }
    } finally {
      setSubmitting(null);
    }
  }

  return (
    <AuthLayout
      topLeft={
        <button type="button" className="flow-icon-btn" aria-label="Cerrar sesión" onClick={onSignOut}>
          ←
        </button>
      }
      topCenter={<span className="flow-topbar-title">Verificación</span>}
      topRight={
        !config.emailVerificationRequired && onContinueWithoutVerify ? (
          <button type="button" className="flow-skip-btn" onClick={onContinueWithoutVerify}>
            Omitir
          </button>
        ) : undefined
      }
      footer={
        <>
          <button
            type="submit"
            form={formId}
            className="flow-cta-btn"
            disabled={submitting !== null || !isValidPin(code)}
            aria-busy={submitting === 'confirm'}
          >
            {submitting === 'confirm' ? 'Verificando…' : 'Confirmar código'}
          </button>
          <button
            type="button"
            className="flow-cta-secondary"
            disabled={submitting !== null || cooldown > 0}
            aria-busy={submitting === 'resend'}
            onClick={handleResend}
          >
            {cooldown > 0 ? `Reenviar código (${cooldown} s)` : 'Reenviar código'}
          </button>
        </>
      }
    >
      <header className="flow-head">
        <h1>Confirma tu correo</h1>
        <p>
          Escribe el código de 6 dígitos que enviamos a <strong>{account.email}</strong>. Vence en 15 minutos.
        </p>
      </header>

      <form id={formId} className="flow-field-stack" onSubmit={handleConfirm} noValidate>
        <OtpInput
          idPrefix={baseId}
          value={code}
          disabled={submitting !== null}
          hasError={Boolean(codeError)}
          onChange={(next) => {
            setCode(next);
            setCodeError(null);
            setFormError(null);
          }}
        />

        {codeError && (
          <small role="alert" className="flow-error">
            {codeError}
          </small>
        )}

        {statusMessage && (
          <p role="status" className="flow-status">
            {statusMessage}
          </p>
        )}

        {formError && (
          <p role="alert" className="flow-alert">
            {formError}
          </p>
        )}

        <div className="flow-trust-strip">
          <span aria-hidden="true">📩</span>
          <span>Si no ves el correo en unos segundos, revisa tu carpeta de correo no deseado (spam).</span>
        </div>
      </form>
    </AuthLayout>
  );
}
