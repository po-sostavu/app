import { describe, expect, it } from 'vitest';

import { explanation, newAttempt } from './errors';

describe('Возврат к выбранной фотографии', () => {
  it('предлагает новую проверку только после подтверждённой ошибки', () => {
    expect(newAttempt('processing_failed')).toBe(true);
    expect(explanation('processing_failed')).toContain('не списали');
    expect(newAttempt('dependency_unavailable')).toBe(false);
    expect(newAttempt('unknown_outcome')).toBe(false);
    expect(newAttempt('network')).toBe(false);
  });
});
