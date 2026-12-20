export const budgetOptions = [500, 1000, 2000, 5000, 0] as const;
export type Budget = (typeof budgetOptions)[number];
export type Preferences = { preferences: string; budget: Budget };
export type Profile = Preferences & { revision: string };

export const maxPreferences = 500;

export function isBudget(value: unknown): value is Budget {
  return budgetOptions.some((option) => option === value);
}

export function budgetLabel(value: Budget): string {
  return value === 0 ? 'Без ограничения' : `До ${value.toLocaleString('ru-RU')} ₽`;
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
    !isBudget(value.budget) ||
    !('revision' in value) ||
    typeof value.revision !== 'string' ||
    !value.revision
  ) {
    throw new Error('Invalid local profile');
  }
  return { preferences: value.preferences, budget: value.budget, revision: value.revision };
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
  if (stored?.preferences === preferences && stored.budget === next.budget) return stored;
  return profileFrom({ preferences, budget: next.budget, revision: crypto.randomUUID() });
}
