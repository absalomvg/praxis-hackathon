import { Capacitor } from '@capacitor/core';
import { Preferences } from '@capacitor/preferences';

const TOKEN_KEY = 'kobrala_session_token';

let cachedToken: string | null = null;
let hydratePromise: Promise<void> | null = null;

function isNative(): boolean {
  return Capacitor.isNativePlatform();
}

async function hydrateOnce(): Promise<void> {
  if (hydratePromise) return hydratePromise;
  hydratePromise = (async () => {
    try {
      if (isNative()) {
        const { value } = await Preferences.get({ key: TOKEN_KEY });
        cachedToken = value ? value : null;
      } else if (typeof window !== 'undefined' && window.localStorage) {
        const value = window.localStorage.getItem(TOKEN_KEY);
        cachedToken = value ? value : null;
      }
    } catch {
      cachedToken = null;
    }
  })();
  return hydratePromise;
}

export async function getSessionToken(): Promise<string | null> {
  await hydrateOnce();
  return cachedToken;
}

export async function setSessionToken(token: string): Promise<void> {
  const normalized = token.trim();
  if (!normalized) {
    await clearSessionToken();
    return;
  }
  await hydrateOnce();
  cachedToken = normalized;
  try {
    if (isNative()) {
      await Preferences.set({ key: TOKEN_KEY, value: normalized });
    } else if (typeof window !== 'undefined' && window.localStorage) {
      window.localStorage.setItem(TOKEN_KEY, normalized);
    }
  } catch {
    /* Keep in-memory token if persistent storage is unavailable. */
  }
}

export async function clearSessionToken(): Promise<void> {
  await hydrateOnce();
  cachedToken = null;
  try {
    if (isNative()) {
      await Preferences.remove({ key: TOKEN_KEY });
    } else if (typeof window !== 'undefined' && window.localStorage) {
      window.localStorage.removeItem(TOKEN_KEY);
    }
  } catch {
    /* Best-effort removal. */
  }
}
