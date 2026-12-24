import { env } from '@/shared/config';

import { SessionMissing, TransferUnavailable, parseReply } from './contract';
import type { Reply, State } from './contract';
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
  return (await request(signal)).state;
}

export async function accessProfile(signal?: AbortSignal) {
  return (await readProfile(signal)).profile;
}

export function writeProfile(body: string, key: string) {
  return request(undefined, body, key);
}
