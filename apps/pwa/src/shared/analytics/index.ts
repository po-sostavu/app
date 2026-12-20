export type Action =
  | {
      kind:
        | 'profile_saved'
        | 'profile_deleted'
        | 'photo_submitted'
        | 'limits_opened'
        | 'trial_pack_requested';
    }
  | { kind: 'alternatives_viewed'; count: number }
  | { kind: 'compared' | 'store_opened'; position: number }
  | { kind: 'request_failed'; reason: 'offline' | 'timeout' | 'invalid_file' | 'response' };

export type Interaction = Readonly<Action & { version: 1; source: 'pwa'; eventId: string }>;

export interface AnalyticsPort {
  observe(event: Interaction): void;
}

// Pick allowed fields explicitly. Components may hold a photo or the whole profile.
function fields(action: Action): Action | null {
  const { kind } = action;
  switch (kind) {
    case 'profile_saved':
    case 'profile_deleted':
    case 'photo_submitted':
    case 'limits_opened':
    case 'trial_pack_requested':
      return { kind };
    case 'alternatives_viewed':
      return Number.isInteger(action.count) && action.count >= 0 && action.count <= 3
        ? { kind, count: action.count }
        : null;
    case 'compared':
    case 'store_opened':
      return Number.isInteger(action.position) && action.position >= 1 && action.position <= 3
        ? { kind, position: action.position }
        : null;
    case 'request_failed':
      return ['offline', 'timeout', 'invalid_file', 'response'].includes(action.reason)
        ? { kind, reason: action.reason }
        : null;
    default:
      return null;
  }
}

export function record(action: Action, port?: AnalyticsPort): void {
  if (!port) return;
  const detail = fields(action);
  if (!detail) return;
  try {
    port.observe({ ...detail, version: 1, source: 'pwa', eventId: crypto.randomUUID() });
  } catch {
    // Optional observers must not interrupt a user action.
  }
}
