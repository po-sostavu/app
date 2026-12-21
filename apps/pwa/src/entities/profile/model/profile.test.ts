import { describe, expect, it } from 'vitest';

import {
  ProfileConflict,
  nextProfile,
  preferencesError,
  profileFrom,
  selectCategory,
} from './profile';

const value = { preferences: 'Без отдушек', budget: ['affordable', 'premium'] } as const;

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
    for (const budget of [
      '500',
      -1,
      1500,
      null,
      ['low'],
      ['luxury', 'luxury'],
      [0],
      ['premium', null],
    ]) {
      expect(() => profileFrom({ ...value, budget, revision: 'r' })).toThrow();
    }
    expect(profileFrom({ ...value, budget: 0, revision: 'r' })?.budget).toEqual([]);
  });

  it('сохраняет текст и ревизию прежней записи и читает её бюджет', () => {
    for (const [budget, categories] of [
      [500, ['affordable']],
      [1000, ['affordable']],
      [2000, ['affordable', 'midrange']],
      [5000, ['affordable', 'midrange', 'premium']],
    ]) {
      expect(profileFrom({ ...value, budget, revision: 'r' })).toEqual({
        ...value,
        budget: categories,
        revision: 'r',
      });
    }
  });

  it('восстанавливает несмежный выбор и не учитывает порядок флажков', () => {
    const first = nextProfile(null, null, value)!;
    expect(
      nextProfile(first, first.revision, { ...value, budget: ['premium', 'affordable'] }),
    ).toBe(first);
    expect(first.budget).toEqual(['affordable', 'premium']);
  });

  it('позволяет снять все отметки и выбрать категории в любом порядке без повторов', () => {
    const both = selectCategory(['premium'], 'affordable', true);
    expect(both).toEqual(['affordable', 'premium']);
    expect(selectCategory(both, 'premium', true)).toEqual(both);
    const last = selectCategory(both, 'affordable', false);
    expect(last).toEqual(['premium']);
    expect(selectCategory(last, 'premium', false)).toEqual([]);
  });

  it('меняет ревизию только при смене входных данных', () => {
    const first = nextProfile(null, null, value)!;
    expect(nextProfile(first, first.revision, { ...value, preferences: ' Без отдушек ' })).toEqual(
      first,
    );
    const updated = nextProfile(first, first.revision, { ...value, budget: [] })!;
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
