export type Action =
  | {
      kind:
        | 'app_opened'
        | 'login_succeeded'
        | 'photo_selected'
        | 'profile_saved'
        | 'profile_deleted'
        | 'photo_submitted'
        | 'limits_opened'
        | 'trial_pack_requested';
    }
  | { kind: 'result_viewed'; partial: boolean }
  | { kind: 'feedback_submitted'; nps: number; csat: number; ces: number }
  | { kind: 'alternatives_viewed'; count: number }
  | { kind: 'compared' | 'store_opened'; position: number }
  | { kind: 'request_failed'; reason: 'offline' | 'timeout' | 'invalid_file' | 'response' };

export type Interaction = Readonly<Action & { version: 1; source: 'pwa'; eventId: string }>;

export interface AnalyticsPort {
  observe(event: Interaction): void;
}

let receiver: AnalyticsPort | undefined;

export function connectAnalytics(port: AnalyticsPort) {
  receiver = port;
}

// Pick allowed fields explicitly. Components may hold a photo or the whole profile.
function fields(action: Action): Action | null {
  const { kind } = action;
  switch (kind) {
    case 'app_opened':
    case 'login_succeeded':
    case 'photo_selected':
    case 'profile_saved':
    case 'profile_deleted':
    case 'photo_submitted':
    case 'limits_opened':
    case 'trial_pack_requested':
      return { kind };
    case 'result_viewed':
      return typeof action.partial === 'boolean' ? { kind, partial: action.partial } : null;
    case 'feedback_submitted': {
      const { nps, csat, ces } = action;
      return [nps, csat, ces].every(Number.isInteger) &&
        nps >= 0 &&
        nps <= 10 &&
        csat >= 1 &&
        csat <= 5 &&
        ces >= 1 &&
        ces <= 5
        ? { kind, nps, csat, ces }
        : null;
    }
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

export function record(action: Action, port: AnalyticsPort | undefined = receiver): void {
  if (!port) return;
  const detail = fields(action);
  if (!detail) return;
  try {
    port.observe({ ...detail, version: 1, source: 'pwa', eventId: crypto.randomUUID() });
  } catch {
    // Optional observers must not interrupt a user action.
  }
}
