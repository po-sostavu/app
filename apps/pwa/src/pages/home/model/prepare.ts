import type { LabelFrame, LabelPhoto } from '@/features/check';

import type { ImageRegion } from '@/shared/image';

import { fullFrame, sameFrame, usable } from './crop';
import { PhotoError, checkSource, dimensions, maxUpload } from './photo';

function jpeg(canvas: HTMLCanvasElement, quality: number) {
  return new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', quality));
}

async function encodeUpload(
  source: HTMLImageElement | HTMLCanvasElement,
  region: ImageRegion,
  crop = false,
): Promise<LabelFrame> {
  const canvas = document.createElement('canvas');
  const ctx = canvas.getContext('2d', { alpha: false });
  if (!ctx) throw new PhotoError('Браузер не смог подготовить снимок. Попробуйте другое фото.');
  try {
    for (const side of [1800, 1440, 1120]) {
      const { width, height } = dimensions(region.width, region.height, side, crop);
      canvas.width = width;
      canvas.height = height;
      ctx.fillStyle = '#fff';
      ctx.fillRect(0, 0, width, height);
      ctx.imageSmoothingQuality = 'high';
      ctx.drawImage(source, region.x, region.y, region.width, region.height, 0, 0, width, height);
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
    const upload = await encodeUpload(frame, fullFrame(frame));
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
  // A camera picker can revoke its temporary file before the result arrives.
  const blob = new Blob([await file.arrayBuffer()], { type: file.type });
  const img = new Image();
  const url = URL.createObjectURL(blob);
  try {
    img.src = url;
    await img.decode();
    const { naturalWidth: width, naturalHeight: height } = img;
    const upload = await encodeUpload(img, fullFrame({ width, height }));
    return { original: { blob, width, height }, upload };
  } finally {
    URL.revokeObjectURL(url);
  }
}

export async function cropPhoto(
  photo: LabelPhoto,
  region: ImageRegion,
  image: HTMLImageElement,
): Promise<LabelPhoto> {
  const { original } = photo;
  const full = fullFrame(original);
  if (sameFrame(region, photo.crop ?? full)) return photo;
  if (!usable(original, region))
    throw new PhotoError('Расширьте рамку, чтобы текст можно было прочитать.');
  await image.decode();
  if (image.naturalWidth !== original.width || image.naturalHeight !== original.height)
    throw new PhotoError('Снимок изменился. Откройте его заново.');
  const upload = await encodeUpload(image, region, !sameFrame(region, full));
  return { original, upload, crop: sameFrame(region, full) ? undefined : region };
}
