/**
 * A key-value store that tolerates unavailable storage. Browsers can throw on
 * access to localStorage (private modes, blocked cookies, quota), and the app
 * must keep working when that happens: values then simply do not persist.
 */
export interface SafeStorage {
  get(key: string): string | null;
  set(key: string, value: string): void;
  remove(key: string): void;
}

export function createSafeStorage(resolve: () => Storage = () => window.localStorage): SafeStorage {
  const attempt = <T>(action: (storage: Storage) => T, fallback: T): T => {
    try {
      return action(resolve());
    } catch {
      return fallback;
    }
  };
  return {
    get: (key) => attempt((s) => s.getItem(key), null),
    set: (key, value) => {
      attempt((s) => {
        s.setItem(key, value);
      }, undefined);
    },
    remove: (key) => {
      attempt((s) => {
        s.removeItem(key);
      }, undefined);
    },
  };
}
