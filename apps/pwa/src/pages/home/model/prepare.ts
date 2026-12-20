import type { LabelFrame, LabelPhoto } from '@/features/check';

import { PhotoError, checkSource, dimensions, maxUpload } from './photo';

function jpeg(canvas: HTMLCanvasElement, quality: number) {
  return new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', quality));
}

async function encodeUpload(
  source: HTMLImageElement | HTMLCanvasElement,
  w: number,
  h: number,
): Promise<LabelFrame> {
  const canvas = document.createElement('canvas');
  const ctx = canvas.getContext('2d', { alpha: false });
  if (!ctx) throw new PhotoError('Браузер не смог подготовить снимок. Попробуйте другое фото.');
  try {
    for (const side of [1800, 1440, 1120]) {
      const { width, height } = dimensions(w, h, side);
      canvas.width = width;
      canvas.height = height;
      ctx.fillStyle = '#fff';
      ctx.fillRect(0, 0, width, height);
      ctx.imageSmoothingQuality = 'high';
      ctx.drawImage(source, 0, 0, width, height);
      for (const quality of [0.94, 0.85, 0.76]) {
        const blob = await jpeg(canvas, quality);
        if (blob && blob.type === 'image/jpeg' && blob.size && blob.size <= maxUpload)
          return { blob, width, height };
      }
    }
    throw new PhotoError('Снимок не удалось уменьшить. Обрежьте кадр до этикетки.');
  } finally {
    canvas.width = canvas.height = 0;
  }
}

export async function capturePhoto(video: HTMLVideoElement): Promise<LabelPhoto> {
  const { videoWidth: width, videoHeight: height } = video;
  dimensions(width, height);
  const frame = document.createElement('canvas');
  frame.width = width;
  frame.height = height;
  try {
    const ctx = frame.getContext('2d');
    if (!ctx) throw new PhotoError('Не удалось получить кадр с камеры.');
    // Freeze the frame before the camera closes. The preview and the upload
    // must always come from the same exposure.
    ctx.drawImage(video, 0, 0);
    const upload = await encodeUpload(frame, width, height);
    if (upload.width === width && upload.height === height) return { original: upload, upload };
    const blob = await jpeg(frame, 0.95);
    if (!blob?.size) throw new PhotoError('Не удалось сохранить снимок. Попробуйте ещё раз.');
    return { original: { blob, width, height }, upload };
  } finally {
    frame.width = frame.height = 0;
  }
}

export async function preparePhoto(file: File): Promise<LabelPhoto> {
  checkSource(file.size, file.type);
  const blob = file.slice(0, file.size, file.type);
  const img = new Image();
  const url = URL.createObjectURL(blob);
  try {
    img.src = url;
    await img.decode();
    const { naturalWidth: width, naturalHeight: height } = img;
    const upload = await encodeUpload(img, width, height);
    return { original: { blob, width, height }, upload };
  } finally {
    URL.revokeObjectURL(url);
  }
}
