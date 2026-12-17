import type { ConvertResponse, CurrencyInfo } from '../../api/currency';
import { validateAmount } from './amount';
import { announceResult } from './format';
import type { Pair } from './pair';

/**
 * The state of Currency mode and its transitions. Pure: no requests, timers or
 * DOM. The hooks perform the requests and report their outcomes here.
 */

export type ListStatus =
  | { kind: 'idle' }
  | { kind: 'loading' }
  | { kind: 'ready'; currencies: CurrencyInfo[] }
  | { kind: 'error'; message: string };

export type ConversionStatus =
  /** Nothing to convert: the amount is empty or invalid, or the list is not loaded. */
  | { kind: 'idle' }
  /** Inputs are valid and an answer is awaited. `previous` is the last result, shown as updating. */
  | { kind: 'loading'; previous: ConvertResponse | null }
  | { kind: 'ready'; response: ConvertResponse }
  | { kind: 'stale'; response: ConvertResponse }
  | { kind: 'error'; code: string; message: string };

export interface CurrencyState {
  amountText: string;
  from: string;
  to: string;
  list: ListStatus;
  status: ConversionStatus;
  /**
   * The request whose answer may still be applied. Any change of input clears
   * it, so an answer for earlier inputs is ignored even when the inputs later
   * return to the same values (A, then B, then A again).
   */
  pendingId: number | null;
  announcement: string;
}

export const initialState: CurrencyState = {
  amountText: '',
  from: 'USD',
  to: 'EUR',
  list: { kind: 'idle' },
  status: { kind: 'idle' },
  pendingId: null,
  announcement: '',
};

export type CurrencyAction =
  | { type: 'listLoading' }
  | { type: 'listLoaded'; currencies: CurrencyInfo[]; pair: Pair }
  | { type: 'listFailed'; message: string }
  | { type: 'listReset' }
  | { type: 'typed'; text: string }
  | { type: 'picked'; side: 'from' | 'to'; code: string }
  | { type: 'swapped' }
  | { type: 'requestStarted'; id: number }
  | { type: 'converted'; id: number; response: ConvertResponse }
  | { type: 'failed'; id: number; code: string; message: string };

/** The amount to send, or null when the inputs cannot be converted yet. */
export function sendableAmount(state: CurrencyState): string | null {
  if (state.list.kind !== 'ready') return null;
  const check = validateAmount(state.amountText);
  return check.kind === 'valid' ? check.amount : null;
}

/** The result on screen, whichever state it is in, or null. */
export function visibleResponse(state: CurrencyState): ConvertResponse | null {
  switch (state.status.kind) {
    case 'ready':
    case 'stale':
      return state.status.response;
    case 'loading':
      return state.status.previous;
    default:
      return null;
  }
}

/**
 * What would be sent for these inputs: the normalised amount and the pair, or
 * null when nothing can be sent. Two states with the same key ask the service the
 * same question, however the amount field happens to be spelled.
 */
function requestKey(state: CurrencyState): string | null {
  const amount = sendableAmount(state);
  return amount === null ? null : `${amount}|${state.from}|${state.to}`;
}

/** Status and sequencing for inputs that really are new: nothing pending, loading or idle. */
function startedAnew(next: CurrencyState, previous: ConvertResponse | null): CurrencyState {
  if (sendableAmount(next) === null) return { ...next, pendingId: null, status: { kind: 'idle' } };
  return { ...next, pendingId: null, status: { kind: 'loading', previous } };
}

/**
 * Applies a change of input. If the request it describes is the same as before
 * (a space added around the amount, an unchanged currency picked, two identical
 * currencies swapped) only the fields change: the status, the pending request
 * and its answer stay exactly as they were, so a legitimate request in flight is
 * not invalidated and the state never claims to be loading when nothing will be
 * sent. If the request differs, the previous result stays (marked as updating)
 * while the new inputs are valid, or is cleared when they are not, so it can
 * never sit next to inputs it was not calculated for; and the pending request is
 * forgotten, so an answer for the earlier inputs is ignored even if the inputs
 * later return to the same values.
 */
function inputsChanged(state: CurrencyState, patch: Partial<CurrencyState>): CurrencyState {
  const next: CurrencyState = { ...state, ...patch };
  if (requestKey(next) === requestKey(state)) return next;
  return startedAnew(next, visibleResponse(state));
}

export function reducer(state: CurrencyState, action: CurrencyAction): CurrencyState {
  switch (action.type) {
    case 'listLoading':
      return { ...state, list: { kind: 'loading' }, announcement: 'Loading currencies' };
    case 'listReset':
      return { ...state, list: { kind: 'idle' } };
    case 'listFailed':
      return { ...state, list: { kind: 'error', message: action.message }, announcement: '' };
    case 'listLoaded':
      return startedAnew(
        {
          ...state,
          list: { kind: 'ready', currencies: action.currencies },
          from: action.pair.from,
          to: action.pair.to,
          announcement: '',
        },
        null,
      );

    case 'typed':
      return inputsChanged(state, { amountText: action.text });
    case 'picked':
      return inputsChanged(state, { [action.side]: action.code });
    case 'swapped':
      return inputsChanged(state, { from: state.to, to: state.from });

    case 'requestStarted': {
      if (sendableAmount(state) === null) return state;
      const previous = visibleResponse(state);
      return {
        ...state,
        pendingId: action.id,
        status: { kind: 'loading', previous },
        announcement: previous ? state.announcement : 'Converting',
      };
    }

    case 'converted': {
      if (action.id !== state.pendingId) return state;
      // Second line of defence: the answer must be for exactly the inputs on screen.
      const amount = sendableAmount(state);
      const { response } = action;
      if (
        amount === null ||
        response.amount !== amount ||
        response.from !== state.from ||
        response.to !== state.to
      ) {
        return state;
      }
      return {
        ...state,
        pendingId: null,
        status: response.stale ? { kind: 'stale', response } : { kind: 'ready', response },
        announcement: announceResult(response),
      };
    }

    case 'failed':
      if (action.id !== state.pendingId) return state;
      return {
        ...state,
        pendingId: null,
        status: { kind: 'error', code: action.code, message: action.message },
        announcement: '',
      };
  }
}
