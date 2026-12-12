import type { UpdateOnboardingProfileRequest } from '@platform/contracts';
import type { DashboardGateway, PaymentsGateway } from './application/dashboard-gateway';
import { httpCustomersDirectory } from './infrastructure/http-clients-gateway';
import { httpDashboardGateway } from './infrastructure/http-dashboard-gateway';
import { httpPaymentsGateway } from './infrastructure/http-payments-gateway';
import { httpGroupsGateway, httpSchedulesGateway } from './infrastructure/http-groups-gateway';
import { DashboardWorkspace as Workspace } from './presentation/DashboardWorkspace';

/** Summary, charges, balances, and charge actions come from the dashboard routes. */
const gateway: DashboardGateway = httpDashboardGateway;

/** A charge, its reminder, and a replacement Pey attempt are born in the payments module. */
const payments: PaymentsGateway = httpPaymentsGateway;

interface DashboardWorkspaceProps {
  readonly contractorId: string;
  readonly preloadDemo?: boolean;
  /** Called when the backend does not know the contractor or rejects the session (401/403/404). */
  readonly onNotFound: () => void;
  readonly onSignOut: () => void;
  readonly onDeleteAccount?: () => Promise<void>;
  readonly onRetryBank?: () => Promise<void>;
  readonly onUpdateProfile?: (patch: UpdateOnboardingProfileRequest) => Promise<void>;
}

export function DashboardWorkspace({
  contractorId,
  preloadDemo = false,
  onNotFound,
  onSignOut,
  onDeleteAccount,
  onRetryBank,
  onUpdateProfile,
}: DashboardWorkspaceProps) {
  return (
    <Workspace
      gateway={gateway}
      payments={payments}
      customersDirectory={httpCustomersDirectory}
      groupsGateway={httpGroupsGateway}
      schedulesGateway={httpSchedulesGateway}
      preloadDemo={preloadDemo}
      contractorId={contractorId}
      onNotFound={onNotFound}
      onSignOut={onSignOut}
      onDeleteAccount={onDeleteAccount}
      onRetryBank={onRetryBank}
      onUpdateProfile={onUpdateProfile}
    />
  );
}
