import type { ImageRegion, ImageSize } from '@/shared/image';

import { dimensions } from './photo';

export type Handle = 'nw' | 'ne' | 'sw' | 'se' | 'move';

export function fullFrame({ width, height }: ImageSize): ImageRegion {
  return { x: 0, y: 0, width, height };
}

export function sameFrame(a: ImageRegion, b: ImageRegion) {
  return a.x === b.x && a.y === b.y && a.width === b.width && a.height === b.height;
}

export function usable(frame: ImageSize, { x, y, width, height }: ImageRegion) {
  if (
    ![x, y, width, height].every(Number.isSafeInteger) ||
    x < 0 ||
    y < 0 ||
    x + width > frame.width ||
    y + height > frame.height
  )
    return false;
  try {
    dimensions(width, height, 1800, width < frame.width || height < frame.height);
    return true;
  } catch {
    return false;
  }
}

function clamp(value: number, min: number, max: number) {
  return Math.min(max, Math.max(min, Math.round(value)));
}

// Drag distances refer to the original image, independent of screen rotation
// or the dimensions of a previously exported preview.
export function adjust(
  frame: ImageSize,
  box: ImageRegion,
  handle: Handle,
  dx: number,
  dy: number,
): ImageRegion {
  if (handle === 'move') {
    return {
      ...box,
      x: clamp(box.x + dx, 0, frame.width - box.width),
      y: clamp(box.y + dy, 0, frame.height - box.height),
    };
  }
  const right = box.x + box.width;
  const bottom = box.y + box.height;
  const x = handle.endsWith('w') ? clamp(box.x + dx, 0, right - 1) : box.x;
  const y = handle.startsWith('n') ? clamp(box.y + dy, 0, bottom - 1) : box.y;
  return {
    x,
    y,
    width: (handle.endsWith('e') ? clamp(right + dx, x + 1, frame.width) : right) - x,
    height: (handle.startsWith('s') ? clamp(bottom + dy, y + 1, frame.height) : bottom) - y,
  };
}
