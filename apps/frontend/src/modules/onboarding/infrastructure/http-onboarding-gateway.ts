import type {
  ApiErrorResponse,
  CreateOnboardingRequest,
  OnboardingDto,
  UpdateOnboardingProfileRequest,
} from '@platform/contracts';
import { OnboardingError, type OnboardingGateway } from '../application/onboarding-gateway';
import { hasClientData, type Onboarding } from '../domain/onboarding';
import { apiFetch } from '../../../shared/api-client';

async function parseErrorResponse(response: Response, fallbackMessage: string): Promise<OnboardingError> {
  try {
    const error: ApiErrorResponse = await response.json();
    return new OnboardingError(error.message, error.errors ?? {}, response.status, error.code);
  } catch {
    return new OnboardingError(fallbackMessage, {}, response.status);
  }
}

function toDomain(data: OnboardingDto): Onboarding {
  return {
    id: data.id,
    name: data.name,
    profession: data.profession,
    businessName: data.businessName,
    businessActivity: data.businessActivity,
    rfc: data.rfc,
    taxRegime: data.taxRegime,
    clabe: data.clabe ?? '',
    clabeLast4: data.clabeLast4,
    codiStatus: data.codiStatus,
    bankReady: data.bankReady,
    ...(data.client ? { client: { ...data.client } } : {}),
  };
}

export const httpOnboardingGateway: OnboardingGateway = {
  async create(input) {
    const payload: CreateOnboardingRequest = {
      name: input.name,
      profession: input.profession,
      clabe: input.clabe,
      ...(input.businessName ? { businessName: input.businessName } : {}),
      ...(input.businessActivity ? { businessActivity: input.businessActivity } : {}),
      ...(input.rfc ? { rfc: input.rfc } : {}),
      ...(input.taxRegime ? { taxRegime: input.taxRegime } : {}),
      ...(input.client && hasClientData(input.client)
        ? {
            client: {
              name: input.client.name.trim(),
              phone: input.client.phone.trim(),
              ...(input.client.email?.trim() ? { email: input.client.email.trim() } : {}),
            },
          }
        : {}),
    };
    const response = await apiFetch('/api/onboarding', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify(payload),
    });
    if (!response.ok) {
      throw await parseErrorResponse(response, 'No fue posible guardar el registro. Inténtalo de nuevo.');
    }
    const data: OnboardingDto = await response.json();
    return toDomain(data);
  },

  async update(id, input: UpdateOnboardingProfileRequest) {
    const response = await apiFetch(`/api/onboarding/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify(input),
    });
    if (!response.ok) {
      throw await parseErrorResponse(response, 'No fue posible actualizar tu perfil. Inténtalo de nuevo.');
    }
    const data: OnboardingDto = await response.json();
    return toDomain(data);
  },

  async find(id, signal) {
    const trimmed = id.trim();
    if (!trimmed) {
      throw new OnboardingError('Ingresa un folio para consultar.');
    }
    const response = await apiFetch(`/api/onboarding/${encodeURIComponent(trimmed)}`, {
      headers: { Accept: 'application/json' },
      signal,
    });
    if (!response.ok) {
      throw await parseErrorResponse(response, 'No fue posible consultar el registro. Inténtalo de nuevo.');
    }
    const data: OnboardingDto = await response.json();
    return toDomain(data);
  },

  async retryBank(id) {
    const response = await apiFetch(`/api/onboarding/${encodeURIComponent(id)}/bank-account/retry`, {
      method: 'POST',
      headers: { Accept: 'application/json' },
    });
    if (!response.ok) {
      throw await parseErrorResponse(response, 'No fue posible registrar la cuenta bancaria.');
    }
    const data: OnboardingDto = await response.json();
    return toDomain(data);
  },
};
