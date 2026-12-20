import { describe, expect, it, vi } from 'vitest';

import { apiClient } from '../api/client';
import { activate, parseActivation } from './pack';
import { parseTicket, saveTicket } from './ticket';

const pending = { key: '0d5024a3-4f4a-4f48-b0d7-36bb07502d85', started: Date.now() };
const signal = new AbortController().signal;
const state = (free: number, demo: number) =>
  Response.json({ free, demo, reset_at: '2027-01-01T00:00:00+03:00' });

describe('current balance and recalculation', () => {
  it('ignores a historical activation response and reads the real balance', async () => {
    const send = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(state(0, 0))
      .mockResolvedValueOnce(state(0, 20))
      .mockResolvedValueOnce(state(0, 19));
    const result = await activate(apiClient('/api', send), pending, signal);
    expect(result.demo).toBe(19);
    expect(send.mock.calls.map(([url]) => url)).toEqual([
      '/api/v1/limits',
      '/api/v1/demo-packs',
      '/api/v1/limits',
    ]);
  });
  it('reconciles an accepted activation without another POST', async () => {
    const send = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(state(0, 0))
      .mockRejectedValueOnce(new TypeError())
      .mockResolvedValueOnce(state(0, 20));
    const api = apiClient('/api', send);
    await expect(activate(api, pending, signal)).rejects.toMatchObject({ code: 'network' });
    const result = await activate(api, pending, signal);
    expect(result.demo).toBe(20);
    expect(send.mock.calls.filter(([, opt]) => opt?.method === 'POST')).toHaveLength(1);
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
  it('uses the owner receipt and sends only the updated inputs, without a photo', async () => {
    const send = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(Response.json({ state: 'processing' }, { status: 202 }));
    const api = apiClient('/api', send);
    const current = {
      ...pending,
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
