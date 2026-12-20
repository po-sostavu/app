import { describe, expect, it } from 'vitest';

import { PhotoError, checkSource, dimensions, maxSource } from './photo';

describe('фото этикетки', () => {
  it('принимает только изображение в пределах локального ограничения', () => {
    for (const type of ['image/png', 'image/jpeg', 'image/webp'])
      expect(() => checkSource(maxSource, type)).not.toThrow();
    for (const size of [0, maxSource + 1])
      expect(() => checkSource(size, 'image/jpeg')).toThrow(PhotoError);
    expect(() => checkSource(100, 'image/svg+xml')).toThrow(PhotoError);
  });
  it('сохраняет пропорции без увеличения и учитывает ориентацию', () => {
    expect(dimensions(6000, 4000)).toEqual({ width: 1800, height: 1200 });
    expect(dimensions(2000, 3000)).toEqual({ width: 1200, height: 1800 });
    expect(dimensions(480, 200)).toEqual({ width: 480, height: 200 });
    for (const [w, h] of [
      [100, 800],
      [1800, 48000],
      [479, 479],
      [12000, 500],
    ] as const)
      expect(() => dimensions(w, h)).toThrow(PhotoError);
  });
});
