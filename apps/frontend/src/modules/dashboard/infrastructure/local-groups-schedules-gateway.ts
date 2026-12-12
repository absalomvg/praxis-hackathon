import type { GroupsGateway, SchedulesGateway } from '../application/dashboard-gateway';
import {
  nextDateForFrequency,
  todayInMexico,
  type ClientGroup,
  type ClientGroupInput,
  type ScheduledCharge,
  type ScheduledChargeInput,
} from '../domain/dashboard';

const STORAGE_PREFIX = 'contractors-platform.v2.automation.';

interface AutomationState {
  groups: ClientGroup[];
  schedules: ScheduledCharge[];
  seededDemo: boolean;
}

function addDays(date: string, days: number): string {
  return new Date(Date.parse(`${date}T00:00:00Z`) + days * 86_400_000).toISOString().slice(0, 10);
}

function emptyAutomation(): AutomationState {
  return { groups: [], schedules: [], seededDemo: false };
}

function loadState(contractorId: string): AutomationState {
  try {
    const raw = window.localStorage.getItem(`${STORAGE_PREFIX}${contractorId}`);
    if (!raw) return emptyAutomation();
    const parsed = JSON.parse(raw) as Partial<AutomationState>;
    return {
      groups: Array.isArray(parsed.groups) ? parsed.groups : [],
      schedules: Array.isArray(parsed.schedules) ? parsed.schedules : [],
      seededDemo: Boolean(parsed.seededDemo),
    };
  } catch {
    return emptyAutomation();
  }
}

function saveState(contractorId: string, state: AutomationState) {
  try {
    window.localStorage.setItem(`${STORAGE_PREFIX}${contractorId}`, JSON.stringify(state));
  } catch {
    /* Storage full or disabled. */
  }
}

function makeId(prefix: string): string {
  return `${prefix}_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 6)}`;
}

export function seedDemoGroupsAndSchedules(contractorId: string, clientIds: readonly string[], firstClientName?: string) {
  const current = loadState(contractorId);
  if (current.seededDemo || current.groups.length > 0 || current.schedules.length > 0) return;
  const today = todayInMexico();
  const groupMembersA = clientIds.slice(0, Math.max(1, Math.min(3, clientIds.length)));
  const groupMembersB = clientIds.slice(0, Math.max(1, Math.min(2, clientIds.length)));
  const nowIso = new Date().toISOString();

  const groupA: ClientGroup = {
    groupId: 'grp_mensuales',
    name: 'Clientes Mensuales',
    description: 'Mantenimiento e iguala mensual · Día 1 de cada mes',
    defaultConcept: 'Mensualidad de servicio',
    unitAmountCents: 50000,
    memberIds: groupMembersA,
    defaultFrequency: 'monthly',
    createdAt: nowIso,
  };
  const groupB: ClientGroup = {
    groupId: 'grp_torre',
    name: 'Condominio Torre Norte',
    description: 'Revisión eléctrica bimestral de áreas comunes',
    defaultConcept: 'Mantenimiento Torre Norte',
    unitAmountCents: 65000,
    memberIds: groupMembersB,
    defaultFrequency: 'bimonthly',
    createdAt: nowIso,
  };

  const schedules: ScheduledCharge[] = [
    {
      scheduleId: 'sch_mensuales',
      title: 'Mensualidad Clientes Mensuales',
      targetType: 'group',
      targetId: groupA.groupId,
      targetName: groupA.name,
      memberCount: Math.max(1, groupA.memberIds.length),
      concept: groupA.defaultConcept,
      unitAmountCents: groupA.unitAmountCents,
      totalAmountCents: groupA.unitAmountCents * Math.max(1, groupA.memberIds.length),
      frequency: 'monthly',
      nextRunDate: addDays(today, 3),
      runTime: '09:00',
      channel: 'PAYMENT_LINK_WA',
      active: true,
      createdAt: nowIso,
    },
    {
      scheduleId: 'sch_revision',
      title: `Seguimiento · ${firstClientName || 'Cliente principal'}`,
      targetType: 'client',
      targetId: clientIds[0] ?? 'cus_demo',
      targetName: firstClientName || 'Cliente principal',
      memberCount: 1,
      concept: 'Mantenimiento preventivo',
      unitAmountCents: 120000,
      totalAmountCents: 120000,
      frequency: 'biweekly',
      nextRunDate: addDays(today, 7),
      runTime: '10:00',
      channel: 'CODI_PUSH',
      active: true,
      createdAt: nowIso,
    },
  ];

  saveState(contractorId, {
    groups: [groupA, groupB],
    schedules,
    seededDemo: true,
  });
}

export const localGroupsGateway: GroupsGateway = {
  async list(contractorId) {
    return loadState(contractorId).groups;
  },
  async create(contractorId, input: ClientGroupInput) {
    const state = loadState(contractorId);
    const created: ClientGroup = {
      groupId: makeId('grp'),
      name: input.name.trim(),
      description: input.description.trim(),
      defaultConcept: input.defaultConcept.trim(),
      unitAmountCents: input.unitAmountCents,
      memberIds: [...new Set(input.memberIds)],
      ...(input.defaultFrequency ? { defaultFrequency: input.defaultFrequency } : {}),
      createdAt: new Date().toISOString(),
    };
    state.groups = [created, ...state.groups];
    saveState(contractorId, state);
    return created;
  },
  async update(contractorId, groupId, input: ClientGroupInput) {
    const state = loadState(contractorId);
    const index = state.groups.findIndex((item) => item.groupId === groupId);
    const existing = index >= 0 ? state.groups[index]! : undefined;
    const updated: ClientGroup = {
      groupId,
      name: input.name.trim(),
      description: input.description.trim(),
      defaultConcept: input.defaultConcept.trim(),
      unitAmountCents: input.unitAmountCents,
      memberIds: [...new Set(input.memberIds)],
      ...(input.defaultFrequency ? { defaultFrequency: input.defaultFrequency } : {}),
      createdAt: existing?.createdAt ?? new Date().toISOString(),
    };
    if (index >= 0) state.groups[index] = updated;
    else state.groups.unshift(updated);
    saveState(contractorId, state);
    return updated;
  },
  async remove(contractorId, groupId) {
    const state = loadState(contractorId);
    state.groups = state.groups.filter((item) => item.groupId !== groupId);
    state.schedules = state.schedules.filter((item) => item.targetType !== 'group' || item.targetId !== groupId);
    saveState(contractorId, state);
  },
};

export const localSchedulesGateway: SchedulesGateway = {
  async list(contractorId) {
    return loadState(contractorId).schedules;
  },
  async create(contractorId, input: ScheduledChargeInput) {
    const state = loadState(contractorId);
    const count = Math.max(1, input.memberCount);
    const created: ScheduledCharge = {
      scheduleId: makeId('sch'),
      title: input.title.trim(),
      targetType: input.targetType,
      targetId: input.targetId,
      targetName: input.targetName.trim(),
      memberCount: count,
      concept: input.concept.trim(),
      unitAmountCents: input.unitAmountCents,
      totalAmountCents: input.unitAmountCents * count,
      frequency: input.frequency,
      nextRunDate: input.nextRunDate,
      runTime: input.runTime || '09:00',
      channel: input.channel,
      active: true,
      createdAt: new Date().toISOString(),
    };
    state.schedules = [created, ...state.schedules];
    saveState(contractorId, state);
    return created;
  },
  async pause(contractorId, scheduleId) {
    return setScheduleActive(contractorId, scheduleId, false);
  },
  async resume(contractorId, scheduleId) {
    return setScheduleActive(contractorId, scheduleId, true);
  },
  async run(contractorId, scheduleId) {
    const state = loadState(contractorId);
    const index = state.schedules.findIndex((item) => item.scheduleId === scheduleId);
    if (index < 0) throw new Error('No se encontró el cobro programado.');
    const current = state.schedules[index]!;
    const updated: ScheduledCharge = {
      ...current,
      lastRunAt: new Date().toISOString(),
      nextRunDate:
        current.frequency === 'once'
          ? current.nextRunDate
          : nextDateForFrequency(current.nextRunDate, current.frequency),
      active: current.frequency === 'once' ? false : current.active,
    };
    state.schedules[index] = updated;
    saveState(contractorId, state);
    return updated;
  },
  async remove(contractorId, scheduleId) {
    const state = loadState(contractorId);
    state.schedules = state.schedules.filter((item) => item.scheduleId !== scheduleId);
    saveState(contractorId, state);
  },
};

function setScheduleActive(contractorId: string, scheduleId: string, active: boolean): ScheduledCharge {
  const state = loadState(contractorId);
  const index = state.schedules.findIndex((item) => item.scheduleId === scheduleId);
  if (index < 0) throw new Error('No se encontró el cobro programado.');
  const current = state.schedules[index]!;
  const updated: ScheduledCharge = { ...current, active };
  state.schedules[index] = updated;
  saveState(contractorId, state);
  return updated;
}
