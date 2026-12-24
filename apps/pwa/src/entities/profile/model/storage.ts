import { env } from '@/shared/config';

import { SessionMissing, TransferUnavailable, parseReply } from './contract';
import type { Action, Reply, State } from './contract';
import { legacyProfile } from './legacy';
import { ProfileConflict } from './profile';

async function request(signal?: AbortSignal, body?: string, key?: string): Promise<Reply> {
  const url = new URL(env.apiBaseUrl + '/v1/profile', location.href);
  if (url.origin !== location.origin) throw new Error('Invalid origin');
  const headers = new Headers({ 'X-PoSostavu': '1', Accept: 'application/json' });
  if (key) {
    headers.set('Content-Type', 'application/json');
    headers.set('Idempotency-Key', key);
  }
  const controller = new AbortController();
  const cancel = () => controller.abort();
  if (signal?.aborted) cancel();
  signal?.addEventListener('abort', cancel, { once: true });
  const timer = setTimeout(cancel, 12000);
  try {
    const res = await fetch(url, {
      headers,
      method: body ? 'POST' : 'GET',
      body,
      signal: controller.signal,
      credentials: 'same-origin',
      cache: 'no-store',
      redirect: 'error',
    });
    if (res.status === 401) throw new SessionMissing();
    if (res.status === 409) throw new ProfileConflict();
    if (res.status === 410) throw new TransferUnavailable();
    if (!res.ok) throw new Error('Profile unavailable');
    return parseReply(await res.json());
  } finally {
    clearTimeout(timer);
    signal?.removeEventListener('abort', cancel);
  }
}

export async function readProfile(signal?: AbortSignal): Promise<State> {
  const { state } = await request(signal);
  if (state.revision) return state;
  // Storage can be disabled. It is only needed to import an earlier profile.
  const previous = await legacyProfile().catch(() => null);
  return previous ? { ...state, profile: previous, legacy: true } : state;
}

export async function accessProfile(signal?: AbortSignal) {
  return (await readProfile(signal)).profile;
}

export async function writeProfile(state: State, action: Action, body: string, key: string) {
  const previous = state.legacy ? state.profile : null;
  if (previous && action.action === 'delete') {
    await legacyProfile(previous.revision);
    return {
      state: { ...state, legacy: false, profile: null },
      cleanupFailed: false,
      token: undefined,
      expires: undefined,
    };
  }
  const result = await request(undefined, body, key);
  if (previous && result.state.revision) {
    // Never remove a newer local edit made while this request was in flight.
    try {
      await legacyProfile(previous.revision);
    } catch {
      return { ...result, cleanupFailed: true };
    }
  }
  return { ...result, cleanupFailed: false };
}
