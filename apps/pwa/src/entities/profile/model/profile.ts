import { isPriceCategory, priceCategoryCodes } from '@/shared/api';
import type { PriceCategory } from '@/shared/api';

export const budgetOptions = priceCategoryCodes;
export type Budget = readonly PriceCategory[];
export type Preferences = { preferences: string; budget: Budget };
export type Profile = Preferences & { revision: string };

export const maxPreferences = 500;

export const categoryLabels: Record<PriceCategory, string> = {
  affordable: 'Доступный',
  midrange: 'Средний',
  premium: 'Премиальный',
  luxury: 'Люкс',
};

function readBudget(value: unknown): Budget {
  // Before the first public version of profiles we stored a single ceiling.
  switch (value) {
    case 0:
      return [];
    case 500:
    case 1000:
      return ['affordable'];
    case 2000:
      return ['affordable', 'midrange'];
    case 5000:
      return ['affordable', 'midrange', 'premium'];
  }
  if (!Array.isArray(value) || value.length > budgetOptions.length || !value.every(isPriceCategory))
    throw new Error('Invalid price categories');
  const selected = budgetOptions.filter((option) => value.includes(option));
  if (selected.length !== value.length) throw new Error('Invalid price categories');
  return selected;
}

export function sameBudget(left: Budget, right: Budget): boolean {
  return left.length === right.length && left.every((item) => right.includes(item));
}

export function budgetLabel(value: Budget): string {
  return !value.length || value.length === budgetOptions.length
    ? 'Все ценовые категории'
    : value.map((option) => categoryLabels[option]).join(' · ');
}

export function preferencesError(text: string) {
  if (!text.trim()) return 'Напишите, что для вас важно в шампуне';
  if ([...text.trim()].length > maxPreferences) return 'Сократите текст до 500 символов';
  if (/[\p{Cc}]/u.test(text.replace(/[\t\n\r]/g, ''))) return 'Уберите служебные символы';
  return null;
}

export function profileFrom(value: unknown): Profile | null {
  if (value === undefined) return null;
  if (
    typeof value !== 'object' ||
    value === null ||
    !('preferences' in value) ||
    typeof value.preferences !== 'string' ||
    preferencesError(value.preferences) ||
    !('budget' in value) ||
    !('revision' in value) ||
    typeof value.revision !== 'string' ||
    !value.revision
  ) {
    throw new Error('Invalid local profile');
  }
  return {
    preferences: value.preferences,
    budget: readBudget(value.budget),
    revision: value.revision,
  };
}

export class ProfileConflict extends Error {}

export function nextProfile(
  stored: Profile | null,
  expected: string | null,
  next: Preferences | null,
): Profile | null {
  if ((stored?.revision ?? null) !== expected) throw new ProfileConflict();
  if (!next) return null;
  const preferences = next.preferences.trim();
  if (stored?.preferences === preferences && sameBudget(stored.budget, next.budget)) return stored;
  return profileFrom({ preferences, budget: next.budget, revision: crypto.randomUUID() });
}
