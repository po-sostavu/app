import { describe, expect, it, vi } from 'vitest';

import { apiClient } from '../api/client';
import { readBalance } from './contract';
import { activate, parseActivation } from './pack';
import { parseTicket, saveTicket } from './ticket';

const offer = { id: 'checks-20-v1', checks: 20, price_rub: 199, payment: 'test' } as const;
const pending = { offer, key: '0d5024a3-4f4a-4f48-b0d7-36bb07502d85', started: Date.now() };
const signal = new AbortController().signal;
const state = (free: number, demo: number) =>
  Response.json({ free, demo, paid: demo, offers: [offer], reset_at: '2027-01-01T00:00:00+03:00' });

describe('current balance and recalculation', () => {
  it('не показывает гостю даже ошибочно возвращённые предложения', () => {
    expect(
      readBalance({
        guest: true,
        free: 10,
        paid: 5,
        offers: [offer],
        reset_at: '2027-01-01T00:00:00+03:00',
      }),
    ).toMatchObject({ guest: true, free: 0, paid: 0, offers: [] });
  });
  it('ignores a historical activation response and reads the real balance', async () => {
    const send = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(state(0, 0))
      .mockResolvedValueOnce(state(0, 20))
      .mockResolvedValueOnce(state(0, 19));
    const result = await activate(apiClient('/api', send), pending, signal);
    expect(result.paid).toBe(19);
    expect(JSON.parse(String(send.mock.calls[1]?.[1]?.body))).toEqual({ offer_id: offer.id });
    expect(send.mock.calls.map(([url]) => url)).toEqual([
      '/api/v1/limits',
      '/api/v1/packs',
      '/api/v1/limits',
    ]);
  });
  it('покупает пакет при двух ненулевых остатках', async () => {
    const send = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(state(8, 15))
      .mockResolvedValueOnce(state(8, 35))
      .mockResolvedValueOnce(state(8, 35));
    const result = await activate(apiClient('/api', send), pending, signal);
    expect(result).toMatchObject({ free: 8, paid: 35 });
    expect(send.mock.calls[1]?.[1]?.method).toBe('POST');
  });
  it('после обрыва подтверждает свой ключ даже при положительном остатке', async () => {
    const send = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(state(2, 10))
      .mockRejectedValueOnce(new TypeError())
      .mockResolvedValueOnce(state(1, 35))
      .mockResolvedValueOnce(state(2, 30))
      .mockResolvedValueOnce(state(1, 35));
    const api = apiClient('/api', send);
    await expect(activate(api, pending, signal)).rejects.toMatchObject({ code: 'network' });
    const result = await activate(api, pending, signal);
    expect(result).toMatchObject({ free: 1, paid: 35 });
    const requests = send.mock.calls.filter(([, opt]) => opt?.method === 'POST');
    expect(requests).toHaveLength(2);
    for (const [, opt] of requests)
      expect(opt?.headers).toMatchObject({ 'Idempotency-Key': pending.key });
  });
  it.each(['balance_full', 'balance_remaining'])('не считает отказ %s покупкой', async (code) => {
    const send = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(state(3, 10))
      .mockResolvedValueOnce(Response.json({ error: { code } }, { status: 409 }));
    await expect(activate(apiClient('/api', send), pending, signal)).rejects.toMatchObject({
      code,
    });
  });
  it('preserves the pending key after a gateway failure and rejects expired state', async () => {
    const send = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(state(0, 0))
      .mockResolvedValueOnce(new Response('', { status: 503 }))
      .mockResolvedValueOnce(state(0, 0))
      .mockResolvedValueOnce(state(0, 20))
      .mockResolvedValueOnce(state(0, 20));
    const api = apiClient('/api', send);
    await expect(activate(api, pending, signal)).rejects.toMatchObject({ code: 'unconfirmed' });
    const restored = parseActivation(JSON.stringify(pending));
    expect(restored).toEqual(pending);
    await activate(api, restored!, signal);
    const posts = send.mock.calls.filter(([, opt]) => opt?.method === 'POST');
    expect(posts).toHaveLength(2);
    for (const [, opt] of posts)
      expect(opt?.headers).toMatchObject({ 'Idempotency-Key': pending.key });
    expect(parseActivation(JSON.stringify({ ...pending, started: 0 }))).toBeNull();
  });
  it('не подтверждает изменившуюся цену, другой пакет и оплату вне пробного режима', async () => {
    for (const changed of [
      { price_rub: 210 },
      { id: 'other' },
      { checks: 5 },
      { payment: 'live' },
    ]) {
      const send = vi.fn<typeof fetch>().mockResolvedValueOnce(
        Response.json({
          free: 0,
          paid: 0,
          reset_at: '2027-01-01T00:00:00+03:00',
          offers: [{ ...offer, ...changed }],
        }),
      );
      await expect(activate(apiClient('/api', send), pending, signal)).rejects.toMatchObject({
        code: 'invalid_pack',
      });
      expect(send).toHaveBeenCalledTimes(1);
    }
    expect(
      parseActivation(JSON.stringify({ ...pending, offer: { ...offer, payment: 'live' } })),
    ).toBeNull();
  });
  it('принимает старый баланс без покупки и не суммирует два имени одного остатка', () => {
    const before = { free: 10, demo: 5, reset_at: '2027-01-01T00:00:00+03:00' };
    expect(readBalance(before)).toEqual({
      free: 10,
      paid: 5,
      reset_at: before.reset_at,
      offers: [],
    });
    expect(readBalance({ ...before, paid: 5, offers: [offer] })?.paid).toBe(5);
    expect(readBalance({ ...before, paid: 3 })).toBeNull();
    expect(readBalance({ ...before, demo: 32767 })?.paid).toBe(32767);
    expect(readBalance({ ...before, demo: 32768 })).toBeNull();
    expect(readBalance({ ...before, paid: 5, offers: [offer, offer] })?.offers).toEqual([]);
  });
  it('uses the owner receipt and sends only the updated inputs, without a photo', async () => {
    const send = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(Response.json({ state: 'processing' }, { status: 202 }));
    const api = apiClient('/api', send);
    const current = {
      key: pending.key,
      started: pending.started,
      source: crypto.randomUUID(),
      revision: crypto.randomUUID(),
      accepted: false,
    };
    expect(parseTicket(saveTicket(current))).toEqual(current);
    await api.recalculate(
      { preferences: 'Нужен глицерин', budget: [] },
      current.source,
      current.key,
      signal,
    );
    const [url, opt] = send.mock.calls[0]!;
    expect(url).toBe('/api/v1/recalculations');
    expect(opt?.headers).toMatchObject({ 'Idempotency-Key': current.key });
    expect(JSON.parse(String(opt?.body))).toEqual({
      source_key: current.source,
      preferences: 'Нужен глицерин',
      price_categories: [],
    });
  });
});
