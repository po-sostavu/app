export const acceptedTypes = ['image/jpeg', 'image/png', 'image/webp'];
export const maxUpload = 960 * 1024;
export const maxSource = 12 * 1024 * 1024;

export class PhotoError extends Error {}

export function checkSource(size: number, type: string) {
  if (!acceptedTypes.includes(type))
    throw new PhotoError('Выберите фото в формате JPEG, PNG или WebP.');
  if (size > maxSource) throw new PhotoError('Фото больше 12 МБ. Выберите файл поменьше.');
  if (size <= 0) throw new PhotoError('Файл пуст. Выберите другое фото.');
}

export function dimensions(w: number, h: number, longEdge = 1800, crop = false) {
  if (w * h > 50000000)
    throw new PhotoError('Слишком большое разрешение. Обрежьте кадр до этикетки.');
  // A tight crop can lose the empty margins that met the API's 480 px minimum.
  const long = Math.max(w, h);
  const enlarge = crop && long >= 320 && long < 480 && Math.min(w, h) >= 200;
  const scale = enlarge ? 480 / long : Math.min(1, longEdge / long);
  const width = Math.round(w * scale);
  const height = Math.round(h * scale);
  if (Math.min(width, height) < 200 || Math.max(width, height) < 480)
    throw new PhotoError('Мало деталей. Сделайте снимок ближе, чтобы в кадр вошёл весь состав.');
  return { width, height };
}
