import type {
  ApiErrorResponse,
  ClientGroupDto,
  ClientGroupWriteDto,
  ScheduledChargeDto,
  ScheduledChargeWriteDto,
} from '@platform/contracts';
import { DashboardApiError, type GroupsGateway, type SchedulesGateway } from '../application/dashboard-gateway';
import type { ClientGroup, ClientGroupInput, ScheduledCharge, ScheduledChargeInput } from '../domain/dashboard';
import { apiFetch } from '../../../shared/api-client';

function collection(contractorId: string, resource: 'groups' | 'schedules'): string {
  return `/api/contractors/${encodeURIComponent(contractorId)}/${resource}`;
}

async function toError(response: Response, fallback: string): Promise<DashboardApiError> {
  let error: ApiErrorResponse | undefined;
  try {
    error = await response.json();
  } catch {
    /* Non-JSON error body. */
  }
  const fieldMessage = error?.errors ? Object.values(error.errors).find((message) => message) : undefined;
  return new DashboardApiError(fieldMessage ?? error?.message ?? fallback, response.status, error?.code, error?.errors ?? {});
}

async function readGroup(response: Response): Promise<ClientGroup> {
  if (!response.ok) throw await toError(response, 'No fue posible guardar el grupo.');
  return toGroup(await response.json() as ClientGroupDto);
}

async function readGroups(response: Response): Promise<ClientGroup[]> {
  if (!response.ok) throw await toError(response, 'No fue posible cargar los grupos.');
  const rows = await response.json() as ClientGroupDto[];
  return rows.map(toGroup);
}

async function readSchedule(response: Response): Promise<ScheduledCharge> {
  if (!response.ok) throw await toError(response, 'No fue posible guardar el cobro programado.');
  return toSchedule(await response.json() as ScheduledChargeDto);
}

async function readSchedules(response: Response): Promise<ScheduledCharge[]> {
  if (!response.ok) throw await toError(response, 'No fue posible cargar los cobros programados.');
  const rows = await response.json() as ScheduledChargeDto[];
  return rows.map(toSchedule);
}

function toGroup(dto: ClientGroupDto): ClientGroup {
  return {
    groupId: dto.groupId,
    name: dto.name,
    description: dto.description,
    defaultConcept: dto.defaultConcept,
    unitAmountCents: dto.unitAmountCents,
    memberIds: dto.memberIds,
    ...(dto.defaultFrequency ? { defaultFrequency: dto.defaultFrequency } : {}),
    createdAt: dto.createdAt,
  };
}

function toSchedule(dto: ScheduledChargeDto): ScheduledCharge {
  return {
    scheduleId: dto.scheduleId,
    title: dto.title,
    targetType: dto.targetType,
    targetId: dto.targetId,
    targetName: dto.targetName,
    memberCount: dto.memberCount,
    concept: dto.concept,
    unitAmountCents: dto.unitAmountCents,
    totalAmountCents: dto.totalAmountCents,
    frequency: dto.frequency,
    nextRunDate: dto.nextRunDate,
    runTime: dto.runTime,
    channel: dto.channel,
    active: dto.active,
    ...(dto.lastRunAt ? { lastRunAt: dto.lastRunAt } : {}),
    createdAt: dto.createdAt,
  };
}

function groupBody(input: ClientGroupInput): ClientGroupWriteDto {
  return {
    name: input.name,
    description: input.description,
    defaultConcept: input.defaultConcept,
    unitAmountCents: input.unitAmountCents,
    memberIds: [...input.memberIds],
    ...(input.defaultFrequency ? { defaultFrequency: input.defaultFrequency } : {}),
  };
}

function scheduleBody(input: ScheduledChargeInput): ScheduledChargeWriteDto {
  return {
    title: input.title,
    targetType: input.targetType,
    targetId: input.targetId,
    concept: input.concept,
    unitAmountCents: input.unitAmountCents,
    frequency: input.frequency,
    nextRunDate: input.nextRunDate,
    runTime: input.runTime,
    channel: input.channel,
  };
}

async function sendJSON(url: string, method: string, body: unknown): Promise<Response> {
  return apiFetch(url, {
    method,
    headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });
}

/** Groups live in the groups module. Charging a group still calls POST /api/payments. */
export const httpGroupsGateway: GroupsGateway = {
  async list(contractorId, signal) {
    const response = await apiFetch(collection(contractorId, 'groups'), { headers: { Accept: 'application/json' }, signal });
    return readGroups(response);
  },
  async create(contractorId, input) {
    return readGroup(await sendJSON(collection(contractorId, 'groups'), 'POST', groupBody(input)));
  },
  async update(contractorId, groupId, input) {
    return readGroup(await sendJSON(`${collection(contractorId, 'groups')}/${encodeURIComponent(groupId)}`, 'PATCH', groupBody(input)));
  },
  async remove(contractorId, groupId) {
    const response = await apiFetch(`${collection(contractorId, 'groups')}/${encodeURIComponent(groupId)}`, {
      method: 'DELETE',
      headers: { Accept: 'application/json' },
    });
    if (response.status === 204) return;
    throw await toError(response, 'No fue posible eliminar el grupo.');
  },
};

/** A schedule record is born here. POST .../run creates the charges in payments. */
export const httpSchedulesGateway: SchedulesGateway = {
  async list(contractorId, signal) {
    const response = await apiFetch(collection(contractorId, 'schedules'), { headers: { Accept: 'application/json' }, signal });
    return readSchedules(response);
  },
  async create(contractorId, input) {
    return readSchedule(await sendJSON(collection(contractorId, 'schedules'), 'POST', scheduleBody(input)));
  },
  async update(contractorId, scheduleId, input) {
    return readSchedule(
      await sendJSON(`${collection(contractorId, 'schedules')}/${encodeURIComponent(scheduleId)}`, 'PATCH', scheduleBody(input)),
    );
  },
  async pause(contractorId, scheduleId) {
    return postSchedule(contractorId, scheduleId, 'pause');
  },
  async resume(contractorId, scheduleId) {
    return postSchedule(contractorId, scheduleId, 'resume');
  },
  async run(contractorId, scheduleId) {
    return postSchedule(contractorId, scheduleId, 'run');
  },
  async remove(contractorId, scheduleId) {
    const response = await apiFetch(`${collection(contractorId, 'schedules')}/${encodeURIComponent(scheduleId)}`, {
      method: 'DELETE',
      headers: { Accept: 'application/json' },
    });
    if (response.status === 204) return;
    throw await toError(response, 'No fue posible eliminar el cobro programado.');
  },
};

async function postSchedule(contractorId: string, scheduleId: string, action: 'pause' | 'resume' | 'run'): Promise<ScheduledCharge> {
  const response = await apiFetch(`${collection(contractorId, 'schedules')}/${encodeURIComponent(scheduleId)}/${action}`, {
    method: 'POST',
    headers: { Accept: 'application/json' },
  });
  return readSchedule(response);
}
