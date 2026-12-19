import type { CapacitorConfig } from '@capacitor/cli';

const config: CapacitorConfig = {
  appId: 'com.kobrala.app',
  appName: 'Kobra.la',
  webDir: 'dist',
  server: {
    androidScheme: 'https',
    iosScheme: 'capacitor',
  },
  android: {
    backgroundColor: '#effcfc',
  },
  ios: {
    contentInset: 'automatic',
    backgroundColor: '#effcfc',
  },
};

export default config;
