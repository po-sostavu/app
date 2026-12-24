import { describe, expect, it, vi } from 'vitest';

import { record } from './index';
import type { Interaction } from './index';

describe('События интерфейса', () => {
  it('передаёт только оценки по шкалам опроса', () => {
    const observe = vi.fn();
    const answers = {
      kind: 'feedback_submitted',
      nps: 0,
      csat: 4,
      ces: 5,
      preferences: 'лишнее поле',
    } as const;
    record(answers, { observe });
    record({ ...answers, ces: 0 }, { observe });
    record({ ...answers, nps: 11 }, { observe });
    expect(observe).toHaveBeenCalledTimes(1);
    expect(observe.mock.calls[0]?.[0]).not.toHaveProperty('preferences');
  });
  it('передаёт только позицию и код действия при переходе в магазин', () => {
    const observe = vi.fn<(interaction: Interaction) => void>();
    const link = { kind: 'store_opened', position: 2, extra: 'внутреннее поле' } as const;
    record(link, { observe });
    record(link, { observe });
    expect(observe.mock.calls[0]?.[0]).toStrictEqual({
      kind: 'store_opened',
      position: 2,
      source: 'pwa',
      version: 1,
      eventId: expect.any(String),
    });
    expect(observe.mock.calls[0]?.[0].eventId).not.toEqual(observe.mock.calls[1]?.[0].eventId);
  });

  it('оставляет видимым пустой результат и отбрасывает некорректные данные', () => {
    const observe = vi.fn();
    record({ kind: 'alternatives_viewed', count: 0 }, { observe });
    record({ kind: 'compared', position: 0 }, { observe });
    record({ kind: 'alternatives_viewed', count: 4 }, { observe });
    expect(observe).toHaveBeenCalledTimes(1);
    expect(observe).toHaveBeenCalledWith(expect.objectContaining({ count: 0 }));
  });

  it('не прерывает работу, если получателя нет или он недоступен', () => {
    expect(() => record({ kind: 'photo_submitted' })).not.toThrow();
    expect(() =>
      record(
        { kind: 'trial_pack_requested' },
        {
          observe() {
            throw new Error();
          },
        },
      ),
    ).not.toThrow();
  });
});
