import { env } from '@/shared/config';

import { Failure, apiClient } from './client';

export const api = apiClient(env.apiBaseUrl);

export async function ensureGuest(signal: AbortSignal, onMissing?: () => void) {
  if (!navigator.onLine) throw new Failure('offline');
  if (new URL(env.apiBaseUrl, location.href).origin !== location.origin)
    throw new Failure('unsupported');
  // Verify the cookie again inside the lock. Other tabs may have opened a session first.
  const open = () => api.open(signal, onMissing);
  if (!navigator.locks) return open();
  const guard = new AbortController();
  const cancel = () => guard.abort();
  if (signal.aborted) throw new Failure('cancelled');
  signal.addEventListener('abort', cancel, { once: true });
  const timeout = setTimeout(cancel, 18000);
  try {
    return await navigator.locks.request('posostavu-guest', { signal: guard.signal }, open);
  } catch (e) {
    if (signal.aborted) throw new Failure('cancelled');
    if (guard.signal.aborted) throw new Failure('timeout');
    throw e;
  } finally {
    clearTimeout(timeout);
    signal.removeEventListener('abort', cancel);
  }
}
