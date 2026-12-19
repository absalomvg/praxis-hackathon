import { Capacitor } from '@capacitor/core';
import { getSessionToken } from './session-storage';

export const API_BASE_URL = (import.meta.env.VITE_API_BASE_URL ?? '').trim().replace(/\/+$/, '');

export function isNativeApp(): boolean {
  return Capacitor.isNativePlatform();
}

export function isTokenAuthMode(): boolean {
  return isNativeApp() || API_BASE_URL.length > 0;
}

export function apiUrl(path: string): string {
  if (/^https?:\/\//i.test(path)) return path;
  return `${API_BASE_URL}${path}`;
}

export async function apiFetch(path: string, init: RequestInit = {}): Promise<Response> {
  if (!isTokenAuthMode()) {
    return fetch(path, init);
  }
  const headers = new Headers(init.headers);
  headers.set('X-Auth-Mode', 'bearer');
  const token = await getSessionToken();
  if (token) {
    headers.set('Authorization', `Bearer ${token}`);
  }
  return fetch(apiUrl(path), {
    ...init,
    headers,
    credentials: 'omit',
  });
}

export interface DashboardEventHandlers {
  onActivity: (data: string) => void;
  onFallback: () => void;
}

export function subscribeDashboardEvents(
  contractorId: string,
  handlers: DashboardEventHandlers,
): () => void {
  const path = `/api/contractors/${encodeURIComponent(contractorId)}/dashboard/events`;

  if (!isTokenAuthMode()) {
    if (typeof EventSource === 'undefined') {
      handlers.onFallback();
      return () => undefined;
    }
    const source = new EventSource(path);
    const listener = (message: Event) => {
      handlers.onActivity(String((message as MessageEvent).data));
    };
    source.addEventListener('dashboard.activity', listener);
    source.onerror = () => {
      if (source.readyState === EventSource.CLOSED) {
        handlers.onFallback();
      }
    };
    return () => {
      source.removeEventListener('dashboard.activity', listener);
      source.close();
    };
  }

  let stopped = false;
  let lastEventId = '';
  let consecutiveErrors = 0;
  let activeController: AbortController | null = null;
  let reconnectTimer: number | undefined;

  const clearTimer = () => {
    if (reconnectTimer !== undefined) {
      window.clearTimeout(reconnectTimer);
      reconnectTimer = undefined;
    }
  };

  const scheduleReconnect = () => {
    if (stopped) return;
    consecutiveErrors += 1;
    if (consecutiveErrors >= 3) {
      handlers.onFallback();
      return;
    }
    clearTimer();
    reconnectTimer = window.setTimeout(() => {
      void connect();
    }, 5000);
  };

  const connect = async () => {
    if (stopped) return;
    const controller = new AbortController();
    activeController = controller;
    try {
      const headers = new Headers({ Accept: 'text/event-stream' });
      if (lastEventId) {
        headers.set('Last-Event-ID', lastEventId);
      }
      const response = await apiFetch(path, {
        headers,
        signal: controller.signal,
      });
      if (stopped) return;
      if (!response.ok || !response.body) {
        handlers.onFallback();
        return;
      }

      consecutiveErrors = 0;
      const reader = response.body.getReader();
      const decoder = new TextDecoder();
      let buffer = '';

      while (!stopped) {
        const { done, value } = await reader.read();
        if (done) break;
        buffer += decoder.decode(value, { stream: true });
        const frames = buffer.split(/\r?\n\r?\n/);
        buffer = frames.pop() ?? '';

        for (const frame of frames) {
          if (!frame || frame.startsWith(':')) continue;
          let eventName = 'message';
          const dataLines: string[] = [];
          for (const line of frame.split(/\r?\n/)) {
            if (line.startsWith(':')) continue;
            const sep = line.indexOf(':');
            const field = sep === -1 ? line : line.slice(0, sep);
            let fieldValue = sep === -1 ? '' : line.slice(sep + 1);
            if (fieldValue.startsWith(' ')) fieldValue = fieldValue.slice(1);
            if (field === 'id') lastEventId = fieldValue;
            else if (field === 'event') eventName = fieldValue;
            else if (field === 'data') dataLines.push(fieldValue);
          }
          if (eventName === 'dashboard.activity' && dataLines.length > 0) {
            handlers.onActivity(dataLines.join('\n'));
          }
        }
      }

      if (!stopped) {
        scheduleReconnect();
      }
    } catch {
      if (!stopped && !controller.signal.aborted) {
        scheduleReconnect();
      }
    }
  };

  void connect();

  return () => {
    stopped = true;
    clearTimer();
    activeController?.abort();
  };
}
