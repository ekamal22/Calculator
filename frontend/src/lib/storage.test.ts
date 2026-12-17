import { describe, expect, it } from 'vitest';
import { createSafeStorage } from './storage';

describe('createSafeStorage', () => {
  it('reads, writes and removes values', () => {
    window.localStorage.clear();
    const storage = createSafeStorage();
    expect(storage.get('k')).toBeNull();
    storage.set('k', 'v');
    expect(storage.get('k')).toBe('v');
    storage.remove('k');
    expect(storage.get('k')).toBeNull();
  });

  it('tolerates storage that throws', () => {
    const storage = createSafeStorage(() => {
      throw new Error('blocked');
    });
    expect(storage.get('k')).toBeNull();
    expect(() => {
      storage.set('k', 'v');
      storage.remove('k');
    }).not.toThrow();
  });
});
