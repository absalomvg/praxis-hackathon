import type { UpdateOnboardingProfileRequest } from '@platform/contracts';
import {
  DashboardApiError,
  type CreatedChargeResult,
  type DashboardGateway,
  type NewChargeInput,
  type PaymentsGateway,
} from './application/dashboard-gateway';
import { httpCustomersDirectory } from './infrastructure/http-clients-gateway';
import { httpDashboardGateway } from './infrastructure/http-dashboard-gateway';
import { httpPaymentsGateway } from './infrastructure/http-payments-gateway';
import { localGroupsGateway, localSchedulesGateway } from './infrastructure/local-groups-schedules-gateway';
import { createMockDashboard } from './infrastructure/mock-dashboard-gateway';
import { DashboardWorkspace as Workspace } from './presentation/DashboardWorkspace';

const mock = createMockDashboard();

/**
 * Profile and clients talk to the real API.
 * Charge creation tries POST /api/payments first when a registered client is selected,
 * records the created charge into the local ledger, and falls back smoothly to the
 * local demo generator when Pey is not configured in local dev or for walk-in QR charges.
 */
const gateway: DashboardGateway = { ...mock, profile: httpDashboardGateway.profile };

const payments: PaymentsGateway = {
  ...mock,
  async createCharge(contractorId: string, input: NewChargeInput): Promise<CreatedChargeResult> {
    const isWalkIn = !input.customerId || input.customerId === 'walkin';
    if (!isWalkIn) {
      try {
        const created = await httpPaymentsGateway.createCharge(contractorId, input);
        mock.recordCreatedCharge(contractorId, created);
        return created;
      } catch (error) {
        const canFallbackToDemo =
          error instanceof DashboardApiError &&
          (error.status === 502 || error.status === 422);
        if (!canFallbackToDemo) {
          throw error;
        }
      }
    }
    return mock.createCharge(contractorId, input);
  },
};

interface DashboardWorkspaceProps {
  readonly contractorId: string;
  readonly preloadDemo?: boolean;
  /** Called when the backend does not know the contractor or rejects the session (401/403/404). */
  readonly onNotFound: () => void;
  readonly onSignOut: () => void;
  readonly onUpdateProfile?: (patch: UpdateOnboardingProfileRequest) => Promise<void>;
}

export function DashboardWorkspace({
  contractorId,
  preloadDemo = false,
  onNotFound,
  onSignOut,
  onUpdateProfile,
}: DashboardWorkspaceProps) {
  if (preloadDemo) {
    mock.preloadDemoData(contractorId);
  }
  return (
    <Workspace
      gateway={gateway}
      payments={payments}
      customersDirectory={httpCustomersDirectory}
      groupsGateway={localGroupsGateway}
      schedulesGateway={localSchedulesGateway}
      demo={mock}
      preloadDemo={preloadDemo}
      contractorId={contractorId}
      onNotFound={onNotFound}
      onSignOut={onSignOut}
      onUpdateProfile={onUpdateProfile}
    />
  );
}
