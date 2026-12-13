import {
  BUSINESS_ACTIVITIES,
  OTHER_BUSINESS_ACTIVITY,
  RFC_PATTERN,
  isValidClabe,
  normalizeClabe,
} from '../../../shared/business';
import { MX_PHONE_DIGITS } from '../../../shared/phone';

export {
  BUSINESS_ACTIVITIES,
  OTHER_BUSINESS_ACTIVITY,
  RFC_PATTERN,
  isValidClabe,
  normalizeClabe,
} from '../../../shared/business';
export { MX_PHONE_DIGITS, formatMxPhone, mxPhoneDigits } from '../../../shared/phone';

export interface OnboardingClientInput {
  name: string;
  phone: string;
  email?: string;
}

export interface OnboardingInput {
  name: string;
  profession: string;
  client?: OnboardingClientInput;
  taxRegime?: string;
  businessName: string;
  businessActivity: string;
  rfc: string;
  clabe: string;
}

export interface Onboarding extends OnboardingInput {
  id: string;
  clabeLast4?: string;
  codiStatus?: string;
  bankReady?: boolean;
}

export type FieldErrors = Record<string, string>;

const MX_BANKS: Readonly<Record<string, string>> = {
  '002': 'Banamex',
  '012': 'BBVA',
  '014': 'Santander',
  '021': 'HSBC',
  '030': 'Bajío',
  '036': 'Inbursa',
  '044': 'Scotiabank',
  '058': 'Banregio',
  '072': 'Banorte',
  '127': 'Banco Azteca',
  '137': 'BanCoppel',
  '638': 'Nu México',
  '646': 'STP',
  '722': 'Mercado Pago',
};

export function detectMxBank(clabe: string): string | null {
  const digits = normalizeClabe(clabe);
  if (digits.length < 3) return null;
  return MX_BANKS[digits.slice(0, 3)] ?? null;
}

export function hasClientData(client?: OnboardingClientInput): boolean {
  if (!client) return false;
  return Boolean(client.name.trim() || client.phone.trim() || (client.email ?? '').trim());
}

export function validateOnboarding(input: OnboardingInput): FieldErrors {
  const errors: FieldErrors = {};
  const required = {
    name: input.name,
    profession: input.profession,
    clabe: input.clabe,
  };
  for (const [field, value] of Object.entries(required)) {
    if (!value.trim()) errors[field] = 'Este campo es obligatorio.';
    else if (value.length > 255) errors[field] = 'Usa un máximo de 255 caracteres.';
  }

  const optionalTexts = {
    businessName: input.businessName,
    businessActivity: input.businessActivity,
    taxRegime: input.taxRegime ?? '',
  };
  for (const [field, value] of Object.entries(optionalTexts)) {
    if (value.length > 255) errors[field] = 'Usa un máximo de 255 caracteres.';
  }

  if (input.rfc && !RFC_PATTERN.test(input.rfc)) {
    errors.rfc = 'Escribe un RFC de 12 o 13 caracteres con formato válido.';
  }
  if (input.clabe && !isValidClabe(input.clabe)) {
    errors.clabe = 'Escribe una CLABE válida de 18 dígitos.';
  }

  if (input.client && hasClientData(input.client)) {
    if (!input.client.name.trim()) {
      errors['client.name'] = 'Este campo es obligatorio.';
    } else if (input.client.name.length > 255) {
      errors['client.name'] = 'Usa un máximo de 255 caracteres.';
    }
    if (!input.client.phone.trim()) {
      errors['client.phone'] = 'Este campo es obligatorio.';
    } else if (!/^\d{10}$/.test(input.client.phone)) {
      errors['client.phone'] = `Escribe un teléfono de ${MX_PHONE_DIGITS} dígitos.`;
    }
    const email = (input.client.email ?? '').trim();
    if (email && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) {
      errors['client.email'] = 'Escribe un correo válido.';
    }
  }

  return errors;
}

export type OnboardingStepNumber = 1 | 2 | 3 | 4;

export const ONBOARDING_STEP_FIELDS: Record<OnboardingStepNumber, readonly string[]> = {
  1: ['name', 'profession'],
  2: ['clabe'],
  3: ['businessName', 'businessActivity', 'rfc', 'taxRegime'],
  4: ['client.name', 'client.phone', 'client.email'],
};

export function validateOnboardingStep(
  input: OnboardingInput,
  fields: readonly string[],
): FieldErrors {
  const allErrors = validateOnboarding(input);
  const scoped: FieldErrors = {};
  for (const field of fields) {
    if (allErrors[field]) {
      scoped[field] = allErrors[field];
    }
  }
  return scoped;
}

export function findFirstErrorStep(errors: FieldErrors): OnboardingStepNumber {
  const keys = Object.keys(errors);
  for (const step of [1, 2, 3, 4] as const) {
    if (ONBOARDING_STEP_FIELDS[step].some((field) => keys.includes(field))) {
      return step;
    }
  }
  return 1;
}
