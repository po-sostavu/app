import type { Reply, apiClient } from '../api/client';
import { Failure, codeOf } from '../api/client';
import { expired } from './ticket';
import type { Ticket } from './ticket';

type Api = ReturnType<typeof apiClient>;

function delay(ms: number, signal: AbortSignal) {
  return new Promise<void>((resolve, reject) => {
    const cancel = () => {
      clearTimeout(handle);
      reject(new Failure('cancelled'));
    };
    const handle = setTimeout(() => {
      signal.removeEventListener('abort', cancel);
      resolve();
    }, ms);
    if (signal.aborted) cancel();
    else signal.addEventListener('abort', cancel, { once: true });
  });
}

// Only reads are repeated. The first request after a reload is always a GET.
export async function collect(api: Api, ticket: Ticket, signal: AbortSignal) {
  const deadline = Date.now() + 125000;
  do {
    if (expired(ticket)) throw new Failure('result_not_found');
    const result = await api.status(ticket.key, signal);
    if (result) return result;
    await delay(1200, signal);
  } while (Date.now() < deadline);
  throw new Failure('timeout');
}

export async function transmit(
  ticket: Ticket,
  repeat: boolean,
  signal: AbortSignal,
  api: Api,
  post: (key: string) => Promise<Reply>,
) {
  if (expired(ticket)) throw new Failure('result_not_found');
  if (repeat || ticket.accepted) {
    try {
      return await api.status(ticket.key, signal);
    } catch (e) {
      // A previous POST might have succeeded even if no response arrived.
      // Resend only when there is no reservation and we still have the same input.
      if (ticket.accepted || codeOf(e) !== 'result_not_found') throw e;
    }
  }
  if (signal.aborted) throw new Failure('cancelled');
  return post(ticket.key);
}
