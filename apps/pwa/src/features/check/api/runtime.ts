import { env } from '@/shared/config';

import { Failure, apiClient, codeOf } from './client';

export const api = apiClient(env.apiBaseUrl);

export async function ensureGuest(signal: AbortSignal, onMissing?: () => void) {
  if (!navigator.onLine) throw new Failure('offline');
  if (new URL(env.apiBaseUrl, location.href).origin !== location.origin)
    throw new Failure('unsupported');
  if (!navigator.locks) return api.open(signal, onMissing);
  // Reads are independent. Serialize only session creation across tabs and the PWA.
  try {
    return await api.balance(signal);
  } catch (error) {
    if (codeOf(error) !== 'session_required') throw error;
  }
  if (signal.aborted) throw new Failure('cancelled');
  onMissing?.();
  const guard = new AbortController();
  const cancel = () => guard.abort();
  signal.addEventListener('abort', cancel, { once: true });
  const timeout = setTimeout(cancel, 18000);
  try {
    // Recheck the cookie in the lock before POST. Another window may have opened it.
    return await navigator.locks.request('posostavu-guest', { signal: guard.signal }, () =>
      api.open(signal),
    );
  } catch (e) {
    if (signal.aborted) throw new Failure('cancelled');
    if (guard.signal.aborted) throw new Failure('timeout');
    throw e;
  } finally {
    clearTimeout(timeout);
    signal.removeEventListener('abort', cancel);
  }
}
