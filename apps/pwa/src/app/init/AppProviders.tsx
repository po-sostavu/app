import { useState } from 'react';
import type { ReactNode } from 'react';

import { MantineProvider } from '@mantine/core';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import { CheckProvider } from '@/features/check';

import { connectAnalytics } from '@/shared/analytics';
import { isIosStandalone, standaloneDisplay } from '@/shared/browser';
import { env } from '@/shared/config';
import { NotificationProvider } from '@/shared/ui';

import { cssVariablesResolver, theme } from '../styles/theme';
import { ErrorBoundary } from './ErrorBoundary';

connectAnalytics({
  observe(event) {
    const url = new URL(env.apiBaseUrl + '/v1/events', location.href);
    if (!navigator.onLine || url.origin !== location.origin) return;
    const platform = standaloneDisplay.matches || isIosStandalone() ? 'standalone' : 'web';
    void fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'X-PoSostavu': '1' },
      credentials: 'same-origin',
      referrerPolicy: 'no-referrer',
      redirect: 'error',
      keepalive: true,
      signal: AbortSignal.timeout(4000),
      body: JSON.stringify({ ...event, platform }),
    }).catch(() => undefined);
  },
});

export function AppProviders({ children }: { children: ReactNode }) {
  const [queryClient] = useState(
    () => new QueryClient({ defaultOptions: { mutations: { retry: false } } }),
  );

  return (
    <MantineProvider
      theme={theme}
      cssVariablesResolver={cssVariablesResolver}
      defaultColorScheme="auto"
    >
      <ErrorBoundary>
        <QueryClientProvider client={queryClient}>
          <NotificationProvider>
            <CheckProvider>{children}</CheckProvider>
          </NotificationProvider>
        </QueryClientProvider>
      </ErrorBoundary>
    </MantineProvider>
  );
}
