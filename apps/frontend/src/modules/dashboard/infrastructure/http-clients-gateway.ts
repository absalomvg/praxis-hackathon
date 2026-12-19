import type { ApiErrorResponse, VendorClientDto } from '@platform/contracts';
import { DashboardApiError, type CustomersDirectoryGateway } from '../application/dashboard-gateway';
import { type CustomerProfileRecord, type NewCustomerInput } from '../domain/dashboard';
import { apiFetch } from '../../../shared/api-client';

function clientBody(input: NewCustomerInput) {
  return {
    entityType: input.entityType,
    name: input.name,
    phone: input.phone,
    email: input.email,
    ...(input.business?.legalName ? { legalName: input.business.legalName } : {}),
    ...(input.business?.tradeName ? { tradeName: input.business.tradeName } : {}),
    ...(input.business?.rfc ? { rfc: input.business.rfc } : {}),
    ...(input.business?.activity ? { activity: input.business.activity } : {}),
    ...(input.business?.taxRegime ? { taxRegime: input.business.taxRegime } : {}),
    ...(input.business?.fiscalAddress ? { fiscalAddress: input.business.fiscalAddress } : {}),
  };
}

async function readClient(response: Response): Promise<VendorClientDto> {
  if (!response.ok) throw await toError(response);
  return response.json() as Promise<VendorClientDto>;
}

async function toError(response: Response): Promise<DashboardApiError> {
  let error: ApiErrorResponse | undefined;
  try {
    error = await response.json();
  } catch {
    /* Non-JSON error body. */
  }
  const fieldMessage = error?.errors ? Object.values(error.errors).find((message) => message) : undefined;
  return new DashboardApiError(fieldMessage ?? error?.message ?? 'No fue posible guardar el cliente.', response.status, error?.code, error?.errors ?? {});
}

export function clientToProfile(client: VendorClientDto): CustomerProfileRecord {
  const business = businessOf(client);
  return {
    customerId: client.clientId,
    entityType: client.entityType,
    name: client.name,
    phone: client.phone,
    email: client.email,
    ...(business ? { business } : {}),
  };
}

function businessOf(client: VendorClientDto): CustomerProfileRecord['business'] {
  if (!client.legalName && !client.tradeName && !client.rfc && !client.activity && !client.taxRegime && !client.fiscalAddress) {
    return undefined;
  }
  return {
    legalName: client.legalName ?? '',
    ...(client.tradeName ? { tradeName: client.tradeName } : {}),
    ...(client.rfc ? { rfc: client.rfc } : {}),
    ...(client.activity ? { activity: client.activity } : {}),
    ...(client.taxRegime ? { taxRegime: client.taxRegime } : {}),
    ...(client.fiscalAddress ? { fiscalAddress: client.fiscalAddress } : {}),
  };
}

function clientsCollection(contractorId: string): string {
  return `/api/contractors/${encodeURIComponent(contractorId)}/clients`;
}

async function readClientList(response: Response): Promise<VendorClientDto[]> {
  if (!response.ok) throw await toError(response);
  return response.json() as Promise<VendorClientDto[]>;
}

/** Reads and writes /api/contractors/{contractorId}/clients. Archive lives on that module too. */
export const httpCustomersDirectory: CustomersDirectoryGateway = {
  async list(contractorId, signal) {
    const response = await apiFetch(clientsCollection(contractorId), {
      headers: { Accept: 'application/json' },
      signal,
    });
    return readClientList(response);
  },

  async listArchived(contractorId, signal) {
    const response = await apiFetch(`${clientsCollection(contractorId)}?status=archived`, {
      headers: { Accept: 'application/json' },
      signal,
    });
    return readClientList(response);
  },

  async createCustomer(contractorId, input) {
    const response = await apiFetch(clientsCollection(contractorId), {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify(clientBody(input)),
    });
    return readClient(response);
  },

  async updateCustomer(contractorId, customerId, input) {
    const response = await apiFetch(`${clientsCollection(contractorId)}/${encodeURIComponent(customerId)}`, {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify(clientBody(input)),
    });
    return readClient(response);
  },

  async archive(contractorId, customerId) {
    const response = await apiFetch(`${clientsCollection(contractorId)}/${encodeURIComponent(customerId)}/archive`, {
      method: 'POST',
      headers: { Accept: 'application/json' },
    });
    return readClient(response);
  },

  async unarchive(contractorId, customerId) {
    const response = await apiFetch(`${clientsCollection(contractorId)}/${encodeURIComponent(customerId)}/unarchive`, {
      method: 'POST',
      headers: { Accept: 'application/json' },
    });
    return readClient(response);
  },
};
