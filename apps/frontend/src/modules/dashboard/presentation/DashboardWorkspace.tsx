import { useCallback, useEffect, useRef, useState, type FormEvent } from 'react';
import type {
  ActivityItemDto,
  DashboardActivityDto,
  DashboardChargeDetailDto,
  DashboardChargeDto,
  DashboardChargesDto,
  DashboardCustomersDto,
  DashboardProfileDto,
  DashboardSummaryDto,
  DashboardTrendDto,
  VendorClientDto,
  ManualPaymentMethod,
  PaymentIntentDto,
  UpdateDashboardChargeRequest,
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
  MAX_TAGS,
  NOTE_MAX_LENGTH,
  TAG_MAX_LENGTH,
  chargesQueryFor,
  formatMxnCents,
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

function tagsFromInput(raw: string): string[] {
  const seen = new Set<string>();
  const tags: string[] = [];
  for (const part of raw.split(',')) {
    const tag = part.trim().toLowerCase();
    if (!tag || seen.has(tag)) continue;
    seen.add(tag);
    tags.push(tag);
  }
  return tags;
}
import { clientToProfile } from '../infrastructure/http-clients-gateway';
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
  readonly onDeleteAccount?: () => Promise<void>;
  readonly onRetryBank?: () => Promise<void>;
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
  onDeleteAccount,
  onRetryBank,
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
  const [trend, setTrend] = useState<DashboardTrendDto | null>(null);
  const [allCharges, setAllCharges] = useState<DashboardChargeDto[]>([]);
  const [charges, setCharges] = useState<DashboardChargesDto | null>(null);
  const [activity, setActivity] = useState<DashboardActivityDto | null>(null);
  const [activityLoadingMore, setActivityLoadingMore] = useState(false);
  const [historyChargeId, setHistoryChargeId] = useState<string | null>(null);
  const [historyDetail, setHistoryDetail] = useState<DashboardChargeDetailDto | null>(null);
  const [historyError, setHistoryError] = useState<string | null>(null);
  const [historyLoading, setHistoryLoading] = useState(false);
  const historyRequest = useRef(0);
  const [customers, setCustomers] = useState<DashboardCustomersDto | null>(null);
  const [archivedClients, setArchivedClients] = useState<VendorClientDto[]>([]);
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
      const [nextSummary, nextTrend, everyCharge, filtered, nextClients, nextArchived, nextCustomers, nextActivity, nextGroups, nextSchedules] = await Promise.all([
        gateway.summary(contractorId, {}, signal),
        gateway.trend(contractorId, {}, signal),
        gateway.charges(contractorId, {}, signal),
        gateway.charges(contractorId, chargesQueryFor(filter, search), signal),
        customersDirectory.list(contractorId, signal),
        customersDirectory.listArchived(contractorId, signal),
        gateway.customers(contractorId, {}, signal),
        gateway.activity(contractorId, { limit: 20 }, signal),
        groupsGateway.list(contractorId),
        schedulesGateway.list(contractorId),
      ]);
      if (signal.aborted) return;

      setProfile(nextProfile);
      setSummary(nextSummary);
      setTrend(nextTrend);
      setAllCharges(everyCharge.charges);
      setCharges(filtered);
      setActivity(nextActivity);
      setCustomers(nextCustomers);
      setArchivedClients(nextArchived);
      setCustomerDetails(Object.fromEntries(nextClients.map((client) => [client.clientId, clientToProfile(client)])));
      setGroups(nextGroups);
      setSchedules(nextSchedules);
      setLoadError(null);
      setSelectedCustomerId((current) => {
        if (!current) return nextCustomers.customers[0]?.customerId ?? '';
        if (nextCustomers.customers.some((row) => row.customerId === current)) return current;
        return '';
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

  // Poll /api/payments while a live charge is open. SETTLED comes from the ledger.
  // An expired attempt is only a signal: the screen asks for a new one when the user taps.
  useEffect(() => {
    if (!activeCharge || activeCharge.simulated) return;
    const chargeId = activeCharge.charge.chargeId;
    const snapshot = activeCharge.charge;
    const timer = window.setInterval(async () => {
      try {
        const res = await fetch('/api/payments', { headers: { Accept: 'application/json' } });
        if (!res.ok) return;
        const data = (await res.json()) as { payments?: PaymentIntentDto[] };
        const matched = data.payments?.find((item) => item.id === chargeId);
        if (!matched) return;
        if (matched.status === 'SETTLED') {
          const settled: DashboardChargeDto = {
            ...snapshot,
            status: 'paid',
            paidCents: snapshot.amountCents,
            paymentMethod: matched.paymentMethod ?? null,
            paidAt: matched.settledAt ?? new Date().toISOString(),
            version: matched.version,
          };
          setActiveCharge(null);
          setPaidCharge(settled);
          notify('¡Pago CoDi recibido y confirmado!');
          reload();
          return;
        }
        setActiveCharge((current) => {
          if (!current || current.charge.chargeId !== matched.id) return current;
          if (
            current.attempt?.status === matched.attempt?.status &&
            current.attempt?.expiresAt === matched.attempt?.expiresAt &&
            current.codiQrString === matched.codiQrString &&
            current.codiQrImage === matched.codiQrImage &&
            current.paymentLinkUrl === matched.paymentLinkUrl
          ) {
            return current;
          }
          return {
            ...current,
            method: matched.method,
            attempt: matched.attempt,
            paymentLinkUrl: matched.paymentLinkUrl,
            codiQrString: matched.codiQrString,
            codiQrImage: matched.codiQrImage,
          };
        });
      } catch {
        /* Ignore transient polling errors. */
      }
    }, 3500);
    return () => window.clearInterval(timer);
  }, [activeCharge, notify, reload]);

  const activeChargeRef = useRef(activeCharge);
  activeChargeRef.current = activeCharge;
  const activityRef = useRef(activity);
  activityRef.current = activity;

  useEffect(() => {
    let stopped = false;
    let fallback = 0;
    function showPayment(item: ActivityItemDto) {
      const current = activeChargeRef.current;
      if (current && current.charge.chargeId === item.chargeId) {
        const remainder = Math.max(current.charge.amountCents - current.charge.paidCents, 0);
        if (remainder > 0 && item.amountCents >= remainder) {
          setPaidCharge({
            ...current.charge,
            status: 'paid',
            paidCents: current.charge.amountCents,
            paidAt: item.occurredAt,
            paymentMethod: item.paymentMethod ?? current.charge.paymentMethod,
          });
          setActiveCharge(null);
          notify('¡Pago recibido y confirmado!');
          return;
        }
        notify('Abono recibido.');
        return;
      }
      notify('¡Pago recibido!');
    }
    function startFallback() {
      if (fallback || stopped) return;
      let known = activityRef.current?.items[0]?.id ?? '';
      fallback = window.setInterval(() => {
        void gateway.activity(contractorId, { limit: 20 }).then((page) => {
          if (stopped) return;
          const newest = page.items[0]?.id ?? '';
          const arrived = page.items.find((item) => item.type === 'payment_received' && item.id !== known);
          known = newest || known;
          if (!arrived) return;
          showPayment(arrived);
          reload();
        }).catch(() => {
          /* The list reload on the next successful poll still catches up. */
        });
      }, 15000);
    }
    if (typeof EventSource === 'undefined') {
      startFallback();
      return () => {
        stopped = true;
        window.clearInterval(fallback);
      };
    }
    const source = new EventSource(`/api/contractors/${encodeURIComponent(contractorId)}/dashboard/events`);
    function onActivity(message: Event) {
      let item: ActivityItemDto;
      try {
        item = JSON.parse(String((message as MessageEvent).data)) as ActivityItemDto;
      } catch {
        return;
      }
      if (item.type !== 'payment_received') return;
      showPayment(item);
      reload();
    }
    source.addEventListener('dashboard.activity', onActivity);
    source.onerror = () => {
      if (source.readyState === EventSource.CLOSED) startFallback();
    };
    return () => {
      stopped = true;
      source.close();
      window.clearInterval(fallback);
    };
  }, [contractorId, gateway, notify, reload]);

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

  async function handleSendReminder(charge: DashboardChargeDto) {
    const popup = window.open('about:blank', '_blank');
    setBusy(true);
    setModalErrors({});
    try {
      const reminder = await payments.sendReminder(contractorId, charge.chargeId);
      if (popup) {
        popup.opener = null;
        popup.location.href = reminder.whatsappUrl;
      }
      setModal(null);
      notify('Se abrió el borrador de WhatsApp.');
      reload();
    } catch (error) {
      popup?.close();
      handleModalError(error);
    } finally {
      setBusy(false);
    }
  }

  async function handleRequestAttempt() {
    if (!activeCharge) return;
    try {
      const next = await payments.requestAttempt(contractorId, activeCharge.charge.chargeId, activeCharge.method);
      setActiveCharge(next);
      notify('Nuevo código listo.');
      reload();
    } catch (error) {
      notify(error instanceof Error ? error.message : 'No fue posible generar un código nuevo.');
    }
  }

  function handleManualPayment(event: FormEvent<HTMLFormElement>, charge: DashboardChargeDto) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const method = String(data.get('method') ?? 'cash') as ManualPaymentMethod;
    const amountCents = pesosToCents(String(data.get('amount') ?? ''));
    const remainder = Math.max(charge.amountCents - charge.paidCents, 0);
    if (amountCents === null || amountCents < 1 || amountCents > remainder) {
      setModalErrors({ amountCents: 'Ingresa un abono entre $0.01 y el saldo pendiente.' });
      return;
    }
    const note = String(data.get('note') ?? '').trim().slice(0, NOTE_MAX_LENGTH);
    void runModalMutation(
      gateway.recordManualPayment(contractorId, charge.chargeId, {
        version: charge.version,
        method,
        amountCents,
        ...(note ? { note } : {}),
      }),
      amountCents < remainder ? 'Abono registrado.' : 'Pago registrado correctamente.',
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
    const body: UpdateDashboardChargeRequest = { version: charge.version };
    if (charge.editableFields.includes('concept')) body.concept = String(data.get('concept') ?? '').trim().slice(0, CONCEPT_MAX_LENGTH);
    if (charge.editableFields.includes('dueDate')) body.dueDate = String(data.get('dueDate') ?? '');
    if (charge.editableFields.includes('amountCents')) {
      const amountCents = pesosToCents(String(data.get('amount') ?? ''));
      if (amountCents === null || amountCents < charge.paidCents) {
        setModalErrors({ amountCents: 'Ingresa un monto válido.' });
        return;
      }
      body.amountCents = amountCents;
    }
    if (charge.editableFields.includes('note')) {
      body.note = String(data.get('note') ?? '').trim().slice(0, NOTE_MAX_LENGTH);
    }
    if (charge.editableFields.includes('tags')) {
      const tags = tagsFromInput(String(data.get('tags') ?? ''));
      if (tags.length > MAX_TAGS || tags.some((tag) => tag.length > TAG_MAX_LENGTH)) {
        setModalErrors({ tags: `Hasta ${MAX_TAGS} etiquetas de ${TAG_MAX_LENGTH} caracteres.` });
        return;
      }
      body.tags = tags;
    }
    if (
      body.concept === undefined &&
      body.dueDate === undefined &&
      body.amountCents === undefined &&
      body.note === undefined &&
      body.tags === undefined
    ) {
      setModalErrors({ form: 'Este cobro ya no se puede modificar.' });
      return;
    }
    void runModalMutation(gateway.updateCharge(contractorId, charge.chargeId, body), 'Cambios guardados.');
  }

  async function handleCreateCharge(input: NewChargeInput) {
    if (!input.customerId || input.customerId === 'walkin') {
      throw new Error('Elige un cliente guardado para generar el cobro.');
    }
    const result = await payments.createCharge(contractorId, input);
    setHighlightedChargeId(result.charge.chargeId);
    reload();
    return result;
  }

  async function handleOpenHistory(chargeId: string, toggle = false) {
    if (toggle && historyChargeId === chargeId && !historyLoading) {
      historyRequest.current += 1;
      setHistoryChargeId(null);
      setHistoryDetail(null);
      setHistoryError(null);
      return;
    }
    const ticket = historyRequest.current + 1;
    historyRequest.current = ticket;
    setHistoryChargeId(chargeId);
    setHistoryDetail(null);
    setHistoryError(null);
    setHistoryLoading(true);
    try {
      const detail = await gateway.charge(contractorId, chargeId);
      if (historyRequest.current !== ticket) return;
      setHistoryDetail(detail);
    } catch (error) {
      if (historyRequest.current !== ticket) return;
      setHistoryError(error instanceof Error ? error.message : 'No fue posible cargar el historial.');
    } finally {
      if (historyRequest.current === ticket) setHistoryLoading(false);
    }
  }

  async function handleLoadMoreActivity() {
    if (!activity?.nextCursor || activityLoadingMore) return;
    setActivityLoadingMore(true);
    try {
      const page = await gateway.activity(contractorId, { cursor: activity.nextCursor });
      setActivity((current) =>
        current ? { items: [...current.items, ...page.items], nextCursor: page.nextCursor } : page,
      );
    } catch (error) {
      notify(error instanceof Error ? error.message : 'No fue posible cargar más movimientos.');
    } finally {
      setActivityLoadingMore(false);
    }
  }

  async function handleArchiveCustomer(customerId: string) {
    await customersDirectory.archive(contractorId, customerId);
    notify('Cliente archivado.');
    reload();
  }

  async function handleUnarchiveCustomer(customerId: string) {
    await customersDirectory.unarchive(contractorId, customerId);
    notify('Cliente restaurado.');
    reload();
  }

  async function handleChargeGroup(group: ClientGroup, method: PaymentMethodDto) {
    const members = group.memberIds
      .map((id) => customerDetails[id])
      .filter((item): item is CustomerProfileRecord => Boolean(item));

    if (members.length === 0) {
      notify('Este grupo no tiene clientes activos.');
      return;
    }

    let createdCount = 0;
    let lastId: string | null = null;
    for (const member of members) {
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
    try {
      const updated = await schedulesGateway.run(contractorId, schedule.scheduleId);
      setSchedules((current) => current.map((item) => (item.scheduleId === updated.scheduleId ? updated : item)));
      notify(`Cobro programado "${schedule.title}" enviado correctamente.`);
      reload();
    } catch (error) {
      notify(error instanceof Error ? error.message : 'No fue posible generar los cobros.');
    }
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

  async function handleCreateGroup(input: ClientGroupInput) {
    const created = await groupsGateway.create(contractorId, input);
    setGroups(await groupsGateway.list(contractorId));
    notify(`Grupo creado: ${created.name}.`);
  }

  async function handleUpdateGroup(groupId: string, input: ClientGroupInput) {
    const updated = await groupsGateway.update(contractorId, groupId, input);
    setGroups(await groupsGateway.list(contractorId));
    notify(`Grupo actualizado: ${updated.name}.`);
  }

  async function handleDeleteGroup(groupId: string) {
    try {
      await groupsGateway.remove(contractorId, groupId);
      setGroups(await groupsGateway.list(contractorId));
      setSchedules(await schedulesGateway.list(contractorId));
      notify('Grupo eliminado.');
    } catch (error) {
      notify(error instanceof Error ? error.message : 'No fue posible eliminar el grupo.');
    }
  }

  async function handleCreateSchedule(input: ScheduledChargeInput) {
    const created = await schedulesGateway.create(contractorId, input);
    setSchedules(await schedulesGateway.list(contractorId));
    notify(`Cobro programado: ${created.title}.`);
  }

  async function handleToggleSchedule(scheduleId: string) {
    const current = schedules.find((item) => item.scheduleId === scheduleId);
    if (!current) return;
    try {
      const updated = current.active
        ? await schedulesGateway.pause(contractorId, scheduleId)
        : await schedulesGateway.resume(contractorId, scheduleId);
      setSchedules(await schedulesGateway.list(contractorId));
      notify(updated.active ? 'Programación activada.' : 'Programación pausada.');
    } catch (error) {
      notify(error instanceof Error ? error.message : 'No fue posible actualizar la programación.');
    }
  }

  async function handleDeleteSchedule(scheduleId: string) {
    try {
      await schedulesGateway.remove(contractorId, scheduleId);
      setSchedules(await schedulesGateway.list(contractorId));
      notify('Programación eliminada.');
    } catch (error) {
      notify(error instanceof Error ? error.message : 'No fue posible eliminar el cobro programado.');
    }
  }

  function handleSimulateActivePaid() {
    if (!activeCharge || !demo?.settleCharge) return;
    const settled = demo.settleCharge(contractorId, activeCharge.charge.chargeId, 'codi');
    if (!settled) return;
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
            onRequestAttempt={() => handleRequestAttempt()}
            onNotify={notify}
          />
        )}

        {screen === 'charge' && !paidCharge && !activeCharge && (
          <QuickChargeHome
            profile={profile}
            summary={summary}
            trend={trend}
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
            activityItems={activity?.items ?? []}
            activityNextCursor={activity?.nextCursor ?? null}
            activityLoadingMore={activityLoadingMore}
            onLoadMoreActivity={() => void handleLoadMoreActivity()}
            historyChargeId={historyChargeId}
            historyDetail={historyDetail}
            historyError={historyError}
            historyLoading={historyLoading}
            onOpenHistory={(chargeId, toggle) => void handleOpenHistory(chargeId, toggle)}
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
                archivedClients={archivedClients}
                summary={summary}
                customerDetails={customerDetails}
                initialOpenForm={openQuickClientForm}
                onCreateCustomer={handleCreateCustomer}
                onUpdateCustomer={handleUpdateCustomer}
                onArchiveCustomer={handleArchiveCustomer}
                onUnarchiveCustomer={handleUnarchiveCustomer}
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
            onDeleteAccount={onDeleteAccount}
            onRetryBank={
              onRetryBank
                ? async () => {
                    await onRetryBank();
                    notify('Se reintentó el registro de la CLABE.');
                    reload();
                  }
                : undefined
            }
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
