import { useCallback, useEffect, useState, type FormEvent } from 'react';
import type {
  DashboardChargeDto,
  DashboardChargesDto,
  DashboardCustomersDto,
  DashboardProfileDto,
  DashboardSummaryDto,
  ManualPaymentMethod,
  PaymentMethodDto,
  UpdateOnboardingProfileRequest,
} from '@platform/contracts';
import {
  DashboardApiError,
  type CreatedChargeResult,
  type CustomersDirectoryGateway,
  type DashboardGateway,
  type GroupsGateway,
  type NewChargeInput,
  type PaymentsGateway,
  type SchedulesGateway,
} from '../application/dashboard-gateway';
import {
  CONCEPT_MAX_LENGTH,
  NOTE_MAX_LENGTH,
  chargesQueryFor,
  formatMxnCents,
  parseTags,
  pesosToCents,
  todayInMexico,
  type ChargeFilter,
  type ClientGroup,
  type ClientGroupInput,
  type CustomerProfileRecord,
  type DashboardScreen,
  type NewCustomerInput,
  type ScheduledCharge,
  type ScheduledChargeInput,
} from '../domain/dashboard';
import { clientToProfile, clientToRow } from '../infrastructure/http-clients-gateway';
import { seedDemoGroupsAndSchedules } from '../infrastructure/local-groups-schedules-gateway';
import { ActiveChargeView } from './ActiveChargeView';
import { ChargeActionModal, type ActiveChargeModal } from './ChargeActionModal';
import { CustomersView } from './CustomersView';
import {
  BoltIcon,
  CalendarClockIcon,
  CheckIcon,
  ListIcon,
  UserIcon,
  UsersIcon,
} from './DashboardIcons';
import { GroupsView } from './GroupsView';
import { PaymentReceivedView } from './PaymentReceivedView';
import { PaymentsListView, type ChargeActionKind } from './PaymentsListView';
import { ProfileView, type DemoControls } from './ProfileView';
import { QuickChargeHome } from './QuickChargeHome';
import { ScheduledChargesView, type SchedulePrefill } from './ScheduledChargesView';
import './dashboard.css';

interface DashboardWorkspaceProps {
  readonly gateway: DashboardGateway;
  readonly payments: PaymentsGateway;
  readonly customersDirectory: CustomersDirectoryGateway;
  readonly groupsGateway: GroupsGateway;
  readonly schedulesGateway: SchedulesGateway;
  readonly contractorId: string;
  readonly demo?: DemoControls;
  readonly preloadDemo?: boolean;
  readonly onNotFound?: () => void;
  readonly onSignOut?: () => void;
  readonly onUpdateProfile?: (patch: UpdateOnboardingProfileRequest) => Promise<void>;
}

const NAV_TABS: readonly { readonly id: DashboardScreen; readonly label: string }[] = [
  { id: 'charge', label: 'Cobrar' },
  { id: 'charges', label: 'Pagos' },
  { id: 'clients', label: 'Clientes' },
  { id: 'scheduled', label: 'Programados' },
];

export function DashboardWorkspace({
  gateway,
  payments,
  customersDirectory,
  groupsGateway,
  schedulesGateway,
  contractorId,
  demo,
  preloadDemo = false,
  onNotFound,
  onSignOut,
  onUpdateProfile,
}: DashboardWorkspaceProps) {
  const [screen, setScreen] = useState<DashboardScreen>('charge');
  const [clientsSubTab, setClientsSubTab] = useState<'clients' | 'groups'>('clients');
  const [openQuickClientForm, setOpenQuickClientForm] = useState(false);
  const [schedulePrefill, setSchedulePrefill] = useState<SchedulePrefill | null>(null);

  const [activeCharge, setActiveCharge] = useState<CreatedChargeResult | null>(null);
  const [paidCharge, setPaidCharge] = useState<DashboardChargeDto | null>(null);

  const [filter, setFilter] = useState<ChargeFilter>('all');
  const [search, setSearch] = useState('');
  const [selectedCustomerId, setSelectedCustomerId] = useState('');

  const [profile, setProfile] = useState<DashboardProfileDto | null>(null);
  const [summary, setSummary] = useState<DashboardSummaryDto | null>(null);
  const [allCharges, setAllCharges] = useState<DashboardChargeDto[]>([]);
  const [charges, setCharges] = useState<DashboardChargesDto | null>(null);
  const [customers, setCustomers] = useState<DashboardCustomersDto | null>(null);
  const [customerDetails, setCustomerDetails] = useState<Record<string, CustomerProfileRecord>>({});
  const [groups, setGroups] = useState<ClientGroup[]>([]);
  const [schedules, setSchedules] = useState<ScheduledCharge[]>([]);

  const [loadError, setLoadError] = useState<string | null>(null);
  const [reloadKey, setReloadKey] = useState(0);

  const [modal, setModal] = useState<ActiveChargeModal | null>(null);
  const [modalErrors, setModalErrors] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);
  const [toast, setToast] = useState<string | null>(null);
  const [highlightedChargeId, setHighlightedChargeId] = useState<string | null>(null);

  const reload = useCallback(() => setReloadKey((key) => key + 1), []);

  const notify = useCallback((message: string) => {
    setToast(message);
    window.setTimeout(() => setToast((current) => (current === message ? null : current)), 3800);
  }, []);

  useEffect(() => {
    const controller = new AbortController();
    const { signal } = controller;

    async function loadWorkspace() {
      const nextProfile = await gateway.profile(contractorId, signal);
      const [nextSummary, everyCharge, filtered, nextClients] = await Promise.all([
        gateway.summary(contractorId, {}, signal),
        gateway.charges(contractorId, {}, signal),
        gateway.charges(contractorId, chargesQueryFor(filter, search), signal),
        customersDirectory.list(contractorId, signal),
      ]);
      if (signal.aborted) return;

      if (preloadDemo) {
        seedDemoGroupsAndSchedules(
          contractorId,
          nextClients.map((c) => c.clientId),
          nextClients[0]?.name,
        );
      }

      setProfile(nextProfile);
      setSummary(nextSummary);
      setAllCharges(everyCharge.charges);
      setCharges(filtered);
      setCustomers({
        customers: nextClients.map(clientToRow),
        counts: { all: nextClients.length, overdue: 0, pending: 0, upToDate: nextClients.length },
        nextCursor: null,
      });
      setCustomerDetails(Object.fromEntries(nextClients.map((client) => [client.clientId, clientToProfile(client)])));
      setGroups(groupsGateway.list(contractorId));
      setSchedules(schedulesGateway.list(contractorId));
      setLoadError(null);
      setSelectedCustomerId((current) => {
        if (current && nextClients.some((client) => client.clientId === current)) return current;
        return nextClients[0]?.clientId ?? '';
      });
    }

    loadWorkspace().catch((error: unknown) => {
      if (signal.aborted) return;
      if (
        error instanceof DashboardApiError &&
        (error.status === 401 || error.status === 403 || error.status === 404)
      ) {
        onNotFound?.();
        return;
      }
      setLoadError(error instanceof Error ? error.message : 'No fue posible cargar el espacio de cobros.');
    });

    return () => controller.abort();
  }, [gateway, customersDirectory, groupsGateway, schedulesGateway, contractorId, filter, search, reloadKey, preloadDemo, onNotFound]);

  // Poll /api/payments while a live (non-simulated) charge is open so real Pey webhooks update Screen 02 -> Screen 03.
  useEffect(() => {
    if (!activeCharge || activeCharge.simulated) return;
    const timer = window.setInterval(async () => {
      try {
        const res = await fetch('/api/payments', { headers: { Accept: 'application/json' } });
        if (!res.ok) return;
        const data = (await res.json()) as { payments?: { id: string; status: string; settledAt?: string }[] };
        const matched = data.payments?.find((item) => item.id === activeCharge.charge.chargeId);
        if (matched && matched.status === 'SETTLED') {
          const settled = demo?.settleCharge?.(contractorId, activeCharge.charge.chargeId, 'codi') ?? {
            ...activeCharge.charge,
            status: 'paid' as const,
            paymentMethod: 'codi' as const,
            paidAt: matched.settledAt ?? new Date().toISOString(),
          };
          setActiveCharge(null);
          setPaidCharge(settled);
          notify('¡Pago CoDi recibido y confirmado!');
          reload();
        }
      } catch {
        /* Ignore transient polling errors. */
      }
    }, 3500);
    return () => window.clearInterval(timer);
  }, [activeCharge, contractorId, demo, notify, reload]);

  function openActionModal(kind: ChargeActionKind, charge: DashboardChargeDto) {
    setModalErrors({});
    setModal({ kind, charge });
  }

  function handleModalError(error: unknown) {
    if (error instanceof DashboardApiError) {
      if (error.code === 'version_conflict') {
        reload();
        setModalErrors({ form: 'Este cobro cambió recientemente. Actualizamos el tablero; vuelve a abrirlo para guardar.' });
        return;
      }
      setModalErrors({ ...error.fields, ...(Object.keys(error.fields).length ? {} : { form: error.message }) });
      return;
    }
    setModalErrors({ form: 'No fue posible completar la acción.' });
  }

  async function runModalMutation(task: Promise<unknown>, successMessage: string) {
    setBusy(true);
    setModalErrors({});
    try {
      await task;
      setModal(null);
      notify(successMessage);
      reload();
    } catch (error) {
      handleModalError(error);
    } finally {
      setBusy(false);
    }
  }

  function handleSendReminder(charge: DashboardChargeDto, channel: 'WhatsApp' | 'Correo') {
    if (channel === 'WhatsApp') {
      const phone = customerDetails[charge.customerId]?.phone;
      const message = `Hola ${charge.customerName}, te recordamos tu cobro pendiente de ${formatMxnCents(charge.amountCents)} (${charge.concept}).`;
      const href = phone
        ? `https://wa.me/52${phone}?text=${encodeURIComponent(message)}`
        : `https://wa.me/?text=${encodeURIComponent(message)}`;
      window.open(href, '_blank', 'noopener,noreferrer');
    }
    void runModalMutation(payments.sendReminder(contractorId, charge.chargeId), `Recordatorio enviado por ${channel}.`);
  }

  function handleManualPayment(event: FormEvent<HTMLFormElement>, charge: DashboardChargeDto) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const method = String(data.get('method') ?? 'cash') as ManualPaymentMethod;
    const note = String(data.get('note') ?? '').trim();
    void runModalMutation(
      gateway.recordManualPayment(contractorId, charge.chargeId, {
        version: charge.version,
        method,
        ...(note ? { note } : {}),
      }),
      'Pago registrado correctamente.',
    );
  }

  function handleCancelCharge(event: FormEvent<HTMLFormElement>, charge: DashboardChargeDto) {
    event.preventDefault();
    const reason = String(new FormData(event.currentTarget).get('reason') ?? '').trim();
    void runModalMutation(
      gateway.cancelCharge(contractorId, charge.chargeId, {
        version: charge.version,
        ...(reason ? { reason } : {}),
      }),
      'Cobro cancelado.',
    );
  }

  function handleEditCharge(event: FormEvent<HTMLFormElement>, charge: DashboardChargeDto) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const body: { version: number; concept?: string; amountCents?: number; dueDate?: string; note?: string | null; tags?: string[] } = {
      version: charge.version,
      note: String(data.get('note') ?? '').trim().slice(0, NOTE_MAX_LENGTH) || null,
      tags: parseTags(String(data.get('tags') ?? '')),
    };
    if (charge.editableFields.includes('concept')) body.concept = String(data.get('concept') ?? '').trim().slice(0, CONCEPT_MAX_LENGTH);
    if (charge.editableFields.includes('dueDate')) body.dueDate = String(data.get('dueDate') ?? '');
    if (charge.editableFields.includes('amountCents')) {
      const amountCents = pesosToCents(String(data.get('amount') ?? ''));
      if (amountCents === null) {
        setModalErrors({ amountCents: 'Ingresa un monto válido.' });
        return;
      }
      body.amountCents = amountCents;
    }
    void runModalMutation(gateway.updateCharge(contractorId, charge.chargeId, body), 'Cambios guardados.');
  }

  async function handleCreateCharge(input: NewChargeInput) {
    const result = await payments.createCharge(contractorId, input);
    setHighlightedChargeId(result.charge.chargeId);
    reload();
    return result;
  }

  async function handleChargeGroup(group: ClientGroup, method: PaymentMethodDto) {
    const members = group.memberIds
      .map((id) => customerDetails[id])
      .filter((item): item is CustomerProfileRecord => Boolean(item));

    const targets =
      members.length > 0
        ? members
        : Object.values(customerDetails).slice(0, Math.max(1, group.memberIds.length));

    if (targets.length === 0) {
      notify('Agrega al menos un cliente al grupo para generar cobros.');
      return;
    }

    let createdCount = 0;
    let lastId: string | null = null;
    for (const member of targets) {
      const res = await payments.createCharge(contractorId, {
        customerId: member.customerId,
        clientName: member.name,
        clientPhone: member.phone,
        clientEmail: member.email,
        concept: group.defaultConcept,
        amountCents: group.unitAmountCents,
        dueDate: todayInMexico(),
        method,
      });
      createdCount += 1;
      lastId = res.charge.chargeId;
    }
    setHighlightedChargeId(lastId);
    setFilter('pending');
    setScreen('charges');
    notify(`Se generaron ${createdCount} cobros para el grupo "${group.name}".`);
    reload();
  }

  async function handleRunScheduleNow(schedule: ScheduledCharge) {
    const method: PaymentMethodDto = schedule.channel === 'CODI_PUSH' ? 'CODI_PUSH' : 'PAYMENT_LINK';
    if (schedule.targetType === 'group') {
      const group = groups.find((g) => g.groupId === schedule.targetId);
      if (group) {
        await handleChargeGroup(
          { ...group, defaultConcept: schedule.concept, unitAmountCents: schedule.unitAmountCents },
          method,
        );
      } else {
        await handleCreateCharge({
          customerId: 'walkin',
          clientName: schedule.targetName,
          concept: schedule.concept,
          amountCents: schedule.totalAmountCents,
          dueDate: todayInMexico(),
          method,
        });
      }
    } else {
      const detail = customerDetails[schedule.targetId];
      await handleCreateCharge({
        customerId: detail?.customerId ?? 'walkin',
        clientName: detail?.name ?? schedule.targetName,
        clientPhone: detail?.phone,
        clientEmail: detail?.email,
        concept: schedule.concept,
        amountCents: schedule.unitAmountCents,
        dueDate: todayInMexico(),
        method,
      });
    }
    schedulesGateway.markExecuted(contractorId, schedule.scheduleId);
    setSchedules(schedulesGateway.list(contractorId));
    notify(`Cobro programado "${schedule.title}" enviado correctamente.`);
    reload();
  }

  async function handleCreateCustomer(input: NewCustomerInput) {
    const created = await customersDirectory.createCustomer(contractorId, input);
    setSelectedCustomerId(created.clientId);
    setOpenQuickClientForm(false);
    notify(`Cliente registrado: ${created.name}.`);
    reload();
    return created;
  }

  async function handleUpdateCustomer(customerId: string, input: NewCustomerInput) {
    const updated = await customersDirectory.updateCustomer(contractorId, customerId, input);
    notify(`Cliente actualizado: ${updated.name}.`);
    reload();
    return updated;
  }

  function handleCreateGroup(input: ClientGroupInput) {
    const created = groupsGateway.create(contractorId, input);
    setGroups(groupsGateway.list(contractorId));
    notify(`Grupo creado: ${created.name}.`);
  }

  function handleUpdateGroup(groupId: string, input: ClientGroupInput) {
    const updated = groupsGateway.update(contractorId, groupId, input);
    setGroups(groupsGateway.list(contractorId));
    notify(`Grupo actualizado: ${updated.name}.`);
  }

  function handleDeleteGroup(groupId: string) {
    groupsGateway.remove(contractorId, groupId);
    setGroups(groupsGateway.list(contractorId));
    notify('Grupo eliminado.');
  }

  function handleCreateSchedule(input: ScheduledChargeInput) {
    const created = schedulesGateway.create(contractorId, input);
    setSchedules(schedulesGateway.list(contractorId));
    notify(`Cobro programado: ${created.title}.`);
  }

  function handleToggleSchedule(scheduleId: string) {
    const updated = schedulesGateway.toggleActive(contractorId, scheduleId);
    setSchedules(schedulesGateway.list(contractorId));
    if (updated) {
      notify(updated.active ? 'Programación activada.' : 'Programación pausada.');
    }
  }

  function handleDeleteSchedule(scheduleId: string) {
    schedulesGateway.remove(contractorId, scheduleId);
    setSchedules(schedulesGateway.list(contractorId));
    notify('Programación eliminada.');
  }

  function handleSimulateActivePaid() {
    if (!activeCharge) return;
    const settled = demo?.settleCharge?.(contractorId, activeCharge.charge.chargeId, 'codi') ?? {
      ...activeCharge.charge,
      status: 'paid' as const,
      paymentMethod: 'codi' as const,
      paidAt: new Date().toISOString(),
    };
    setActiveCharge(null);
    setPaidCharge(settled);
    notify('¡Pago CoDi recibido al instante!');
    reload();
  }

  async function handleCancelActiveCharge() {
    if (!activeCharge) return;
    try {
      await gateway.cancelCharge(contractorId, activeCharge.charge.chargeId, {
        version: activeCharge.charge.version,
        reason: 'Cancelado desde terminal de cobro',
      });
    } catch {
      /* Ignore if already removed. */
    }
    setActiveCharge(null);
    notify('Cobro cancelado.');
    reload();
  }

  if (loadError) {
    return (
      <section className="db-shell db-body">
        <p role="alert" className="db-error-banner">
          {loadError}
        </p>
        <button type="button" className="db-btn-primary" onClick={reload}>
          Reintentar
        </button>
      </section>
    );
  }

  if (!profile || !summary || !charges || !customers) {
    return (
      <section className="db-shell db-body" aria-busy="true">
        <p className="db-muted">Cargando tu terminal de cobros…</p>
      </section>
    );
  }

  const clabeLabel = profile.business.clabeLast4 ? `•••• ${profile.business.clabeLast4}` : 'CLABE pendiente';
  const codiReady = profile.business.codiStatus === 'ACTIVE';
  const displayBrandName = profile.business.name.trim() || profile.name;
  const filterCounts: Record<ChargeFilter, number> = {
    all: allCharges.length,
    pending: allCharges.filter((charge) => charge.status === 'pending').length,
    overdue: allCharges.filter((charge) => charge.overdue).length,
    paid: allCharges.filter((charge) => charge.status === 'paid').length,
    cancelled: allCharges.filter((charge) => charge.status === 'cancelled').length,
  };

  function renderNavIcon(id: DashboardScreen) {
    if (id === 'charge') return <BoltIcon />;
    if (id === 'charges') return <ListIcon />;
    if (id === 'clients') return <UsersIcon />;
    return <CalendarClockIcon />;
  }

  function navigateTo(next: DashboardScreen) {
    setScreen(next);
    if (next !== 'charge') {
      setActiveCharge(null);
      setPaidCharge(null);
    }
  }

  const activeChargePhone = activeCharge ? customerDetails[activeCharge.charge.customerId]?.phone : undefined;
  const paidChargePhone = paidCharge ? customerDetails[paidCharge.customerId]?.phone : undefined;

  return (
    <section className="db-shell v2-shell" aria-labelledby="db-business-title">
      <h1 className="db-sr-only">Praxis — {displayBrandName}</h1>

      <header className="db-header v2-header">
        <div className="db-brand">
          <div className="db-avatar" aria-hidden="true">
            {displayBrandName.charAt(0).toUpperCase()}
          </div>
          <div className="db-brand-copy">
            <div className="db-brand-title-row">
              <strong id="db-business-title" className="db-brand-name">
                {displayBrandName}
              </strong>
              <span className="db-clabe-pill">
                {clabeLabel}
                {codiReady ? ' · CoDi Activa' : ''}
              </span>
            </div>
            <p className="db-brand-sub">
              {profile.name} · {profile.profession}
            </p>
          </div>
        </div>

        {/* Unified Desktop Navigation (no duplicate + Cobrar button!) */}
        <nav className="v2-desktop-inline-nav" aria-label="Secciones principales">
          {NAV_TABS.map((tab) => (
            <button
              key={tab.id}
              type="button"
              className={`v2-nav-pill${tab.id === 'charge' ? ' is-home' : ''}`}
              aria-current={screen === tab.id ? 'page' : undefined}
              onClick={() => navigateTo(tab.id)}
            >
              {renderNavIcon(tab.id)}
              <span>{tab.label}</span>
            </button>
          ))}
        </nav>

        <div className="db-header-actions">
          <button
            type="button"
            className="db-btn-secondary v2-profile-btn"
            aria-label="Abrir perfil del negocio"
            aria-current={screen === 'profile' ? 'page' : undefined}
            onClick={() => navigateTo('profile')}
          >
            <UserIcon />
            <span>Perfil</span>
          </button>
        </div>
      </header>

      {toast && (
        <div role="status" className="db-toast">
          <CheckIcon />
          <span>{toast}</span>
        </div>
      )}

      <div className="db-body v2-body">
        {screen === 'charge' && paidCharge && (
          <PaymentReceivedView
            profile={profile}
            clabeLabel={clabeLabel}
            charge={paidCharge}
            customerPhone={paidChargePhone}
            onNewCharge={() => {
              setPaidCharge(null);
              setActiveCharge(null);
            }}
            onViewHistory={() => {
              setPaidCharge(null);
              setFilter('paid');
              setScreen('charges');
            }}
          />
        )}

        {screen === 'charge' && !paidCharge && activeCharge && (
          <ActiveChargeView
            profile={profile}
            clabeLabel={clabeLabel}
            activeCharge={activeCharge}
            customerPhone={activeChargePhone}
            onBack={() => setActiveCharge(null)}
            onSimulatePaid={demo ? handleSimulateActivePaid : undefined}
            onCancelCharge={() => void handleCancelActiveCharge()}
            onNotify={notify}
          />
        )}

        {screen === 'charge' && !paidCharge && !activeCharge && (
          <QuickChargeHome
            profile={profile}
            summary={summary}
            recentCharges={allCharges}
            customers={customers.customers}
            customerDetails={customerDetails}
            groups={groups}
            schedules={schedules}
            selectedCustomerId={selectedCustomerId}
            clabeLabel={clabeLabel}
            onSelectCustomer={setSelectedCustomerId}
            onCreateCharge={handleCreateCharge}
            onChargeGroup={handleChargeGroup}
            onChargeCreated={(result) => setActiveCharge(result)}
            onOpenGroups={() => {
              setClientsSubTab('groups');
              setScreen('clients');
            }}
            onOpenScheduleNew={(prefill) => {
              setSchedulePrefill(prefill ?? null);
              setScreen('scheduled');
            }}
            onOpenCharges={(nextFilter = 'all') => {
              setFilter(nextFilter);
              setScreen('charges');
            }}
            onOpenQuickAddClient={() => {
              setClientsSubTab('clients');
              setOpenQuickClientForm(true);
              setScreen('clients');
            }}
          />
        )}

        {screen === 'charges' && (
          <PaymentsListView
            charges={charges}
            filter={filter}
            filterCounts={filterCounts}
            search={search}
            onFilterChange={setFilter}
            onSearchChange={setSearch}
            onOpenAction={openActionModal}
            onCreatePayment={() => navigateTo('charge')}
            highlightedChargeId={highlightedChargeId}
          />
        )}

        {screen === 'clients' && (
          <div className="db-stack">
            <div className="v2-subtab-bar" role="tablist" aria-label="Clientes y grupos">
              <button
                type="button"
                role="tab"
                className="v2-subtab-btn"
                aria-selected={clientsSubTab === 'clients'}
                onClick={() => setClientsSubTab('clients')}
              >
                <UserIcon />
                <span>Clientes ({customers.customers.length})</span>
              </button>
              <button
                type="button"
                role="tab"
                className="v2-subtab-btn"
                aria-selected={clientsSubTab === 'groups'}
                onClick={() => setClientsSubTab('groups')}
              >
                <UsersIcon />
                <span>Grupos ({groups.length})</span>
              </button>
            </div>

            {clientsSubTab === 'clients' ? (
              <CustomersView
                key={openQuickClientForm ? 'quick-open' : 'default'}
                customersData={customers}
                summary={summary}
                customerDetails={customerDetails}
                initialOpenForm={openQuickClientForm}
                onCreateCustomer={handleCreateCustomer}
                onUpdateCustomer={handleUpdateCustomer}
                onChargeCustomer={(customerId) => {
                  setSelectedCustomerId(customerId);
                  setOpenQuickClientForm(false);
                  navigateTo('charge');
                }}
                onViewCustomerCharges={(customerName) => {
                  setSearch(customerName);
                  setFilter('all');
                  setScreen('charges');
                }}
              />
            ) : (
              <GroupsView
                groups={groups}
                customers={customers.customers}
                customerDetails={customerDetails}
                onCreateGroup={handleCreateGroup}
                onUpdateGroup={handleUpdateGroup}
                onDeleteGroup={handleDeleteGroup}
                onChargeGroup={handleChargeGroup}
                onScheduleGroup={(group) => {
                  setSchedulePrefill({
                    groupId: group.groupId,
                    concept: group.defaultConcept,
                    amountPesos: String(group.unitAmountCents / 100),
                  });
                  setScreen('scheduled');
                }}
              />
            )}
          </div>
        )}

        {screen === 'scheduled' && (
          <ScheduledChargesView
            key={schedulePrefill ? `${schedulePrefill.groupId ?? ''}-${schedulePrefill.customerId ?? ''}` : 'sch'}
            schedules={schedules}
            customers={customers.customers}
            customerDetails={customerDetails}
            groups={groups}
            prefill={schedulePrefill}
            onClearPrefill={() => setSchedulePrefill(null)}
            onCreateSchedule={handleCreateSchedule}
            onToggleSchedule={handleToggleSchedule}
            onRunNow={handleRunScheduleNow}
            onDeleteSchedule={handleDeleteSchedule}
          />
        )}

        {screen === 'profile' && (
          <ProfileView
            profile={profile}
            clabeLabel={clabeLabel}
            demo={demo}
            onUpdateProfile={
              onUpdateProfile
                ? async (patch) => {
                    await onUpdateProfile(patch);
                    notify('Perfil actualizado correctamente.');
                    reload();
                  }
                : undefined
            }
            onSimulatePayment={() => {
              const chargeId = demo?.simulateProviderPayment(contractorId);
              notify(chargeId ? `Pago CoDi confirmado: ${chargeId}.` : 'No hay cobros pendientes por simular.');
              reload();
            }}
            onSimulateConflict={() => {
              const target = allCharges.find((charge) => charge.status === 'pending');
              if (!demo || !target) {
                notify('Necesitas al menos un cobro pendiente para simular edición concurrente.');
                return;
              }
              demo.simulateConcurrentEdit(target.chargeId, contractorId);
              notify(`Otro dispositivo editó "${target.concept}". Tu próximo cambio pedirá recargar.`);
            }}
            onResetDemo={() => {
              demo?.reset(contractorId);
              setFilter('all');
              setSearch('');
              setHighlightedChargeId(null);
              notify('Datos locales vaciados.');
              reload();
            }}
            onLoadDemo={() => {
              demo?.loadDemoData(contractorId);
              setFilter('all');
              setSearch('');
              notify('Se cargaron 5 cobros de prueba.');
              reload();
            }}
            onSignOut={onSignOut}
          />
        )}
      </div>

      {/* Fixed Mobile Bottom Navigation (4 clean tabs) */}
      <nav className="db-bottom-nav v2-bottom-nav" aria-label="Navegación móvil">
        {NAV_TABS.map((tab) => (
          <button
            key={tab.id}
            type="button"
            className={`db-bottom-btn${tab.id === 'charge' ? ' is-home' : ''}`}
            aria-current={screen === tab.id ? 'page' : undefined}
            onClick={() => navigateTo(tab.id)}
          >
            {renderNavIcon(tab.id)}
            <span>{tab.label}</span>
          </button>
        ))}
      </nav>

      <ChargeActionModal
        modal={modal}
        modalErrors={modalErrors}
        busy={busy}
        onClose={() => setModal(null)}
        onSendReminder={handleSendReminder}
        onManualPayment={handleManualPayment}
        onCancelCharge={handleCancelCharge}
        onEditCharge={handleEditCharge}
      />
    </section>
  );
}
