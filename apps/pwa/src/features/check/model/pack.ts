import { Failure, codeOf } from '../api/client';
import type { apiClient } from '../api/client';
import type { Balance } from './contract';
import { expired, uuid } from './ticket';

export type Activation = { key: string; started: number };
export function parseActivation(raw: string | null): Activation | null {
  if (!raw) return null;
  try {
    const v: unknown = JSON.parse(raw);
    if (
      typeof v !== 'object' ||
      !v ||
      !('key' in v) ||
      typeof v.key !== 'string' ||
      !uuid.test(v.key) ||
      !('started' in v) ||
      typeof v.started !== 'number' ||
      !Number.isSafeInteger(v.started)
    )
      return null;
    return expired({ started: v.started }) ? null : { key: v.key, started: v.started };
  } catch {
    return null;
  }
}

export function empty(b: Balance) {
  return b.free === 0 && b.demo === 0;
}

export async function activate(
  api: ReturnType<typeof apiClient>,
  pending: Activation,
  signal: AbortSignal,
) {
  // A lost response can hide a successful pack. Trust a fresh read, never the
  // historical balance replayed by an idempotent POST.
  const before = await api.balance(signal);
  if (!empty(before)) return before;
  if (expired(pending)) throw new Failure('balance_remaining');
  try {
    await api.pack(pending.key, signal);
  } catch (e) {
    if (codeOf(e) !== 'balance_remaining') throw e;
  }
  return api.balance(signal);
}
