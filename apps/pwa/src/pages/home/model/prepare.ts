import type { LabelPhoto } from '@/features/check';

import { PhotoError, checkSource, dimensions, maxUpload } from './photo';

export async function encodePhoto(
  source: HTMLImageElement | HTMLVideoElement,
  w: number,
  h: number,
): Promise<LabelPhoto> {
  const canvas = document.createElement('canvas');
  const ctx = canvas.getContext('2d', { alpha: false });
  if (!ctx) throw new PhotoError('Браузер не смог подготовить снимок. Попробуйте другое фото.');
  const snapshot = source instanceof HTMLVideoElement ? document.createElement('canvas') : null;
  try {
    if (snapshot) {
      snapshot.width = w;
      snapshot.height = h;
      const frame = snapshot.getContext('2d');
      if (!frame) throw new PhotoError('Не удалось получить кадр с камеры.');
      frame.drawImage(source, 0, 0);
    }
    for (const side of [1800, 1440, 1120]) {
      const { width, height } = dimensions(w, h, side);
      canvas.width = width;
      canvas.height = height;
      ctx.fillStyle = '#fff';
      ctx.fillRect(0, 0, width, height);
      ctx.imageSmoothingQuality = 'high';
      ctx.drawImage(snapshot ?? source, 0, 0, width, height);
      for (const quality of [0.94, 0.85, 0.76]) {
        const blob = await new Promise<Blob | null>((resolve) =>
          canvas.toBlob(resolve, 'image/jpeg', quality),
        );
        if (blob && blob.type === 'image/jpeg' && blob.size && blob.size <= maxUpload)
          return { blob, width, height };
      }
    }
    throw new PhotoError('Снимок не удалось уменьшить. Обрежьте кадр до этикетки.');
  } finally {
    canvas.width = canvas.height = 0;
    if (snapshot) snapshot.width = snapshot.height = 0;
  }
}

export async function preparePhoto(file: File) {
  checkSource(file.size, file.type);
  const img = new Image();
  const url = URL.createObjectURL(file);
  try {
    img.src = url;
    await img.decode();
    return await encodePhoto(img, img.naturalWidth, img.naturalHeight);
  } finally {
    URL.revokeObjectURL(url);
  }
}
