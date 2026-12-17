import { beforeEach, describe, expect, it } from 'vitest';
import { createSafeStorage } from '../../lib/storage';
import { choosePair, loadPair, PAIR_KEY, savePair } from './pair';

const list = (...codes: string[]) => codes.map((code) => ({ code, name: code }));

describe('choosePair', () => {
  const full = list('EUR', 'GBP', 'JPY', 'USD');

  it('uses the remembered pair when both currencies are still listed', () => {
    expect(choosePair(full, JSON.stringify({ from: 'JPY', to: 'GBP' }))).toEqual({
      from: 'JPY',
      to: 'GBP',
    });
  });

  it('falls back to USD to EUR when nothing usable is remembered', () => {
    for (const saved of [
      null,
      'not json',
      '{}',
      '[]',
      'null',
      JSON.stringify({ from: 'JPY' }),
      JSON.stringify({ from: 1, to: 2 }),
      JSON.stringify({ from: 'XXX', to: 'GBP' }), // no longer listed
    ]) {
      expect(choosePair(full, saved)).toEqual({ from: 'USD', to: 'EUR' });
    }
  });

  it('uses the first two listed currencies when USD or EUR is missing', () => {
    expect(choosePair(list('AUD', 'CAD', 'EUR'), null)).toEqual({ from: 'AUD', to: 'CAD' });
    expect(choosePair(list('AUD'), null)).toEqual({ from: 'AUD', to: 'AUD' });
    expect(choosePair([], null)).toEqual({ from: '', to: '' });
  });
});

describe('remembering the pair', () => {
  beforeEach(() => {
    window.localStorage.clear();
  });

  it('saves and restores through the safe storage', () => {
    const storage = createSafeStorage();
    savePair(storage, { from: 'GBP', to: 'JPY' });
    expect(window.localStorage.getItem(PAIR_KEY)).toBe('{"from":"GBP","to":"JPY"}');
    expect(loadPair(storage, list('EUR', 'GBP', 'JPY', 'USD'))).toEqual({ from: 'GBP', to: 'JPY' });
  });

  it('works when storage is unavailable', () => {
    const storage = createSafeStorage(() => {
      throw new Error('blocked');
    });
    savePair(storage, { from: 'GBP', to: 'JPY' });
    expect(loadPair(storage, list('EUR', 'USD'))).toEqual({ from: 'USD', to: 'EUR' });
  });
});
