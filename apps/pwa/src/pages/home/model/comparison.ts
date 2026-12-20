function byName(values: string[]) {
  const unique = new Map<string, string>();
  for (const name of values) {
    const key = name.normalize().trim().replace(/\s+/gu, ' ').toLowerCase();
    if (key && !unique.has(key)) unique.set(key, name);
  }
  return unique;
}

export function compareNames(original: string[], alternative: string[]) {
  const a = byName(original);
  const b = byName(alternative);
  const select = (from: Map<string, string>, other: Map<string, string>, shared = false) =>
    Array.from(from)
      .filter(([name]) => other.has(name) === shared)
      .map(([, value]) => value);
  return { shared: select(a, b, true), original: select(a, b), alternative: select(b, a) };
}

export function unitPriceText(price: number, volume: number) {
  const unit = Math.round((price * 100) / volume);
  return '≈ ' + unit.toLocaleString('ru-RU') + ' ₽ за 100 мл';
}

export function priceText({
  price_rub,
  price_verified,
}: {
  price_rub: number | null;
  price_verified: boolean;
}) {
  if (price_rub === null) return 'Цена неизвестна';
  return (price_verified ? '' : 'Около ') + price_rub.toLocaleString('ru-RU') + ' ₽';
}
