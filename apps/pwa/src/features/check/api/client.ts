import type { PriceCategory } from '@/shared/api';

import { isResult, object, readBalance } from '../model/contract';
import type { Balance, Result } from '../model/contract';

export type Input = { preferences: string; budget: readonly PriceCategory[] };
export type Upload = Input & { photo: Blob };
export type Reply = Result | null;

const problems = [
  'bad_request',
  'invalid_key',
  'session_required',
  'login_required',
  'origin_denied',
  'key_conflict',
  'balance_remaining',
  'balance_full',
  'invalid_pack',
  'invalid_profile',
  'in_progress',
  'operation_busy',
  'unknown_outcome',
  'result_not_found',
  'limit_exhausted',
  'common_unavailable',
  'invalid_photo',
  'unreadable_label',
  'capacity_full',
  'analysis_invalid',
  'processing_failed',
  'provider_unavailable',
  'payload_too_large',
  'dependency_unavailable',
  'service_unavailable',
  'request_timeout',
] as const;
export type Problem =
  | (typeof problems)[number]
  | 'network'
  | 'timeout'
  | 'unconfirmed'
  | 'unsupported'
  | 'cookie'
  | 'offline'
  | 'cancelled'
  | 'changed';
export class Failure extends Error {
  readonly code: Problem;
  constructor(code: Problem) {
    super(code);
    this.code = code;
  }
}

export function codeOf(error: unknown): Problem {
  return error instanceof Failure ? error.code : 'unconfirmed';
}

export function apiClient(base: string, transport: typeof fetch = fetch) {
  const prefix = base.replace(/\/$/, '') + '/v1';
  async function request(
    path: string,
    method: 'POST' | 'GET',
    signal: AbortSignal,
    body?: FormData | string,
    key?: string,
  ) {
    const headers: Record<string, string> = { Accept: 'application/json' };
    if (method === 'POST') headers['X-PoSostavu'] = '1';
    if (key) headers['Idempotency-Key'] = key;
    if (typeof body === 'string') headers['Content-Type'] = 'application/json';
    const controller = new AbortController();
    const abort = () => controller.abort();
    if (signal.aborted) throw new Failure('cancelled');
    signal.addEventListener('abort', abort, { once: true });
    const timer = setTimeout(
      abort,
      method === 'GET' ? 9000 : body instanceof FormData ? 30000 : 18000,
    );
    try {
      const response = await transport(prefix + path, {
        method,
        headers,
        credentials: 'same-origin',
        cache: 'no-store',
        redirect: 'error',
        signal: controller.signal,
        body,
      });
      if (!response.headers.get('Content-Type')?.toLowerCase().startsWith('application/json'))
        throw new Failure('unconfirmed');
      const data: unknown = await response.json();
      if (!response.ok) {
        const cause = object(data) && object(data.error) ? data.error.code : null;
        if (response.status === 404 && cause === 'not_found') throw new Failure('unsupported');
        const code = problems.find((item) => item === cause);
        throw new Failure(code ?? 'unconfirmed');
      }
      return { status: response.status, data };
    } catch (error) {
      if (signal.aborted) throw new Failure('cancelled');
      if (controller.signal.aborted) throw new Failure('timeout');
      if (error instanceof Failure) throw error;
      throw new Failure(error instanceof SyntaxError ? 'unconfirmed' : 'network');
    } finally {
      clearTimeout(timer);
      signal.removeEventListener('abort', abort);
    }
  }

  // Only retry reads within their original 18-second budget.
  async function read(path: string, signal: AbortSignal) {
    try {
      return await request(path, 'GET', signal);
    } catch (error) {
      if (codeOf(error) !== 'timeout' || signal.aborted) throw error;
      return request(path, 'GET', signal);
    }
  }

  async function balance(signal: AbortSignal): Promise<Balance> {
    const { status, data } = await read('/limits', signal);
    const current = readBalance(data);
    if (status !== 200 || !current) throw new Failure('unconfirmed');
    return current;
  }

  async function open(signal: AbortSignal, onMissing?: () => void) {
    try {
      return await balance(signal);
    } catch (e) {
      if (codeOf(e) !== 'session_required') throw e;
    }
    if (signal.aborted) throw new Failure('cancelled');
    onMissing?.();
    const { status, data } = await request('/session', 'POST', signal);
    if (status !== 200 || !readBalance(data)) throw new Failure('unconfirmed');
    try {
      return await balance(signal);
    } catch (e) {
      if (codeOf(e) === 'session_required') throw new Failure('cookie');
      throw e;
    }
  }

  async function readReply(response: ReturnType<typeof request>): Promise<Reply> {
    try {
      const { status, data } = await response;
      if (status === 202 && object(data) && data.state === 'processing') return null;
      if (status === 200 && isResult(data)) return data;
      throw new Failure('unconfirmed');
    } catch (e) {
      if (codeOf(e) === 'in_progress') return null;
      throw e;
    }
  }

  return {
    balance,
    open,
    async pack(key: string, offerID: string, signal: AbortSignal) {
      const { status, data } = await request(
        '/packs',
        'POST',
        signal,
        JSON.stringify({ offer_id: offerID }),
        key,
      );
      if (status !== 200 || !readBalance(data)) throw new Failure('unconfirmed');
    },
    recalculate(input: Input, source: string, key: string, signal: AbortSignal) {
      const body = JSON.stringify({
        source_key: source,
        preferences: input.preferences,
        price_categories: input.budget,
      });
      return readReply(request('/recalculations', 'POST', signal, body, key));
    },
    check(input: Upload, key: string, signal: AbortSignal) {
      const form = new FormData();
      form.set('photo', input.photo, 'label.jpg');
      form.set('preferences', input.preferences);
      form.set('price_categories', JSON.stringify(input.budget));
      return readReply(request('/checks', 'POST', signal, form, key));
    },
    status(key: string, signal: AbortSignal) {
      return readReply(read('/checks/' + encodeURIComponent(key), signal));
    },
  };
}
