import type { ImageSize } from '@/shared/image';

import { object } from './contract';
import { expired } from './ticket';
import type { CheckRef } from './ticket';

export type LabelFrame = ImageSize & Readonly<{ blob: Blob }>;

export function savedFrame(raw: unknown, ref: CheckRef, now = Date.now()): LabelFrame | null {
  if (
    expired(ref, now) ||
    !object(raw) ||
    raw.started !== ref.started ||
    !(raw.blob instanceof Blob) ||
    !raw.blob.size ||
    !['image/jpeg', 'image/png', 'image/webp'].includes(raw.blob.type) ||
    typeof raw.width !== 'number' ||
    typeof raw.height !== 'number' ||
    !Number.isSafeInteger(raw.width) ||
    !Number.isSafeInteger(raw.height) ||
    raw.width <= 0 ||
    raw.height <= 0 ||
    raw.width * raw.height > 50000000
  )
    return null;
  return { blob: raw.blob, width: raw.width, height: raw.height };
}
