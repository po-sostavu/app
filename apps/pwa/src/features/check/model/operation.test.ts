import { afterEach, describe, expect, it, vi } from 'vitest';

import { Failure, apiClient } from '../api/client';
import { isResult } from './contract';
import { collect, transmit } from './operation';
import { expired, parseTicket, saveTicket } from './ticket';

const ticket = {
  key: 'a5ceec01-bf21-4126-a6ca-16f18316e89c',
  revision: '7bfb957c-7f6d-4171-92e9-4198b86f5b5e',
  accepted: false,
  started: Date.now(),
};
const signal = new AbortController().signal;
const input = {
  preferences: 'Без отдушек',
  budget: ['affordable', 'premium'] as const,
  photo: new Blob(['image']),
};
const result = {
  verdict: 'unsuitable',
  conclusion: 'Этот шампунь вам не подходит.',
  reasons: [{ basis: 'listed', fact: 'Parfum', reason: 'Вы исключили отдушки.' }],
  summary: 'Моющая основа с отдушкой.',
  common_reasons: [{ fact: 'Parfum', reason: 'Отдушка придаёт аромат.' }],
  ingredients: [
    { name: 'Aqua', role: 'Основа.' },
    { name: 'Glycerin', role: 'Удерживает влагу.' },
    { name: 'Parfum', role: 'Отдушка.' },
  ],
  label: 'Aqua, Glycerin, Parfum',
  cautions: [],
  limitations: ['Концентрации не указаны.'],
  alternatives: [],
  incomplete: false,
};
const processing = () => Response.json({ state: 'processing' }, { status: 202 });
const failed = (code: string, status: number) => Response.json({ error: { code } }, { status });
const limits = () => Response.json({ free: 10, demo: 0, reset_at: '2027-01-01T00:00:00+03:00' });
afterEach(() => vi.useRealTimers());

describe('submit once and recover across a dropped response', () => {
  it('serializes only the current operation for this tab', () => {
    const rich = { ...ticket, ...input, ...result };
    expect(parseTicket(saveTicket(rich))).toEqual(ticket);
    expect(parseTicket(JSON.stringify({ ...ticket, key: '../../invalid' }))).toBeNull();
    expect(parseTicket(saveTicket(ticket), ticket.started + 86400000)).toBeNull();
    expect(expired(ticket, ticket.started + 86399999)).toBe(false);
  });
  it('accepts additive fields but not broken evidence or untrusted links', () => {
    expect(isResult({ ...result, newField: true })).toBe(true);
    expect(isResult({ ...result, verdict: 'novel' })).toBe(false);
    expect(isResult({ ...result, reasons: [] })).toBe(false);
    expect(isResult({ ...result, common_reasons: [{ fact: 'SLS', reason: 'Очищает.' }] })).toBe(
      false,
    );
    const card = {
      id: 1,
      title: 'Шампунь',
      shop: 'Магазин',
      volume_ml: 200,
      price_rub: null,
      stock: 'unknown',
      indexed: true,
      checked_on: '2026-12-10',
      fit: 'strong',
      reason: 'Удалось исключить отдушку.',
      fact: 'Отдушка не указана.',
      price_verified: false,
      components: ['Aqua'],
    };
    const check = (url: string) => isResult({ ...result, alternatives: [{ ...card, url }] });
    expect(check('https://www.letu.ru/product/item/1')).toBe(true);
    const neighbor = {
      ...card,
      url: 'https://www.letu.ru/product/item/1',
      price_rub: 1200,
      price_category: 'midrange',
      adjacent_category: true,
    };
    expect(isResult({ ...result, alternatives: [neighbor] })).toBe(true);
    for (const invalid of [
      { fit: 'partial' },
      { price_category: 'extra' },
      { price_rub: null },
      { price_category: undefined },
    ]) {
      expect(isResult({ ...result, alternatives: [{ ...neighbor, ...invalid }] })).toBe(false);
    }
    expect(check('javascript:alert(1)')).toBe(false);
    expect(check('https://www.letu.ru.evil.example/product/item/1')).toBe(false);
  });
  it('checks status first and never resends an accepted request', async () => {
    const transport = vi
      .fn<typeof fetch>()
      .mockRejectedValueOnce(new TypeError())
      .mockResolvedValueOnce(processing())
      .mockResolvedValueOnce(Response.json(result));
    const api = apiClient('/api', transport);
    const send = (key: string) => api.check(input, key, signal);
    await expect(transmit(ticket, false, signal, api, send)).rejects.toMatchObject({
      code: 'network',
    });
    await expect(transmit(ticket, true, signal, api, send)).resolves.toBeNull();
    await expect(collect(api, ticket, signal)).resolves.toEqual(result);
    expect(transport.mock.calls.map(([url, options]) => [url, options?.method])).toEqual([
      ['/api/v1/checks', 'POST'],
      ['/api/v1/checks/' + ticket.key, 'GET'],
      ['/api/v1/checks/' + ticket.key, 'GET'],
    ]);
  });
  it('reuses the original key after a gateway failure and confirmed missing reservation', async () => {
    const transport = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(new Response('<html>', { status: 502 }))
      .mockResolvedValueOnce(failed('result_not_found', 404))
      .mockResolvedValueOnce(failed('in_progress', 409));
    const api = apiClient('/api', transport);
    const send = (key: string) => api.check(input, key, signal);
    await expect(transmit(ticket, false, signal, api, send)).rejects.toBeInstanceOf(Failure);
    expect(await transmit(ticket, true, signal, api, send)).toBeNull();
    const posted = transport.mock.calls.filter(([, opt]) => opt?.method === 'POST');
    expect(posted.length).toBe(2);
    for (const [, options] of posted) {
      expect(options?.headers).toMatchObject({ 'Idempotency-Key': ticket.key, 'X-PoSostavu': '1' });
      expect(options?.cache).toBe('no-store');
      expect(options?.body).toBeInstanceOf(FormData);
      expect((options?.body as FormData).get('price_categories')).toBe('["affordable","premium"]');
      expect((options?.body as FormData).has('budget')).toBe(false);
    }
  });
  it('does not resubmit if session or result was lost after acceptance', async () => {
    const post = vi.fn();
    const api = apiClient('/api', async () => failed('result_not_found', 404));
    await expect(
      transmit({ ...ticket, accepted: true }, true, signal, api, post),
    ).rejects.toMatchObject({ code: 'result_not_found' });
    expect(post).not.toHaveBeenCalled();
  });
  it('does not proceed without an accepted cookie', async () => {
    const transport = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(failed('session_required', 401))
      .mockResolvedValueOnce(limits())
      .mockResolvedValueOnce(failed('session_required', 401));
    await expect(apiClient('/api', transport).open(signal)).rejects.toMatchObject({
      code: 'cookie',
    });
  });
  it.each([502, 503, 504, 200])('rejects HTML from a gateway with status %i', async (status) => {
    const api = apiClient('/api', async () => new Response('<html>', { status }));
    await expect(api.status(ticket.key, signal)).rejects.toMatchObject({ code: 'unconfirmed' });
  });
  it('accepts visible claims and rejects unsupported conclusions about a fragment', () => {
    const fragment = {
      ...result,
      partial_label: true,
      packaging_notes: [{ claim: 'Без отдушки', explanation: 'В составе указан Parfum.' }],
    };
    expect(isResult(fragment)).toBe(true);
    expect(isResult({ ...fragment, packaging_notes: [{ claim: 'Без отдушки' }] })).toBe(false);
    expect(isResult({ ...fragment, verdict: 'suitable' })).toBe(false);
    expect(
      isResult({ ...fragment, reasons: [{ ...result.reasons[0], basis: 'not_listed' }] }),
    ).toBe(false);
  });
  it('recovers a stalled balance read without sending a command', async () => {
    vi.useFakeTimers();
    const transport = vi
      .fn<typeof fetch>()
      .mockImplementationOnce(
        (_, options) =>
          new Promise((_, reject) =>
            options?.signal?.addEventListener('abort', () => reject(new TypeError())),
          ),
      )
      .mockResolvedValueOnce(limits());
    const balance = apiClient('/api', transport).balance(signal);
    await vi.advanceTimersByTimeAsync(9000);
    await expect(balance).resolves.toMatchObject({ free: 10 });
    expect(transport.mock.calls.map(([, options]) => options?.method)).toEqual(['GET', 'GET']);
  });
  it('stops a hanging request', async () => {
    vi.useFakeTimers();
    const api = apiClient(
      '/api',
      (_, options) =>
        new Promise((_, reject) =>
          options?.signal?.addEventListener('abort', () => reject(new TypeError())),
        ),
    );
    const done = expect(api.status(ticket.key, signal)).rejects.toMatchObject({ code: 'timeout' });
    await vi.advanceTimersByTimeAsync(18000);
    await done;
  });
  it('finishes polling without a false success', async () => {
    vi.useFakeTimers();
    const api = apiClient('/api', async () => processing());
    const done = expect(collect(api, ticket, signal)).rejects.toMatchObject({ code: 'timeout' });
    await vi.advanceTimersByTimeAsync(128000);
    await done;
  });
});
