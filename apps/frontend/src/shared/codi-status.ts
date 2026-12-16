export type CodiTone = 'is-paid' | 'is-pending' | 'is-overdue';

export interface CodiStatusCopy {
  label: string;
  tone: CodiTone;
  detail: string;
}

const WAITING: CodiStatusCopy = {
  label: 'Esperando respuesta de Pey',
  tone: 'is-pending',
  detail: 'Guardamos tu CLABE. El estado se actualiza cuando Pey responde.',
};

export const CODI_STATUS_COPY: Record<string, CodiStatusCopy> = {
  ACTIVE: {
    label: 'CoDi® activo',
    tone: 'is-paid',
    detail: 'Tu cuenta ya puede recibir cobros por QR CoDi® o al celular directo a tu banco.',
  },
  PROCESSING: {
    label: 'Validando en Banxico',
    tone: 'is-pending',
    detail: 'Banxico está validando tu CLABE. Puede tardar hasta 5 días hábiles.',
  },
  PENDING: {
    label: 'Activación pendiente',
    tone: 'is-pending',
    detail: 'Banxico está validando tu CLABE. Puede tardar hasta 5 días hábiles.',
  },
  not_registered: WAITING,
  ERROR: {
    label: 'Revisar CLABE',
    tone: 'is-overdue',
    detail: 'Pey no pudo activar esta CLABE. Revísala antes de cobrar.',
  },
};

export function codiStatusCopy(status: string | undefined | null): CodiStatusCopy {
  if (status && CODI_STATUS_COPY[status]) {
    return CODI_STATUS_COPY[status];
  }
  return WAITING;
}
