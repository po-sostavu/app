import { describe, expect, it } from 'vitest';

import { adjust, fullFrame, usable } from './crop';

const source = { width: 1400, height: 2100 };
const full = fullFrame(source);
const crop = { x: 90, y: 130, width: 800, height: 1200 };

describe('выделение состава на исходной этикетке', () => {
  it('перемещает рамку целиком и удерживает её внутри снимка', () => {
    expect(adjust(source, crop, 'move', -1000, -180)).toEqual({ ...crop, x: 0, y: 0 });
    expect(adjust(source, crop, 'move', 900, 999)).toEqual({ ...crop, x: 600, y: 900 });
    expect(adjust(source, full, 'move', 900, 999)).toEqual(full);
  });
  it('сохраняет противоположный угол и округляет до пикселя', () => {
    expect(adjust(source, crop, 'nw', -100, 25.8)).toEqual({
      x: 0,
      y: 156,
      width: 890,
      height: 1174,
    });
    expect(adjust(source, crop, 'ne', 50, -200)).toEqual({ x: 90, y: 0, width: 850, height: 1330 });
    expect(adjust(source, crop, 'sw', 115, 800)).toEqual({
      x: 205,
      y: 130,
      width: 685,
      height: 1970,
    });
    expect(adjust(source, crop, 'se', 1000, -25)).toEqual({
      x: 90,
      y: 130,
      width: 1310,
      height: 1175,
    });
  });
  it('разрешает плотную обрезку этикетки с читаемыми строками', () => {
    const label = { x: 0, y: 0, width: 440, height: 204 };
    expect(usable({ width: 490, height: 650 }, label)).toBe(true);
    expect(usable(source, { ...label, width: 319 })).toBe(false);
    expect(usable(source, { ...label, height: 199 })).toBe(false);
    expect(usable(label, label)).toBe(false);
  });
  it('не пропускает вырожденную область и слишком мелкую надпись', () => {
    const tiny = adjust(source, crop, 'nw', 2000, 3000);
    expect(tiny).toEqual({ x: 889, y: 1329, width: 1, height: 1 });
    for (const bad of [
      tiny,
      { ...crop, x: -1 },
      { ...crop, y: 1000 },
      { ...crop, width: 199 },
      { ...crop, height: NaN },
      { ...crop, x: 0.1 },
    ])
      expect(usable(source, bad)).toBe(false);
    expect(usable(source, fullFrame({ width: 480, height: 200 }))).toBe(true);
    expect(usable(source, fullFrame({ width: 200, height: 480 }))).toBe(true);
    expect(usable(source, fullFrame({ width: 200, height: 2100 }))).toBe(false);
  });
});
