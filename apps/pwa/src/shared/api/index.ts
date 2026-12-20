export const priceCategoryCodes = ['affordable', 'midrange', 'premium', 'luxury'] as const;
export type PriceCategory = (typeof priceCategoryCodes)[number];

export function isPriceCategory(value: unknown): value is PriceCategory {
  return priceCategoryCodes.some((option) => option === value);
}
