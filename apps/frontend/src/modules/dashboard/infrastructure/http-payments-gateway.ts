import type {
  ApiErrorResponse,
  ChargeStatus,
  CreatePaymentIntentRequest,
  PaymentIntentDto,
  PaymentStatusDto,
  PosterQrResponse,
} from '@platform/contracts';
import {
  DashboardApiError,
  type CreatedChargeResult,
  type NewChargeInput,
  type PaymentsGateway,
  type ReminderResult,
} from '../application/dashboard-gateway';
import { todayInMexico } from '../domain/dashboard';
import { apiFetch } from '../../../shared/api-client';

/** Dashboard screens use the stored words. /api/payments presents the same state with these labels. */
function storedStatus(status: PaymentStatusDto): ChargeStatus {
  switch (status) {
    case 'SETTLED':
      return 'paid';
    case 'CANCELLED':
      return 'cancelled';
    default:
      return 'pending';
  }
}

function toCharge(intent: PaymentIntentDto, customerId: string, dueDate: string): CreatedChargeResult['charge'] {
  const storedDueDate = intent.dueDate ?? dueDate;
  return {
    chargeId: intent.id,
    version: intent.version,
    customerId: intent.clientId ?? customerId,
    customerName: intent.clientName,
    concept: intent.concept,
    amountCents: intent.amountCents,
    paidCents: storedStatus(intent.status) === 'paid' ? intent.amountCents : 0,
    dueDate: storedDueDate,
    status: storedStatus(intent.status),
    overdue: storedStatus(intent.status) === 'pending' && storedDueDate !== '' && storedDueDate < todayInMexico(),
    createdAt: intent.createdAt,
    updatedAt: intent.updatedAt ?? intent.createdAt,
    paidAt: intent.settledAt ?? null,
    paymentMethod: intent.paymentMethod ?? null,
    cancelledAt: intent.cancelledAt ?? null,
    reminderCount: intent.reminderCount,
    note: null,
    tags: [],
    // The payment view does not carry edit rules. The dashboard charge supplies them after reload.
    editableFields: [],
  };
}

function toResult(intent: PaymentIntentDto, customerId: string, dueDate: string): CreatedChargeResult {
  return {
    charge: toCharge(intent, customerId, dueDate),
    method: intent.method,
    ...(intent.attempt ? { attempt: intent.attempt } : {}),
    ...(intent.paymentLinkUrl ? { paymentLinkUrl: intent.paymentLinkUrl } : {}),
    ...(intent.codiQrString ? { codiQrString: intent.codiQrString } : {}),
    ...(intent.codiQrImage ? { codiQrImage: intent.codiQrImage } : {}),
  };
}

async function readError(response: Response, fallback: string): Promise<DashboardApiError> {
  let error: ApiErrorResponse | undefined;
  try {
    error = await response.json();
  } catch {
    /* Non-JSON error body. */
  }
  const fieldMessage = error?.errors ? Object.values(error.errors).find((message) => message) : undefined;
  return new DashboardApiError(fieldMessage ?? error?.message ?? fallback, response.status, error?.code, error?.errors ?? {});
}

/** Posts the screen's amount and client to POST /api/payments. The bank id stays on the server. */
export const httpPaymentsGateway: PaymentsGateway = {
  async findCharge(chargeId, signal): Promise<CreatedChargeResult> {
    const response = await apiFetch(`/api/payments/${encodeURIComponent(chargeId)}`, {
      headers: { Accept: 'application/json' },
      signal,
    });
    if (!response.ok) throw await readError(response, 'No fue posible consultar el cobro.');
    const intent: PaymentIntentDto = await response.json();
    return toResult(intent, intent.clientId ?? '', intent.dueDate ?? '');
  },

  async createCharge(contractorId, input: NewChargeInput): Promise<CreatedChargeResult> {
    const body: CreatePaymentIntentRequest = {
      onboardingId: contractorId,
      clientId: input.customerId,
      clientName: input.clientName?.trim() ?? '',
      concept: input.concept,
      amountCents: input.amountCents,
      dueDate: input.dueDate,
      method: input.method,
    };
    const phone = input.clientPhone?.trim();
    const email = input.clientEmail?.trim();
    if (phone) body.clientPhone = phone;
    if (email) body.clientEmail = email;

    const response = await apiFetch('/api/payments', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify(body),
    });
    if (!response.ok) throw await readError(response, 'No fue posible crear el cobro.');
    const intent: PaymentIntentDto = await response.json();
    return toResult(intent, input.customerId, input.dueDate);
  },

  async createPosterQr(contractorId, concept): Promise<PosterQrResponse> {
    const response = await apiFetch('/api/payments/poster-qr', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify({
        vendorId: contractorId,
        ...(concept?.trim() ? { concept: concept.trim() } : {}),
      }),
    });
    if (!response.ok) {
      throw await readError(response, 'No fue posible generar el QR fijo para cartel.');
    }
    return (await response.json()) as PosterQrResponse;
  },

  async sendReminder(_contractorId, chargeId): Promise<ReminderResult> {
    const response = await apiFetch(`/api/payments/${encodeURIComponent(chargeId)}/remind`, {
      method: 'POST',
      headers: { Accept: 'application/json' },
    });
    if (!response.ok) throw await readError(response, 'No fue posible registrar el recordatorio.');
    const body = (await response.json()) as { payment: PaymentIntentDto; reminder: { message: string; whatsappUrl: string } };
    return {
      charge: toCharge(body.payment, body.payment.clientId ?? '', body.payment.dueDate ?? ''),
      whatsappUrl: body.reminder.whatsappUrl,
    };
  },

  async requestAttempt(_contractorId, chargeId, method): Promise<CreatedChargeResult> {
    const response = await apiFetch(`/api/payments/${encodeURIComponent(chargeId)}/attempts`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify({ method }),
    });
    if (!response.ok) throw await readError(response, 'No fue posible generar un código nuevo.');
    const intent: PaymentIntentDto = await response.json();
    return toResult(intent, intent.clientId ?? '', intent.dueDate ?? '');
  },
};
