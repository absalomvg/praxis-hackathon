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
  VendorClientDto,
  ManualPaymentMethod,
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
  ArrowsSwapIcon,
  CalendarClockIcon,
  CheckIcon,
  HomeIcon,
  LogoutIcon,
  PrinterIcon,
  UserIcon,
  UsersIcon,
  XIcon,
} from './DashboardIcons';
import { GroupsView } from './GroupsView';
import { PaymentReceivedView } from './PaymentReceivedView';
import { PaymentsListView, type ChargeActionKind } from './PaymentsListView';
import { PosterQrView } from './PosterQrView';
import { ProfileView } from './ProfileView';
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
  readonly onNotFound?: () => void;
  readonly onSignOut?: () => void;
  readonly onDeleteAccount?: () => Promise<void>;
  readonly onRetryBank?: () => Promise<void>;
  readonly onUpdateProfile?: (patch: UpdateOnboardingProfileRequest) => Promise<void>;
}

const MOBILE_NAV_TABS: readonly { readonly id: DashboardScreen; readonly label: string }[] = [
  { id: 'charge', label: 'Inicio' },
  { id: 'charges', label: 'Movimientos' },
  { id: 'clients', label: 'Clientes' },
];

const DESKTOP_NAV_TABS: readonly { readonly id: DashboardScreen; readonly label: string }[] = [
  { id: 'charge', label: 'Inicio' },
  { id: 'charges', label: 'Movimientos' },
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
  onNotFound,
  onSignOut,
  onDeleteAccount,
  onRetryBank,
  onUpdateProfile,
}: DashboardWorkspaceProps) {
  const [screen, setScreen] = useState<DashboardScreen>('charge');
  const [userMenuOpen, setUserMenuOpen] = useState(false);
  const [quickChargeLaunch, setQuickChargeLaunch] = useState<{ key: number; step: 'home' | 'amount'; method: 'CODI_QR' | 'CODI_PUSH' }>({
    key: 0,
    step: 'home',
    method: 'CODI_QR',
  });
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
  const [activity, setActivity] = useState<DashboardActivityDto | null>(null);
  const [activityLoadingMore, setActivityLoadingMore] = useState(false);
  const [chargesLoadingMore, setChargesLoadingMore] = useState(false);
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
  const [debouncedSearch, setDebouncedSearch] = useState(search);

  const toastTimerRef = useRef<number | null>(null);
  const onNotFoundRef = useRef(onNotFound);
  onNotFoundRef.current = onNotFound;

  const reload = useCallback(() => setReloadKey((key) => key + 1), []);

  const notify = useCallback((message: string) => {
    if (toastTimerRef.current !== null) window.clearTimeout(toastTimerRef.current);
    setToast(message);
    toastTimerRef.current = window.setTimeout(() => {
      setToast((current) => (current === message ? null : current));
      toastTimerRef.current = null;
    }, 4200);
  }, []);

  useEffect(() => {
    return () => {
      if (toastTimerRef.current !== null) window.clearTimeout(toastTimerRef.current);
    };
  }, []);

  useEffect(() => {
    if (!userMenuOpen) return;
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') setUserMenuOpen(false);
    }
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [userMenuOpen]);

  useEffect(() => {
    const timer = window.setTimeout(() => setDebouncedSearch(search), 250);
    return () => window.clearTimeout(timer);
  }, [search]);

  useEffect(() => {
    const controller = new AbortController();
    const { signal } = controller;

    async function loadWorkspace() {
      const [nextProfile, nextSummary, everyCharge, nextClients, nextArchived, nextCustomers, nextActivity, nextGroups, nextSchedules] = await Promise.all([
        gateway.profile(contractorId, signal),
        gateway.summary(contractorId, {}, signal),
        gateway.charges(contractorId, {}, signal),
        customersDirectory.list(contractorId, signal),
        customersDirectory.listArchived(contractorId, signal),
        gateway.customers(contractorId, {}, signal),
        gateway.activity(contractorId, { limit: 20 }, signal),
        groupsGateway.list(contractorId, signal),
        schedulesGateway.list(contractorId, signal),
      ]);
      if (signal.aborted) return;

      setProfile(nextProfile);
      setSummary(nextSummary);
      setAllCharges(everyCharge.charges);
      setCharges((current) => current ?? everyCharge);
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
        onNotFoundRef.current?.();
        return;
      }
      setLoadError(error instanceof Error ? error.message : 'No fue posible cargar el espacio de cobros.');
    });

    return () => controller.abort();
  }, [gateway, customersDirectory, groupsGateway, schedulesGateway, contractorId, reloadKey]);

  useEffect(() => {
    const controller = new AbortController();
    gateway
      .charges(contractorId, chargesQueryFor(filter, debouncedSearch), controller.signal)
      .then((filtered) => {
        if (!controller.signal.aborted) setCharges(filtered);
      })
      .catch((error: unknown) => {
        if (controller.signal.aborted) return;
        if (error instanceof DashboardApiError && (error.status === 401 || error.status === 403)) {
          onNotFoundRef.current?.();
        }
      });
    return () => controller.abort();
  }, [gateway, contractorId, filter, debouncedSearch, reloadKey]);

  // Poll GET /api/payments/{chargeId} while a live charge is open so attempt expiry and
  // SETTLED/CANCELLED state stay synchronized even if SSE reconnects.
  const activeChargeId = activeCharge?.charge.chargeId ?? null;
  useEffect(() => {
    if (!activeChargeId) return;
    let inFlight = false;
    const controller = new AbortController();
    const timer = window.setInterval(async () => {
      if (inFlight) return;
      inFlight = true;
      try {
        const latest = await payments.findCharge(activeChargeId, controller.signal);
        if (controller.signal.aborted) return;
        if (latest.charge.status === 'paid') {
          setActiveCharge(null);
          setPaidCharge(latest.charge);
          notify(
            latest.charge.paymentMethod === 'codi' || !latest.charge.paymentMethod
              ? '¡Pago CoDi® recibido en tu banco!'
              : '¡Pago recibido y confirmado!',
          );
          reload();
          return;
        }
        if (latest.charge.status === 'cancelled') {
          setActiveCharge(null);
          notify('Este cobro fue cancelado.');
          reload();
          return;
        }
        setActiveCharge((current) => {
          if (!current || current.charge.chargeId !== latest.charge.chargeId) return current;
          if (
            current.attempt?.status === latest.attempt?.status &&
            current.attempt?.expiresAt === latest.attempt?.expiresAt &&
            current.codiQrString === latest.codiQrString &&
            current.codiQrImage === latest.codiQrImage &&
            current.paymentLinkUrl === latest.paymentLinkUrl
          ) {
            return current;
          }
          return latest;
        });
      } catch (error: unknown) {
        if (error instanceof DashboardApiError && error.status === 401) {
          onNotFoundRef.current?.();
        }
      } finally {
        inFlight = false;
      }
    }, 4000);
    return () => {
      controller.abort();
      window.clearInterval(timer);
    };
  }, [activeChargeId, payments, notify, reload]);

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
          const freshItems: ActivityItemDto[] = [];
          for (const item of page.items) {
            if (known && item.id === known) break;
            freshItems.push(item);
          }
          known = newest || known;
          const arrived = freshItems.find((item) => item.type === 'payment_received');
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
      if (error.status === 401) {
        setModal(null);
        onNotFoundRef.current?.();
        return;
      }
      if (error.code === 'version_conflict') {
        reload();
        setModalErrors({ form: 'Este cobro se actualizó hace un momento. Recargamos la lista; vuelve a abrirlo para guardar.' });
        return;
      }
      const renderedFieldKeys = new Set(['amountCents', 'concept', 'dueDate', 'tags']);
      const unmappedMessages = Object.entries(error.fields)
        .filter(([key, value]) => Boolean(value) && !renderedFieldKeys.has(key))
        .map(([, value]) => value);
      const formFallback =
        unmappedMessages[0] ?? (Object.keys(error.fields).length === 0 ? error.message : undefined);
      setModalErrors({
        ...error.fields,
        ...(formFallback ? { form: formFallback } : {}),
      });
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
    const result = await payments.createCharge(contractorId, input);
    setHighlightedChargeId(result.charge.chargeId);
    reload();
    return result;
  }

  async function handleQuickCreateCustomer(input: NewCustomerInput): Promise<CustomerProfileRecord> {
    const created = await customersDirectory.createCustomer(contractorId, input);
    const record = clientToProfile(created);
    setCustomerDetails((prev) => ({ ...prev, [record.customerId]: record }));
    notify(`Cliente guardado: ${record.name}.`);
    reload();
    return record;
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

  async function handleLoadMoreCharges() {
    if (!charges?.nextCursor || chargesLoadingMore) return;
    setChargesLoadingMore(true);
    try {
      const page = await gateway.charges(contractorId, {
        ...chargesQueryFor(filter, debouncedSearch),
        cursor: charges.nextCursor,
      });
      setCharges((current) =>
        current
          ? { charges: [...current.charges, ...page.charges], totals: current.totals, nextCursor: page.nextCursor }
          : page,
      );
    } catch (error) {
      notify(error instanceof Error ? error.message : 'No fue posible cargar más cobros.');
    } finally {
      setChargesLoadingMore(false);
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
      throw new Error('Este grupo no tiene clientes activos.');
    }
    if (method === 'CODI_PUSH') {
      const missingPhone = members.filter((member) => !member.phone || member.phone.replace(/\D/g, '').length < 10);
      if (missingPhone.length > 0) {
        throw new Error(
          `Para cobrar por CoDi® al celular falta teléfono de 10 dígitos en: ${missingPhone.map((m) => m.name).join(', ')}.`,
        );
      }
    }

    let createdCount = 0;
    let lastId: string | null = null;
    const failedNames: string[] = [];
    for (const member of members) {
      try {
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
      } catch (err) {
        if (err instanceof DashboardApiError && err.status === 401) {
          onNotFoundRef.current?.();
          return;
        }
        failedNames.push(member.name);
      }
    }
    if (createdCount > 0) {
      setHighlightedChargeId(lastId);
      setFilter('pending');
      setScreen('charges');
      reload();
    }
    if (failedNames.length > 0 && createdCount > 0) {
      notify(
        `Se generaron ${createdCount} ${createdCount === 1 ? 'cobro' : 'cobros'} para "${group.name}". No se pudo cobrar a: ${failedNames.join(', ')}.`,
      );
      return;
    }
    if (failedNames.length > 0) {
      throw new Error(`No fue posible generar los cobros para "${group.name}". Revisa tu estatus de CLABE e inténtalo de nuevo.`);
    }
    notify(`Se generaron ${createdCount} ${createdCount === 1 ? 'cobro' : 'cobros'} para el grupo "${group.name}".`);
  }

  async function handleReopenCharge(charge: DashboardChargeDto) {
    try {
      const current = await payments.findCharge(charge.chargeId);
      if (current.charge.status === 'paid') {
        setPaidCharge(current.charge);
        setScreen('charge');
        reload();
        return;
      }
      if (current.charge.status !== 'pending') {
        notify('Este cobro ya no está pendiente.');
        reload();
        return;
      }
      setActiveCharge(current);
      setPaidCharge(null);
      setScreen('charge');
    } catch (error) {
      if (error instanceof DashboardApiError && error.status === 401) {
        onNotFoundRef.current?.();
        return;
      }
      notify(error instanceof Error ? error.message : 'No fue posible abrir el código CoDi® de este cobro.');
    }
  }

  async function handleRunScheduleNow(schedule: ScheduledCharge) {
    try {
      const updated = await schedulesGateway.run(contractorId, schedule.scheduleId);
      setSchedules((current) => current.map((item) => (item.scheduleId === updated.scheduleId ? updated : item)));
      notify(`Cobros de "${schedule.title}" generados. Ya puedes verlos en Pagos.`);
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

  async function handleUpdateSchedule(scheduleId: string, input: ScheduledChargeInput) {
    const updated = await schedulesGateway.update(contractorId, scheduleId, input);
    setSchedules(await schedulesGateway.list(contractorId));
    notify(`Programación actualizada: ${updated.title}.`);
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

  async function handleCancelActiveCharge() {
    if (!activeCharge) return;
    try {
      await gateway.cancelCharge(contractorId, activeCharge.charge.chargeId, {
        version: activeCharge.charge.version,
        reason: 'Cancelado desde Cobro rápido',
      });
      setActiveCharge(null);
      notify('Cobro cancelado.');
      reload();
    } catch (error) {
      if (error instanceof DashboardApiError) {
        if (error.status === 401) {
          onNotFoundRef.current?.();
          return;
        }
        if (error.status === 409) {
          reload();
          notify('Este cobro cambió hace un momento (puede que tu cliente ya haya pagado). Revisa el estatus en Pagos.');
          return;
        }
        notify(error.message);
        return;
      }
      notify('No fue posible cancelar el cobro. Revisa tu conexión e inténtalo de nuevo.');
    }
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
      <section className="db-shell db-body" aria-busy="true" role="status">
        <p className="db-muted">Cargando tu espacio de cobros…</p>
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
    if (id === 'charge') return <HomeIcon />;
    if (id === 'charges') return <ArrowsSwapIcon />;
    if (id === 'clients') return <UsersIcon />;
    return <CalendarClockIcon />;
  }

  function navigateTo(next: DashboardScreen) {
    setUserMenuOpen(false);
    setScreen(next);
    if (next === 'charge') {
      setQuickChargeLaunch((prev) => ({ key: prev.key + 1, step: 'home', method: 'CODI_QR' }));
    }
    if (next !== 'charge') {
      setActiveCharge(null);
      setPaidCharge(null);
    }
  }

  const activeChargePhone = activeCharge ? customerDetails[activeCharge.charge.customerId]?.phone : undefined;
  const paidChargePhone = paidCharge ? customerDetails[paidCharge.customerId]?.phone : undefined;
  const userShortName = profile.name.trim().split(/\s+/).slice(0, 2).join(' ') || displayBrandName;

  return (
    <section className="db-shell v2-shell v3-shell" aria-labelledby="db-business-title">
      <h1 id="db-business-title" className="db-sr-only">
        Kobra.la — {displayBrandName}
      </h1>

      <header className="db-header v2-header v3-header">
        {/* App Logo + Name LEFT */}
        <button
          type="button"
          className="v3-app-brand"
          aria-label="Kobra.la, ir al inicio"
          onClick={() => navigateTo('charge')}
        >
          <img
            src="/brand/logo-mark-dark.png"
            alt=""
            className="v3-app-logo-img"
            width={32}
            height={32}
            aria-hidden="true"
          />
          <span className="v3-app-name">
            Kobra<span className="v3-app-dot">.la</span>
          </span>
        </button>

        {/* Unified Desktop Navigation */}
        <nav className="v2-desktop-inline-nav" aria-label="Secciones principales">
          {DESKTOP_NAV_TABS.map((tab) => (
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

        {/* User Avatar + Name + CLABE Menu Button RIGHT */}
        <div className="db-header-actions">
          <button
            type="button"
            className="v3-user-menu-btn"
            aria-haspopup="menu"
            aria-expanded={userMenuOpen}
            aria-label="Abrir menú de cuenta"
            onClick={() => setUserMenuOpen(true)}
          >
            <span className="v3-user-menu-copy">
              <strong>{userShortName}</strong>
              <span className={`v3-user-clabe${codiReady ? '' : ' is-pending'}`}>
                <span className="v3-status-dot" aria-hidden="true" />
                {codiReady ? `${clabeLabel} ▾` : 'Validando ▾'}
              </span>
            </span>
            <span className="v3-user-avatar" aria-hidden="true">
              {profile.name.charAt(0).toUpperCase()}
            </span>
          </button>
        </div>
      </header>

      {/* Top-Right Floating User Menu (flush top-right, covers avatar button, explicit X close) */}
      {userMenuOpen && (
        <div
          className="v3-menu-backdrop"
          onClick={(event) => {
            if (event.target === event.currentTarget) setUserMenuOpen(false);
          }}
        >
          <div className="v3-user-dropdown" role="menu" aria-label="Menú de usuario">
            <div className="v3-dropdown-head">
              <div className="v3-dropdown-identity">
                <strong>{profile.name}</strong>
                <span className={`v3-user-clabe${codiReady ? '' : ' is-pending'}`}>
                  <span className="v3-status-dot" aria-hidden="true" />
                  CLABE {clabeLabel} · {codiReady ? 'CoDi® Activa' : 'En validación'}
                </span>
              </div>
              <button
                type="button"
                className="v3-close-ico"
                aria-label="Cerrar menú"
                onClick={() => setUserMenuOpen(false)}
              >
                <XIcon />
              </button>
            </div>

            <button
              type="button"
              className="v3-menu-row"
              role="menuitem"
              onClick={() => navigateTo('profile')}
            >
              <span className="v3-menu-row-left">
                <span className="v3-menu-row-ico" aria-hidden="true">
                  <UserIcon />
                </span>
                <span>
                  Perfil
                  <small>Datos, CLABE y privacidad</small>
                </span>
              </span>
              <span className="v3-chev" aria-hidden="true">
                ›
              </span>
            </button>

            <button
              type="button"
              className="v3-menu-row"
              role="menuitem"
              onClick={() => {
                setClientsSubTab('clients');
                navigateTo('clients');
              }}
            >
              <span className="v3-menu-row-left">
                <span className="v3-menu-row-ico" aria-hidden="true">
                  <UsersIcon />
                </span>
                <span>
                  Clientes
                  <small>Directorio y grupos ({customers.customers.length})</small>
                </span>
              </span>
              <span className="v3-chev" aria-hidden="true">
                ›
              </span>
            </button>

            <button
              type="button"
              className="v3-menu-row"
              role="menuitem"
              onClick={() => navigateTo('poster')}
            >
              <span className="v3-menu-row-left">
                <span className="v3-menu-row-ico" aria-hidden="true">
                  <PrinterIcon />
                </span>
                <span>
                  Imprimir cartel
                  <small>QR fijo monto abierto (PDF carta)</small>
                </span>
              </span>
              <span className="v3-chev" aria-hidden="true">
                ›
              </span>
            </button>

            <button
              type="button"
              className="v3-menu-row"
              role="menuitem"
              onClick={() => navigateTo('charges')}
            >
              <span className="v3-menu-row-left">
                <span className="v3-menu-row-ico" aria-hidden="true">
                  <ArrowsSwapIcon />
                </span>
                <span>
                  Movimientos
                  <small>Balance e historial de cobros</small>
                </span>
              </span>
              <span className="v3-chev" aria-hidden="true">
                ›
              </span>
            </button>

            <button
              type="button"
              className="v3-menu-row"
              role="menuitem"
              onClick={() => navigateTo('scheduled')}
            >
              <span className="v3-menu-row-left">
                <span className="v3-menu-row-ico" aria-hidden="true">
                  <CalendarClockIcon />
                </span>
                <span>
                  Programados
                  <small>Cobros recurrentes ({schedules.length})</small>
                </span>
              </span>
              <span className="v3-chev" aria-hidden="true">
                ›
              </span>
            </button>

            {onSignOut && (
              <>
                <div className="v3-menu-divider" />
                <button
                  type="button"
                  className="v3-menu-row is-danger"
                  role="menuitem"
                  onClick={() => {
                    setUserMenuOpen(false);
                    onSignOut();
                  }}
                >
                  <span className="v3-menu-row-left">
                    <span className="v3-menu-row-ico" aria-hidden="true">
                      <LogoutIcon />
                    </span>
                    <span>Cerrar sesión</span>
                  </span>
                </button>
              </>
            )}
          </div>
        </div>
      )}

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
            onCancelCharge={() => void handleCancelActiveCharge()}
            onRequestAttempt={() => handleRequestAttempt()}
            onNotify={notify}
          />
        )}

        {screen === 'charge' && !paidCharge && !activeCharge && (
          <QuickChargeHome
            key={quickChargeLaunch.key}
            profile={profile}
            customers={customers.customers}
            customerDetails={customerDetails}
            selectedCustomerId={selectedCustomerId}
            clabeLabel={clabeLabel}
            initialStep={quickChargeLaunch.step}
            initialMethod={quickChargeLaunch.method}
            onSelectCustomer={setSelectedCustomerId}
            onCreateCharge={handleCreateCharge}
            onQuickCreateCustomer={handleQuickCreateCustomer}
            onChargeCreated={(result) => setActiveCharge(result)}
            onOpenGroups={() => {
              setClientsSubTab('groups');
              setScreen('clients');
            }}
            onOpenScheduleNew={() => {
              setSchedulePrefill(null);
              setScreen('scheduled');
            }}
            onOpenPoster={() => navigateTo('poster')}
            onOpenClients={() => {
              setClientsSubTab('clients');
              navigateTo('clients');
            }}
            onOpenProfile={() => navigateTo('profile')}
          />
        )}

        {screen === 'poster' && (
          <PosterQrView
            profile={profile}
            clabeLabel={clabeLabel}
            onGeneratePosterQr={(concept) => payments.createPosterQr(contractorId, concept)}
            onBack={() => navigateTo('charge')}
            onOpenProfile={() => navigateTo('profile')}
          />
        )}

        {screen === 'charges' && (
          <PaymentsListView
            charges={charges}
            summary={summary}
            filter={filter}
            filterCounts={filterCounts}
            search={search}
            onFilterChange={setFilter}
            onSearchChange={setSearch}
            onOpenAction={openActionModal}
            onOpenCharge={(charge) => void handleReopenCharge(charge)}
            highlightedChargeId={highlightedChargeId}
            activityItems={activity?.items ?? []}
            chargesNextCursor={charges.nextCursor ?? null}
            chargesLoadingMore={chargesLoadingMore}
            onLoadMoreCharges={() => void handleLoadMoreCharges()}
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
                  setScreen('charge');
                  setActiveCharge(null);
                  setPaidCharge(null);
                  setQuickChargeLaunch((prev) => ({ key: prev.key + 1, step: 'amount', method: 'CODI_PUSH' }));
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
            paymentLinks={profile.business.paymentLinks === true}
            onClearPrefill={() => setSchedulePrefill(null)}
            onCreateSchedule={handleCreateSchedule}
            onUpdateSchedule={handleUpdateSchedule}
            onToggleSchedule={handleToggleSchedule}
            onRunNow={handleRunScheduleNow}
            onDeleteSchedule={handleDeleteSchedule}
          />
        )}

        {screen === 'profile' && (
          <ProfileView
            profile={profile}
            clabeLabel={clabeLabel}
            onUpdateProfile={
              onUpdateProfile
                ? async (patch) => {
                    await onUpdateProfile(patch);
                    notify('Perfil actualizado correctamente.');
                    reload();
                  }
                : undefined
            }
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

      {/* Fixed Mobile Bottom Navigation (3 clean tabs: Inicio · Movimientos · Clientes) */}
      <nav className="db-bottom-nav v2-bottom-nav v3-bottom-nav" aria-label="Navegación móvil">
        {MOBILE_NAV_TABS.map((tab) => (
          <button
            key={tab.id}
            type="button"
            className="db-bottom-btn"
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
