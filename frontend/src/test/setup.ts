import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { afterEach, beforeEach, vi } from 'vitest';

/** jsdom has no matchMedia. Tests choose what matches through `setMedia`. */
let matching = new Set<string>();
const listeners = new Set<() => void>();

export function setMedia(...queries: string[]): void {
  matching = new Set(queries);
  listeners.forEach((notify) => {
    notify();
  });
}

beforeEach(() => {
  matching = new Set();
  vi.stubGlobal('matchMedia', (query: string) => ({
    get matches() {
      return matching.has(query);
    },
    media: query,
    addEventListener: (_type: string, listener: () => void) => {
      listeners.add(listener);
    },
    removeEventListener: (_type: string, listener: () => void) => {
      listeners.delete(listener);
    },
    addListener: () => undefined,
    removeListener: () => undefined,
    dispatchEvent: () => false,
    onchange: null,
  }));
  window.history.replaceState(null, '', '/');
});

afterEach(() => {
  cleanup();
  listeners.clear();
  vi.unstubAllGlobals();
});
