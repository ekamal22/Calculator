import { describe, expect, it } from 'vitest';
import type { ConvertResponse, CurrencyInfo } from '../../api/currency';
import {
  initialState,
  reducer,
  sendableAmount,
  visibleResponse,
  type CurrencyAction,
  type CurrencyState,
} from './reducer';

const currencies: CurrencyInfo[] = ['EUR', 'GBP', 'JPY', 'USD'].map((code) => ({
  code,
  name: code,
}));

function answer(over: Partial<ConvertResponse> = {}): ConvertResponse {
  return {
    amount: '250',
    from: 'USD',
    to: 'EUR',
    rate: '0.93423',
    result: '233.56',
    rateDate: '2026-12-16',
    fetchedAt: '2026-12-17T09:14:03Z',
    stale: false,
    source: 'European Central Bank via Frankfurter',
    ...over,
  };
}

function run(actions: CurrencyAction[], from: CurrencyState = initialState): CurrencyState {
  return actions.reduce(reducer, from);
}

const loaded: CurrencyAction = { type: 'listLoaded', currencies, pair: { from: 'USD', to: 'EUR' } };
const typed = (text: string): CurrencyAction => ({ type: 'typed', text });

/** A list that is loaded, 250 typed and its answer applied. */
function withResult(over: Partial<ConvertResponse> = {}): CurrencyState {
  return run([
    loaded,
    typed('250'),
    { type: 'requestStarted', id: 1 },
    { type: 'converted', id: 1, response: answer(over) },
  ]);
}

describe('loading the list', () => {
  it('moves from idle to loading to ready and adopts the chosen pair', () => {
    const state = run([
      { type: 'listLoading' },
      { type: 'listLoaded', currencies, pair: { from: 'JPY', to: 'GBP' } },
    ]);
    expect(state.list).toEqual({ kind: 'ready', currencies });
    expect([state.from, state.to]).toEqual(['JPY', 'GBP']);
    expect(state.status).toEqual({ kind: 'idle' });
  });

  it('records a failure and can be reset to try again', () => {
    const failed = run([{ type: 'listLoading' }, { type: 'listFailed', message: 'down' }]);
    expect(failed.list).toEqual({ kind: 'error', message: 'down' });
    expect(reducer(failed, { type: 'listReset' }).list).toEqual({ kind: 'idle' });
  });

  it('converts nothing before the list is ready', () => {
    const state = run([typed('250')]);
    expect(sendableAmount(state)).toBeNull();
    expect(state.status).toEqual({ kind: 'idle' });
  });
});

describe('typing', () => {
  it('a valid amount makes the status loading, an empty or invalid one idle', () => {
    expect(run([loaded, typed('250')]).status).toEqual({ kind: 'loading', previous: null });
    expect(run([loaded, typed('')]).status).toEqual({ kind: 'idle' });
    expect(run([loaded, typed('abc')]).status).toEqual({ kind: 'idle' });
    expect(sendableAmount(run([loaded, typed(' 12.5 ')]))).toBe('12.5');
  });

  it('keeps the previous result, under its own labels, while a new amount is awaited', () => {
    const state = reducer(withResult(), typed('300'));
    expect(state.status.kind).toBe('loading');
    const shown = visibleResponse(state);
    expect(shown).toEqual(answer()); // still 250 USD = 233.56 EUR, not relabelled
    expect(state.amountText).toBe('300');
  });

  it('clears the result as soon as the amount is invalid or empty', () => {
    for (const text of ['abc', '', '-5', '1e3']) {
      const state = reducer(withResult(), typed(text));
      expect(state.status).toEqual({ kind: 'idle' });
      expect(visibleResponse(state)).toBeNull();
    }
  });

  it('clears an error as soon as the user edits', () => {
    const errored = run([
      loaded,
      typed('250'),
      { type: 'requestStarted', id: 1 },
      { type: 'failed', id: 1, code: 'RATES_UNAVAILABLE', message: 'down' },
    ]);
    expect(errored.status.kind).toBe('error');
    expect(reducer(errored, typed('251')).status).toEqual({ kind: 'loading', previous: null });
  });
});

describe('changing currencies', () => {
  it('picks and swaps, keeping the previous result under its own labels', () => {
    const picked = reducer(withResult(), { type: 'picked', side: 'to', code: 'JPY' });
    expect([picked.from, picked.to]).toEqual(['USD', 'JPY']);
    expect(picked.status).toEqual({ kind: 'loading', previous: answer() });

    const swapped = reducer(withResult(), { type: 'swapped' });
    expect([swapped.from, swapped.to]).toEqual(['EUR', 'USD']);
    expect(visibleResponse(swapped)?.from).toBe('USD'); // the old result is not relabelled EUR to USD
  });

  it('allows the same currency on both sides', () => {
    const state = reducer(withResult(), { type: 'picked', side: 'to', code: 'USD' });
    expect([state.from, state.to]).toEqual(['USD', 'USD']);
    expect(state.status.kind).toBe('loading');
  });

  it('shows no result for an invalid amount even after a swap', () => {
    const state = run([loaded, typed('x'), { type: 'swapped' }]);
    expect(state.status).toEqual({ kind: 'idle' });
  });
});

describe('answers', () => {
  it('applies the answer of the current request', () => {
    const state = withResult();
    expect(state.status).toEqual({ kind: 'ready', response: answer() });
    expect(state.pendingId).toBeNull();
    expect(state.announcement).toBe('250 USD is 233.56 EUR. Reference rates published 2026-12-16.');
  });

  it('marks stale rates as stale and says so', () => {
    const state = withResult({ stale: true });
    expect(state.status.kind).toBe('stale');
    expect(state.announcement).toContain('saved rates');
  });

  it('announces converting only when there is no earlier result to keep on screen', () => {
    const first = run([loaded, typed('250'), { type: 'requestStarted', id: 1 }]);
    expect(first.announcement).toBe('Converting');
    const again = reducer(reducer(withResult(), typed('300')), { type: 'requestStarted', id: 2 });
    expect(again.announcement).not.toBe('Converting');
  });

  it('ignores a request start when the inputs cannot be sent', () => {
    const state = run([loaded, typed('abc')]);
    expect(reducer(state, { type: 'requestStarted', id: 1 })).toBe(state);
  });

  it('turns a failure into an error that replaces the result', () => {
    const state = run([
      loaded,
      typed('250'),
      { type: 'requestStarted', id: 1 },
      {
        type: 'failed',
        id: 1,
        code: 'NETWORK_ERROR',
        message: 'Cannot reach the calculator service',
      },
    ]);
    expect(state.status).toEqual({
      kind: 'error',
      code: 'NETWORK_ERROR',
      message: 'Cannot reach the calculator service',
    });
    expect(visibleResponse(state)).toBeNull();
  });

  it('ignores an answer that is for other inputs than the ones on screen', () => {
    const base = run([loaded, typed('250'), { type: 'requestStarted', id: 1 }]);
    for (const wrong of [{ amount: '251' }, { from: 'GBP' }, { to: 'JPY' }]) {
      expect(reducer(base, { type: 'converted', id: 1, response: answer(wrong) })).toBe(base);
    }
  });
});

describe('a late answer can never overwrite a newer one', () => {
  it('ignores the answer of a request issued before the inputs changed', () => {
    const state = run([
      loaded,
      typed('250'),
      { type: 'requestStarted', id: 1 },
      typed('300'), // the first request is now obsolete
      { type: 'requestStarted', id: 2 },
      { type: 'converted', id: 1, response: answer() },
    ]);
    expect(state.status).toEqual({ kind: 'loading', previous: null });
    expect(state.pendingId).toBe(2);
  });

  it('A to B and back to A: the first answer for A, arriving last, is ignored', () => {
    const newest = answer({ rateDate: '2026-12-17', fetchedAt: '2026-12-17T10:00:00Z' });
    const state = run([
      loaded,
      typed('250'), // A
      { type: 'requestStarted', id: 1 },
      typed('300'), // B
      { type: 'requestStarted', id: 2 },
      typed('250'), // A again
      { type: 'requestStarted', id: 3 },
      { type: 'converted', id: 3, response: newest }, // the newest request answers first
      { type: 'converted', id: 1, response: answer() }, // the stale answer for A arrives last
      { type: 'converted', id: 2, response: answer({ amount: '300', result: '280.27' }) },
    ]);
    expect(state.status).toEqual({ kind: 'ready', response: newest });
  });

  it('A to B and back to A: the first answer for A does not even match while A is awaited', () => {
    const state = run([
      loaded,
      typed('250'),
      { type: 'requestStarted', id: 1 },
      typed('300'),
      typed('250'), // back to A, the new request has not started yet
      { type: 'converted', id: 1, response: answer() },
    ]);
    expect(state.status).toEqual({ kind: 'loading', previous: null });
    expect(state.pendingId).toBeNull();
  });

  it('the same holds for currencies: USD to EUR, to GBP and back', () => {
    const state = run([
      loaded,
      typed('250'),
      { type: 'requestStarted', id: 1 },
      { type: 'picked', side: 'to', code: 'GBP' },
      { type: 'requestStarted', id: 2 },
      { type: 'picked', side: 'to', code: 'EUR' },
      { type: 'requestStarted', id: 3 },
      { type: 'converted', id: 1, response: answer() },
    ]);
    expect(state.status.kind).toBe('loading');
  });

  it('ignores a failure of an obsolete request', () => {
    const state = run([
      loaded,
      typed('250'),
      { type: 'requestStarted', id: 1 },
      typed('300'),
      { type: 'requestStarted', id: 2 },
      { type: 'failed', id: 1, code: 'NETWORK_ERROR', message: 'x' },
    ]);
    expect(state.status.kind).toBe('loading');
  });
});

describe('input changes that do not change the request', () => {
  it('whitespace added after a successful conversion leaves it exactly as it was', () => {
    const state = withResult();
    for (const text of ['250 ', ' 250', '  250\t', '250']) {
      const next = reducer(state, typed(text));
      expect(next.status).toBe(state.status); // the very same object: nothing was reset
      expect(next.pendingId).toBeNull();
      expect(next.announcement).toBe(state.announcement);
      expect(next.amountText).toBe(text);
      expect(sendableAmount(next)).toBe('250');
    }
  });

  it('whitespace added during an in-flight request keeps that request and its answer', () => {
    const inFlight = run([loaded, typed('250'), { type: 'requestStarted', id: 1 }]);
    const edited = reducer(inFlight, typed('250 '));
    expect(edited.pendingId).toBe(1);
    expect(edited.status).toBe(inFlight.status);

    const answered = reducer(edited, { type: 'converted', id: 1, response: answer() });
    expect(answered.status).toEqual({ kind: 'ready', response: answer() });
  });

  it('whitespace added while a new amount is awaited keeps the previous result and the pending request', () => {
    const awaiting = run([typed('300'), { type: 'requestStarted', id: 2 }], withResult());
    const edited = reducer(awaiting, typed('300  '));
    expect(edited.pendingId).toBe(2);
    expect(edited.status).toEqual({ kind: 'loading', previous: answer() });
  });

  it('whitespace added before the request starts (while debouncing) changes nothing', () => {
    const debouncing = run([loaded, typed('250')]);
    const edited = reducer(debouncing, typed(' 250 '));
    expect(edited.status).toBe(debouncing.status);
    expect(edited.pendingId).toBeNull();
  });

  it('swapping two identical currencies changes nothing, in flight or after the answer', () => {
    const inFlight = run([
      loaded,
      typed('250'),
      { type: 'picked', side: 'to', code: 'USD' },
      { type: 'requestStarted', id: 2 },
    ]);
    const swapped = reducer(inFlight, { type: 'swapped' });
    expect([swapped.from, swapped.to]).toEqual(['USD', 'USD']);
    expect(swapped.pendingId).toBe(2);
    expect(swapped.status).toBe(inFlight.status);

    const same = answer({ to: 'USD' });
    const ready = reducer(swapped, { type: 'converted', id: 2, response: same });
    expect(ready.status).toEqual({ kind: 'ready', response: same });
    expect(reducer(ready, { type: 'swapped' }).status).toBe(ready.status);
  });

  it('picking the currency that is already selected changes nothing', () => {
    const inFlight = run([loaded, typed('250'), { type: 'requestStarted', id: 1 }]);
    for (const side of ['from', 'to'] as const) {
      const code = side === 'from' ? 'USD' : 'EUR';
      const next = reducer(inFlight, { type: 'picked', side, code });
      expect(next.pendingId).toBe(1);
      expect(next.status).toBe(inFlight.status);
    }
    const ready = withResult();
    expect(reducer(ready, { type: 'picked', side: 'from', code: 'USD' }).status).toBe(ready.status);
  });

  it('a real change right after a no-op still forgets the pending request', () => {
    const inFlight = run([loaded, typed('250'), { type: 'requestStarted', id: 1 }, typed('250 ')]);
    expect(inFlight.pendingId).toBe(1);
    const changed = reducer(inFlight, typed('251'));
    expect(changed.pendingId).toBeNull();
    expect(changed.status).toEqual({ kind: 'loading', previous: null });
    expect(reducer(changed, { type: 'converted', id: 1, response: answer() })).toBe(changed);
  });

  it('A, B, A still holds when whitespace noise surrounds every step', () => {
    const newest = answer({ rateDate: '2026-12-17', fetchedAt: '2026-12-17T10:00:00Z' });
    const state = run([
      loaded,
      typed('250'), // A
      { type: 'requestStarted', id: 1 },
      typed('250 '), // still A: request 1 stays valid
      typed('300 '), // B
      { type: 'requestStarted', id: 2 },
      typed(' 300'), // still B
      typed(' 250'), // A again
      { type: 'requestStarted', id: 3 },
      typed('250  '), // still A: request 3 stays valid
      { type: 'converted', id: 3, response: newest },
      { type: 'converted', id: 1, response: answer() }, // the old answer for A arrives last
      { type: 'converted', id: 2, response: answer({ amount: '300', result: '280.27' }) },
    ]);
    expect(state.status).toEqual({ kind: 'ready', response: newest });
  });

  it('a list that finishes loading while an amount is already typed starts loading, even with the same pair', () => {
    const state = run([typed('250'), loaded]);
    expect(state.status).toEqual({ kind: 'loading', previous: null });
    expect(state.pendingId).toBeNull();
    expect([state.from, state.to]).toEqual(['USD', 'EUR']);
  });
});

describe('errors, recovery and Retry', () => {
  const failed = (): CurrencyState =>
    run([
      loaded,
      typed('250'),
      { type: 'requestStarted', id: 1 },
      { type: 'failed', id: 1, code: 'RATES_UNAVAILABLE', message: 'down' },
    ]);

  it('keeps the error, and so the Retry, when only the spelling of the amount changes', () => {
    const errored = failed();
    for (const text of ['250 ', ' 250', '250']) {
      const next = reducer(errored, typed(text));
      expect(next.status).toBe(errored.status);
    }
    expect(reducer(errored, { type: 'swapped' }).status).toEqual({
      kind: 'loading',
      previous: null,
    });
  });

  it('recovers when the request really changes, and an answer then applies', () => {
    const changed = reducer(failed(), typed('260'));
    expect(changed.status).toEqual({ kind: 'loading', previous: null });
    const started = reducer(changed, { type: 'requestStarted', id: 2 });
    const done = reducer(started, {
      type: 'converted',
      id: 2,
      response: answer({ amount: '260', result: '242.90' }),
    });
    expect(done.status.kind).toBe('ready');
  });

  it('a Retry is a new request start, and works again and again', () => {
    let state = failed();
    for (const id of [2, 3, 4]) {
      state = reducer(state, { type: 'requestStarted', id });
      expect(state.status).toEqual({ kind: 'loading', previous: null });
      expect(state.pendingId).toBe(id);
      state = reducer(state, { type: 'failed', id, code: 'NETWORK_ERROR', message: 'offline' });
      expect(state.status.kind).toBe('error');
    }
    state = reducer(state, { type: 'requestStarted', id: 5 });
    state = reducer(state, { type: 'converted', id: 5, response: answer() });
    expect(state.status).toEqual({ kind: 'ready', response: answer() });
  });

  it('ignores the failure of a request that is no longer the pending one', () => {
    const state = run(
      [
        { type: 'requestStarted', id: 2 },
        { type: 'failed', id: 1, code: 'X', message: 'old' },
      ],
      failed(),
    );
    expect(state.status).toEqual({ kind: 'loading', previous: null });
  });
});
