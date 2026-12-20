import { describe, expect, it } from 'vitest';

import { compareNames, priceText } from './comparison';

describe('Сравнение двух шампуней', () => {
  it('сохраняет порядок и написание, не считает повтор ингредиента ещё одним отличием', () => {
    expect(
      compareNames(
        ['Aqua', 'Глицерин', 'Sodium Laureth Sulfate', 'ГЛИЦЕРИН'],
        ['глицерин', 'sodium  laureth sulfate', 'Betaine', 'betaine'],
      ),
    ).toEqual({
      shared: ['Глицерин', 'Sodium Laureth Sulfate'],
      original: ['Aqua'],
      alternative: ['Betaine'],
    });
  });
  it('сравнивает написание без предположений о химической эквивалентности', () => {
    expect(
      compareNames(['Water', 'SLES', 'CI 19140'], ['Aqua', 'Sodium Laureth Sulfate', 'CI 19141'])
        .shared,
    ).toEqual([]);
  });
  it('отличает подтверждённую цену от приблизительной и отсутствующей', () => {
    expect(priceText({ price_rub: 955, price_verified: false })).toBe('Около 955 ₽');
    expect(priceText({ price_rub: 1399, price_verified: true })).toMatch(/^1\s399 ₽$/);
    expect(priceText({ price_rub: null, price_verified: false })).toBe('Цена неизвестна');
  });
});
