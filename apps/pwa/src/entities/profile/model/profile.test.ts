import { describe, expect, it } from 'vitest';

import { ProfileConflict, nextProfile, preferencesError, profileFrom } from './profile';

const value = { preferences: 'Без отдушек', budget: 1000 } as const;

describe('Профиль гостя', () => {
  it('проверяет границы с учётом пробелов и символов вне базовой плоскости Unicode', () => {
    expect(preferencesError('   \n')).toBeTruthy();
    expect(preferencesError('a\u0000b')).toBeTruthy();
    expect(preferencesError('🧼'.repeat(500))).toBeNull();
    expect(preferencesError('я'.repeat(501))).toBeTruthy();
    expect(preferencesError('  Только без отдушки\nи парабенов')).toBeNull();
  });

  it('отличает отсутствие данных от повреждённой записи', () => {
    expect(profileFrom(undefined)).toBeNull();
    for (const budget of ['500', -1, 1500, null]) {
      expect(() => profileFrom({ ...value, budget, revision: 'r' })).toThrow();
    }
    expect(profileFrom({ ...value, budget: 0, revision: 'r' })?.budget).toBe(0);
  });

  it('меняет ревизию только при смене входных данных', () => {
    const first = nextProfile(null, null, value)!;
    expect(nextProfile(first, first.revision, { ...value, preferences: ' Без отдушек ' })).toEqual(
      first,
    );
    const updated = nextProfile(first, first.revision, { ...value, budget: 0 })!;
    expect(updated.revision).not.toEqual(first.revision);
    expect(nextProfile(updated, updated.revision, null)).toBeNull();
  });

  it('не перезаписывает правки из другой вкладки и не воскрешает удалённые данные', () => {
    const saved = nextProfile(null, null, value)!;
    expect(() => nextProfile(saved, null, value)).toThrow(ProfileConflict);
    expect(() => nextProfile(saved, 'old', null)).toThrow(ProfileConflict);
    expect(() => nextProfile(null, saved.revision, value)).toThrow(ProfileConflict);
  });
});
