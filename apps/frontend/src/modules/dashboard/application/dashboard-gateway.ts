import type {
  CancelChargeRequest,
  ChargesQuery,
  CustomersQuery,
  DashboardActivityDto,
  DashboardChargeDetailDto,
  DashboardChargeDto,
  DashboardChargesDto,
  DashboardCustomersDto,
  DashboardErrorCode,
  DashboardProfileDto,
  DashboardSummaryDto,
  DashboardTrendDto,
  ManualPaymentRequest,
  PaymentAttemptDto,
  PaymentMethodDto,
  PeriodQuery,
  PosterQrResponse,
  TrendQuery,
  UpdateDashboardChargeRequest,
  VendorClientDto,
} from '@platform/contracts';
import type {
  ClientGroup,
  ClientGroupInput,
  NewCustomerInput,
  ScheduledCharge,
  ScheduledChargeInput,
} from '../domain/dashboard';

/** Endpoints of the dashboard contract (/api/contractors/{contractorId}/dashboard/*). */
export interface DashboardGateway {
  profile(contractorId: string, signal?: AbortSignal): Promise<DashboardProfileDto>;
  summary(contractorId: string, query?: PeriodQuery, signal?: AbortSignal): Promise<DashboardSummaryDto>;
  trend(contractorId: string, query?: TrendQuery, signal?: AbortSignal): Promise<DashboardTrendDto>;
  charges(contractorId: string, query?: ChargesQuery, signal?: AbortSignal): Promise<DashboardChargesDto>;
  charge(contractorId: string, chargeId: string, signal?: AbortSignal): Promise<DashboardChargeDetailDto>;
  activity(contractorId: string, query?: ActivityQuery, signal?: AbortSignal): Promise<DashboardActivityDto>;
  customers(contractorId: string, query?: CustomersQuery, signal?: AbortSignal): Promise<DashboardCustomersDto>;
  updateCharge(contractorId: string, chargeId: string, body: UpdateDashboardChargeRequest): Promise<DashboardChargeDto>;
  recordManualPayment(contractorId: string, chargeId: string, body: ManualPaymentRequest): Promise<DashboardChargeDto>;
  cancelCharge(contractorId: string, chargeId: string, body: CancelChargeRequest): Promise<DashboardChargeDto>;
}

/** Page of GET .../dashboard/activity. The cursor is the previous page's nextCursor. */
export interface ActivityQuery {
  readonly limit?: number;
  readonly cursor?: string;
}

/** Customer creation, profile editing, and the clients API. */
export interface CustomersDirectoryGateway {
  list(contractorId: string, signal?: AbortSignal): Promise<VendorClientDto[]>;
  listArchived(contractorId: string, signal?: AbortSignal): Promise<VendorClientDto[]>;
  createCustomer(contractorId: string, input: NewCustomerInput): Promise<VendorClientDto>;
  updateCustomer(contractorId: string, customerId: string, input: NewCustomerInput): Promise<VendorClientDto>;
  archive(contractorId: string, customerId: string): Promise<VendorClientDto>;
  unarchive(contractorId: string, customerId: string): Promise<VendorClientDto>;
}

export interface GroupsGateway {
  list(contractorId: string, signal?: AbortSignal): Promise<ClientGroup[]>;
  create(contractorId: string, input: ClientGroupInput): Promise<ClientGroup>;
  update(contractorId: string, groupId: string, input: ClientGroupInput): Promise<ClientGroup>;
  remove(contractorId: string, groupId: string): Promise<void>;
}

export interface SchedulesGateway {
  list(contractorId: string, signal?: AbortSignal): Promise<ScheduledCharge[]>;
  create(contractorId: string, input: ScheduledChargeInput): Promise<ScheduledCharge>;
  update(contractorId: string, scheduleId: string, input: ScheduledChargeInput): Promise<ScheduledCharge>;
  pause(contractorId: string, scheduleId: string): Promise<ScheduledCharge>;
  resume(contractorId: string, scheduleId: string): Promise<ScheduledCharge>;
  run(contractorId: string, scheduleId: string): Promise<ScheduledCharge>;
  remove(contractorId: string, scheduleId: string): Promise<void>;
}

/**
 * Operations owned by the payments module: POST /api/payments, /remind, and /attempts.
 * The dashboard does not store these effects.
 */
export interface PaymentsGateway {
  findCharge(chargeId: string, signal?: AbortSignal): Promise<CreatedChargeResult>;
  createCharge(contractorId: string, input: NewChargeInput): Promise<CreatedChargeResult>;
  createPosterQr(contractorId: string, concept?: string): Promise<PosterQrResponse>;
  sendReminder(contractorId: string, chargeId: string): Promise<ReminderResult>;
  requestAttempt(contractorId: string, chargeId: string, method: PaymentMethodDto): Promise<CreatedChargeResult>;
}

export interface ReminderResult {
  readonly charge: DashboardChargeDto;
  readonly whatsappUrl: string;
}

export interface NewChargeInput {
  readonly customerId: string;
  readonly concept: string;
  readonly amountCents: number;
  readonly dueDate: string;
  readonly method: PaymentMethodDto;
  /** Name, phone and email of the client being charged. Optional for walk-in CODI_QR. */
  readonly clientName?: string;
  readonly clientPhone?: string;
  readonly clientEmail?: string;
}

export interface CreatedChargeResult {
  readonly charge: DashboardChargeDto;
  readonly method: PaymentMethodDto;
  readonly attempt?: PaymentAttemptDto;
  readonly paymentLinkUrl?: string;
  readonly codiQrString?: string;
  readonly codiQrImage?: string;
}

/** Error of a dashboard call. Branch on `code`, never on `message`. */
export class DashboardApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly code?: DashboardErrorCode,
    readonly fields: Record<string, string> = {},
  ) {
    super(message);
    this.name = 'DashboardApiError';
  }
}
