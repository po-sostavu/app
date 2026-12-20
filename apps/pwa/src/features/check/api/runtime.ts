import { env } from '@/shared/config';

import { Failure, apiClient } from './client';

export const api = apiClient(env.apiBaseUrl);

export async function ensureGuest(signal: AbortSignal) {
  if (!navigator.onLine) throw new Failure('offline');
  if (new URL(env.apiBaseUrl, location.href).origin !== location.origin)
    throw new Failure('unsupported');
  // Verify the cookie again inside the lock. Other tabs may have opened a session first.
  const open = () => api.open(signal);
  if (!navigator.locks) return open();
  return navigator.locks.request('posostavu-guest', { signal }, open);
}
