import { budgetOptions, profileFrom } from './profile';
import type { Preferences, Profile } from './profile';

export type DemoProvider = 'vk' | 'yandex';
type Provider = 'guest' | DemoProvider;
export type State = {
  provider: Provider;
  revision: string;
  profile: Profile | null;
  legacy: boolean;
};
export type Action =
  | { action: 'login'; provider: DemoProvider; value?: Preferences }
  | { action: 'save'; value: Preferences }
  | { action: 'share' | 'delete' | 'logout' }
  | { action: 'import'; token: string };

export class TransferUnavailable extends Error {}
export class SessionMissing extends Error {}

export type Reply = { state: State; token?: string; expires?: string };

export function parseReply(raw: unknown): Reply {
  if (!raw || typeof raw !== 'object') throw new Error('Invalid profile');
  const x = raw as Record<string, unknown>;
  const provider = x.provider;
  if (provider !== 'guest' && provider !== 'vk' && provider !== 'yandex')
    throw new Error('Invalid provider');
  if (
    typeof x.revision !== 'string' ||
    typeof x.preferences !== 'string' ||
    !Array.isArray(x.price_categories)
  )
    throw new Error('Invalid data');
  const profile = x.preferences
    ? profileFrom({
        preferences: x.preferences,
        budget: x.price_categories.length ? x.price_categories : budgetOptions,
        revision: x.revision,
      })
    : null;
  const state = { provider, revision: x.revision, profile, legacy: false } satisfies State;
  if (x.token === undefined) return { state };
  if (
    typeof x.token !== 'string' ||
    !/^[\w-]{43}$/.test(x.token) ||
    typeof x.expires_at !== 'string' ||
    !Number.isFinite(Date.parse(x.expires_at))
  )
    throw new Error('Invalid link');
  return { state, token: x.token, expires: x.expires_at };
}

export function profileBody(state: State, action: Action) {
  const values = 'value' in action ? action.value : undefined;
  return JSON.stringify({
    action: action.action,
    revision: state.revision,
    provider: action.action === 'login' ? action.provider : undefined,
    token: action.action === 'import' ? action.token : undefined,
    settings: values
      ? {
          preferences: values.preferences.trim(),
          price_categories: values.budget.length ? values.budget : budgetOptions,
        }
      : undefined,
  });
}
