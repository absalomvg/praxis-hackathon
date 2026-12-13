import type { UpdateOnboardingProfileRequest } from '@platform/contracts';
import { OnboardingError } from './application/onboarding-gateway';
import { httpOnboardingGateway } from './infrastructure/http-onboarding-gateway';
import { OnboardingForm as Form } from './presentation/OnboardingForm';

export type { Onboarding, OnboardingInput } from './domain/onboarding';
export { OnboardingError };

export function updateOnboardingProfile(id: string, patch: UpdateOnboardingProfileRequest) {
  return httpOnboardingGateway.update(id, patch);
}

export function retryOnboardingBank(id: string) {
  return httpOnboardingGateway.retryBank(id);
}

export function OnboardingForm({
  accountEmail,
  emailVerified,
  onVerifyEmail,
  onSignOut,
  onCreated,
  onAlreadyOnboarded,
  onAuthInvalid,
}: {
  accountEmail?: string;
  emailVerified?: boolean;
  onVerifyEmail?: () => void;
  onSignOut?: () => void;
  onCreated?: (id: string) => void;
  onAlreadyOnboarded?: () => void;
  onAuthInvalid?: () => void;
}) {
  return (
    <Form
      gateway={httpOnboardingGateway}
      accountEmail={accountEmail}
      emailVerified={emailVerified}
      onVerifyEmail={onVerifyEmail}
      onSignOut={onSignOut}
      onCreated={onCreated}
      onAlreadyOnboarded={onAlreadyOnboarded}
      onAuthInvalid={onAuthInvalid}
    />
  );
}
