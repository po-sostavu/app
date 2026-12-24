import { object } from './contract';

export type CheckRef = Readonly<{ key: string; started: number }>;

export type Ticket = CheckRef &
  Readonly<{
    revision: string;
    accepted: boolean;
    source?: string;
    original?: CheckRef;
  }>;
export const lifetime = 24 * 60 * 60 * 1000;
export const uuid = /^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$/;

export function expired(ticket: Pick<Ticket, 'started'>, now = Date.now()) {
  return ticket.started > now || now - ticket.started >= lifetime;
}

export function originalRef(ticket: Ticket): CheckRef | undefined {
  if (ticket.source) return ticket.original;
  return { key: ticket.key, started: ticket.started };
}

export function parseTicket(raw: string | null, now = Date.now()): Ticket | null {
  if (!raw) return null;
  try {
    const v: unknown = JSON.parse(raw);
    if (
      !object(v) ||
      typeof v.key !== 'string' ||
      !uuid.test(v.key) ||
      typeof v.revision !== 'string' ||
      !uuid.test(v.revision) ||
      (v.source !== undefined &&
        (typeof v.source !== 'string' || !uuid.test(v.source) || v.source === v.key)) ||
      typeof v.started !== 'number' ||
      !Number.isSafeInteger(v.started) ||
      typeof v.accepted !== 'boolean'
    )
      return null;
    const ref = v.original;
    const original =
      v.source &&
      object(ref) &&
      typeof ref.key === 'string' &&
      uuid.test(ref.key) &&
      typeof ref.started === 'number' &&
      Number.isSafeInteger(ref.started) &&
      ref.started <= v.started &&
      !expired({ started: ref.started }, now)
        ? { key: ref.key, started: ref.started }
        : undefined;
    const ticket = {
      ...(original ? { original } : {}),
      ...(typeof v.source === 'string' ? { source: v.source } : {}),
      key: v.key,
      revision: v.revision,
      started: v.started,
      accepted: v.accepted,
    };
    return expired(ticket, now) ? null : ticket;
  } catch {
    return null;
  }
}

export function saveTicket(ticket: Ticket | null) {
  if (!ticket) return null;
  return JSON.stringify({
    key: ticket.key,
    source: ticket.source,
    original:
      ticket.source && ticket.original
        ? { key: ticket.original.key, started: ticket.original.started }
        : undefined,
    revision: ticket.revision,
    started: ticket.started,
    accepted: ticket.accepted,
  });
}
