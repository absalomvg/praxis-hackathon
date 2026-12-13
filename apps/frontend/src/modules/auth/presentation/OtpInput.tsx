import { useRef, type ClipboardEvent, type KeyboardEvent } from 'react';
import { PIN_LENGTH } from '../domain/auth';

interface OtpInputProps {
  readonly value: string;
  readonly onChange: (next: string) => void;
  readonly disabled?: boolean;
  readonly hasError?: boolean;
  readonly idPrefix: string;
}

export function OtpInput({ value, onChange, disabled, hasError, idPrefix }: OtpInputProps) {
  const refs = useRef<Array<HTMLInputElement | null>>([]);
  const digits = Array.from({ length: PIN_LENGTH }, (_, i) => value[i] ?? '');

  function setAt(index: number, char: string) {
    const clean = char.replace(/\D/g, '').slice(-1);
    const next = [...digits];
    next[index] = clean;
    onChange(next.join('').slice(0, PIN_LENGTH));
    if (clean && index < PIN_LENGTH - 1) {
      refs.current[index + 1]?.focus();
    }
  }

  function handleKeyDown(index: number, event: KeyboardEvent<HTMLInputElement>) {
    if (event.key === 'Backspace') {
      if (digits[index]) {
        const next = [...digits];
        next[index] = '';
        onChange(next.join(''));
      } else if (index > 0) {
        refs.current[index - 1]?.focus();
      }
    } else if (event.key === 'ArrowLeft' && index > 0) {
      refs.current[index - 1]?.focus();
    } else if (event.key === 'ArrowRight' && index < PIN_LENGTH - 1) {
      refs.current[index + 1]?.focus();
    }
  }

  function handlePaste(event: ClipboardEvent<HTMLInputElement>) {
    const pasted = event.clipboardData.getData('text').replace(/\D/g, '').slice(0, PIN_LENGTH);
    if (!pasted) return;
    event.preventDefault();
    onChange(pasted);
    const focusIdx = Math.min(pasted.length, PIN_LENGTH - 1);
    refs.current[focusIdx]?.focus();
  }

  return (
    <div className="flow-otp-row" role="group" aria-label="Código de 6 dígitos">
      {digits.map((digit, index) => (
        <input
          key={index}
          ref={(el) => {
            refs.current[index] = el;
          }}
          id={`${idPrefix}-otp-${index}`}
          className={`flow-otp-box${hasError ? ' is-error' : ''}`}
          type="text"
          inputMode="numeric"
          pattern="[0-9]*"
          maxLength={1}
          autoComplete={index === 0 ? 'one-time-code' : 'off'}
          aria-label={`Dígito ${index + 1} de ${PIN_LENGTH}`}
          aria-invalid={hasError ? 'true' : undefined}
          disabled={disabled}
          value={digit}
          onChange={(event) => setAt(index, event.target.value)}
          onKeyDown={(event) => handleKeyDown(index, event)}
          onPaste={handlePaste}
          onFocus={(event) => event.currentTarget.select()}
        />
      ))}
    </div>
  );
}
