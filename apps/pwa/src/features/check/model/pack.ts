import { Failure, codeOf } from '../api/client';
import type { apiClient } from '../api/client';
import { isOffer, object } from './contract';
import type { Balance, Offer } from './contract';
import { expired, uuid } from './ticket';

export type Activation = { key: string; started: number; offer: Offer };

export function sameOffer(left: Offer, right: Offer) {
  return (
    left.id === right.id &&
    left.price_rub === right.price_rub &&
    left.checks === right.checks &&
    left.payment === right.payment
  );
}
export function parseActivation(raw: string | null): Activation | null {
  if (!raw) return null;
  try {
    const v: unknown = JSON.parse(raw);
    if (
      !object(v) ||
      !isOffer(v.offer) ||
      typeof v.key !== 'string' ||
      !uuid.test(v.key) ||
      typeof v.started !== 'number' ||
      !Number.isSafeInteger(v.started)
    )
      return null;
    return expired({ started: v.started })
      ? null
      : {
          key: v.key,
          started: v.started,
          offer: {
            id: v.offer.id,
            checks: v.offer.checks,
            price_rub: v.offer.price_rub,
            payment: v.offer.payment,
          },
        };
  } catch {
    return null;
  }
}

export function empty(b: Balance) {
  return b.free === 0 && b.paid === 0;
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
  if (expired(pending) || !before.offers.some((o) => sameOffer(o, pending.offer)))
    throw new Failure('invalid_pack');
  try {
    await api.pack(pending.key, pending.offer.id, signal);
  } catch (e) {
    if (codeOf(e) !== 'balance_remaining') throw e;
  }
  return api.balance(signal);
}
