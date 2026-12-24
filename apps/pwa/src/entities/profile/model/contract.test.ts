import { describe, expect, it } from 'vitest';

import { parseReply, profileBody } from './contract';

const profile = {
  revision: 'a6b0bd69-a258-4da5-8e07-e92837f4bc6b',
  provider: 'yandex',
  preferences: 'Без красителей',
  price_categories: ['premium', 'midrange'],
};

describe('Серверный профиль', () => {
  it('отделяет демовход без настроек от заполненного профиля', () => {
    const { state } = parseReply({ ...profile, preferences: '', price_categories: [] });
    expect(state.profile).toBeNull();
    expect(state.provider).toBe('yandex');
    expect(
      JSON.parse(
        profileBody(state, { action: 'save', value: { preferences: ' тест ', budget: [] } }),
      ),
    ).toEqual({
      revision: profile.revision,
      action: 'save',
      settings: { preferences: 'тест', price_categories: [] },
    });
  });
  it('при импорте передаёт только токен и ревизию получателя', () => {
    const { state } = parseReply(profile);
    expect(JSON.parse(profileBody(state, { action: 'import', token: 'a'.repeat(43) }))).toEqual({
      action: 'import',
      token: 'a'.repeat(43),
      revision: profile.revision,
    });
  });
  it('отбрасывает повреждённые ссылки и недопустимые категории', () => {
    expect(() => parseReply({ ...profile, token: 'bad' })).toThrow();
    expect(() => parseReply({ ...profile, price_categories: ['luxury', 'luxury'] })).toThrow();
  });
});
