import { App } from '@capacitor/app';
import { StatusBar, Style } from '@capacitor/status-bar';
import { isNativeApp } from './api-client';

let initialized = false;

export function initMobileRuntime(): void {
  if (initialized || !isNativeApp()) return;
  initialized = true;

  void (async () => {
    try {
      await StatusBar.setStyle({ style: Style.Dark });
      await StatusBar.setBackgroundColor({ color: '#00666a' });
    } catch {
      /* StatusBar plugin may not support every option on all platforms. */
    }
  })();

  void App.addListener('backButton', ({ canGoBack }) => {
    if (canGoBack && window.history.length > 1) {
      window.history.back();
    } else {
      void App.exitApp();
    }
  });
}
