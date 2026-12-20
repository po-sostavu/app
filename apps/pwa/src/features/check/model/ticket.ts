import { object } from './contract';

export type Ticket = Readonly<{
  key: string;
  revision: string;
  started: number;
  accepted: boolean;
  source?: string;
}>;
const lifetime = 24 * 60 * 60 * 1000;
export const uuid = /^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$/;

export function expired(ticket: Pick<Ticket, 'started'>, now = Date.now()) {
  return ticket.started > now || now - ticket.started >= lifetime;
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
    const ticket = {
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
    revision: ticket.revision,
    started: ticket.started,
    accepted: ticket.accepted,
  });
}
