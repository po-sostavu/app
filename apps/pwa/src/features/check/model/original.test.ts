import { describe, expect, it } from 'vitest';

import { savedFrame } from './original';
import { lifetime, originalRef, parseTicket, saveTicket } from './ticket';

const first = {
  key: 'a5ceec01-bf21-4126-a6ca-16f18316e89c',
  revision: '7bfb957c-7f6d-4171-92e9-4198b86f5b5e',
  started: 1000,
  accepted: true,
};
const second = {
  ...first,
  key: 'cf5946ef-e6b0-4a81-ac17-08dd417a3761',
  source: first.key,
  original: originalRef(first),
  started: 2000,
};
const frame = { blob: new Blob(['photo'], { type: 'image/jpeg' }), width: 800, height: 600 };

describe('Исходное фото текущей проверки', () => {
  it('показывает только кадр нужной проверки в течение суток', () => {
    const saved = { ...frame, started: first.started };
    expect(savedFrame(saved, first, first.started + lifetime - 1)).toEqual(frame);
    expect(savedFrame(saved, first, first.started + lifetime)).toBeNull();
    expect(savedFrame(saved, second, second.started)).toBeNull();
    expect(savedFrame({ ...saved, width: 0 }, first, first.started)).toBeNull();
    expect(savedFrame({ ...saved, blob: new Blob([]) }, first, first.started)).toBeNull();
  });

  it('после нескольких пересчётов сохраняет в квитанции только ссылку на первый кадр', () => {
    const third = {
      ...second,
      key: '7e996355-f5e2-4650-b36d-16a455c71def',
      source: second.key,
      original: originalRef(second),
      started: 3000,
    };
    const saved = saveTicket({ ...third, original: { ...first, ...frame } });
    expect(JSON.parse(saved ?? 'null')).toEqual({
      ...third,
      original: { key: first.key, started: first.started },
    });
    expect(parseTicket(saved, third.started)).toEqual(third);
    expect(parseTicket(saved, first.started + lifetime)).toEqual({ ...third, original: undefined });
  });

  it('открывает пересчёт без фото, если ссылки нет или она повреждена', () => {
    for (const original of [undefined, { ...first, key: 'invalid' }, { ...first, started: 3000 }]) {
      const saved = JSON.stringify({ ...second, original });
      expect(parseTicket(saved, 4000)).toEqual({ ...second, original: undefined });
    }
  });
});
