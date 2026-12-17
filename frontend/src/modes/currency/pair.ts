import type { CurrencyInfo } from '../../api/currency';
import type { SafeStorage } from '../../lib/storage';

export interface Pair {
  from: string;
  to: string;
}

export const PAIR_KEY = 'calculator.currency.pair';
const DEFAULT_PAIR: Pair = { from: 'USD', to: 'EUR' };

function parse(saved: string | null): Pair | null {
  if (saved === null) return null;
  try {
    const value: unknown = JSON.parse(saved);
    if (
      typeof value === 'object' &&
      value !== null &&
      typeof (value as Record<string, unknown>)['from'] === 'string' &&
      typeof (value as Record<string, unknown>)['to'] === 'string'
    ) {
      const { from, to } = value as Pair;
      return { from, to };
    }
  } catch {
    // A corrupt saved value is simply not used.
  }
  return null;
}

/**
 * The pair to start with: the remembered one if both currencies are still
 * listed, else USD to EUR, else the first two listed currencies.
 */
export function choosePair(currencies: readonly CurrencyInfo[], saved: string | null): Pair {
  const listed = new Set(currencies.map((c) => c.code));
  const remembered = parse(saved);
  if (remembered && listed.has(remembered.from) && listed.has(remembered.to)) return remembered;
  if (listed.has(DEFAULT_PAIR.from) && listed.has(DEFAULT_PAIR.to)) return DEFAULT_PAIR;
  const first = currencies[0]?.code ?? '';
  return { from: first, to: currencies[1]?.code ?? first };
}

export function loadPair(storage: SafeStorage, currencies: readonly CurrencyInfo[]): Pair {
  return choosePair(currencies, storage.get(PAIR_KEY));
}

export function savePair(storage: SafeStorage, pair: Pair): void {
  storage.set(PAIR_KEY, JSON.stringify(pair));
}
