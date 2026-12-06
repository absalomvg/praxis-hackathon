import type {
  CancelChargeRequest,
  ChargesQuery,
  CustomersQuery,
  DashboardChargeDto,
  DashboardChargesDto,
  DashboardCustomersDto,
  DashboardErrorCode,
  DashboardProfileDto,
  DashboardSummaryDto,
  ManualPaymentRequest,
  PaymentMethodDto,
  PeriodQuery,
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
  charges(contractorId: string, query?: ChargesQuery, signal?: AbortSignal): Promise<DashboardChargesDto>;
  customers(contractorId: string, query?: CustomersQuery, signal?: AbortSignal): Promise<DashboardCustomersDto>;
  updateCharge(contractorId: string, chargeId: string, body: UpdateDashboardChargeRequest): Promise<DashboardChargeDto>;
  recordManualPayment(contractorId: string, chargeId: string, body: ManualPaymentRequest): Promise<DashboardChargeDto>;
  cancelCharge(contractorId: string, chargeId: string, body: CancelChargeRequest): Promise<DashboardChargeDto>;
}

/** Customer creation, profile editing, and the clients API. */
export interface CustomersDirectoryGateway {
  list(contractorId: string, signal?: AbortSignal): Promise<VendorClientDto[]>;
  createCustomer(contractorId: string, input: NewCustomerInput): Promise<VendorClientDto>;
  updateCustomer(contractorId: string, customerId: string, input: NewCustomerInput): Promise<VendorClientDto>;
}

export interface GroupsGateway {
  list(contractorId: string): ClientGroup[];
  create(contractorId: string, input: ClientGroupInput): ClientGroup;
  update(contractorId: string, groupId: string, input: ClientGroupInput): ClientGroup;
  remove(contractorId: string, groupId: string): void;
}

export interface SchedulesGateway {
  list(contractorId: string): ScheduledCharge[];
  create(contractorId: string, input: ScheduledChargeInput): ScheduledCharge;
  toggleActive(contractorId: string, scheduleId: string): ScheduledCharge | null;
  markExecuted(contractorId: string, scheduleId: string): ScheduledCharge | null;
  remove(contractorId: string, scheduleId: string): void;
}

/**
 * Operations owned by the payments module (docs/workflow.md: POST /api/payments,
 * /remind and the pey webhook). Not part of the dashboard contract; the
 * prototype uses a local gateway until that module exposes them.
 */
export interface PaymentsGateway {
  createCharge(contractorId: string, input: NewChargeInput): Promise<CreatedChargeResult>;
  sendReminder(contractorId: string, chargeId: string): Promise<DashboardChargeDto>;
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
  readonly paymentLinkUrl?: string;
  readonly codiQrString?: string;
  readonly codiQrImage?: string;
  readonly simulated?: boolean;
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
