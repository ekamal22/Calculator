import type { AngleUnit, EvaluateResponse } from '../../api/types';
import { characterLengthAt, codePointToIndex } from './expression';

export const HISTORY_LIMIT = 20;

export interface HistoryEntry {
  id: number;
  expression: string;
  result: string;
  exact: string;
  angleUnit: AngleUnit;
}

export type Status =
  | { kind: 'idle' }
  | { kind: 'loading' }
  | { kind: 'result'; result: string; exact: string }
  | { kind: 'error'; code: string; message: string; position: number | undefined };

/** Where the field's selection should be put after the next render. `version` makes each request distinct. */
export interface SelectionRequest {
  start: number;
  end: number;
  version: number;
  /** Move keyboard focus into the field as well (used to mark an error). */
  focus: boolean;
}

export interface ScientificState {
  expression: string;
  angleUnit: AngleUnit;
  inverse: boolean;
  /** The last successful result; its `exact` value is what `ans` means. */
  ans: { result: string; exact: string } | null;
  history: readonly HistoryEntry[];
  status: Status;
  selection: SelectionRequest | null;
  /** Text for the polite live region. */
  announcement: string;
  nextId: number;
}

export const initialState: ScientificState = {
  expression: '',
  angleUnit: 'degrees',
  inverse: false,
  ans: null,
  history: [],
  status: { kind: 'idle' },
  selection: null,
  announcement: '',
  nextId: 1,
};

export type Action =
  /** The user typed or pasted in the field. */
  | { type: 'typed'; text: string }
  /** A keypad insertion or deletion computed by the editing helpers. */
  | { type: 'edited'; text: string; caret: number }
  | { type: 'cleared' }
  | { type: 'angleUnitSet'; unit: AngleUnit }
  | { type: 'inverseToggled' }
  | { type: 'evaluating' }
  | { type: 'evaluated'; response: EvaluateResponse }
  | { type: 'failed'; code: string; message: string; position: number | undefined }
  | { type: 'historyRestored'; id: number }
  | { type: 'historyCleared' };

function nextVersion(state: ScientificState): number {
  return (state.selection?.version ?? 0) + 1;
}

/**
 * All state transitions of Scientific mode. Pure: no I/O, no DOM. The caller
 * performs the request and dispatches `evaluated` or `failed`.
 */
export function reducer(state: ScientificState, action: Action): ScientificState {
  switch (action.type) {
    case 'typed':
      return { ...state, expression: action.text, status: { kind: 'idle' }, announcement: '' };

    case 'edited':
      return {
        ...state,
        expression: action.text,
        status: { kind: 'idle' },
        announcement: '',
        selection: {
          start: action.caret,
          end: action.caret,
          version: nextVersion(state),
          focus: false,
        },
      };

    case 'cleared':
      return {
        ...state,
        expression: '',
        status: { kind: 'idle' },
        announcement: 'Cleared',
        selection: { start: 0, end: 0, version: nextVersion(state), focus: false },
      };

    case 'angleUnitSet': {
      if (action.unit === state.angleUnit) return state;
      // A result, an error or a pending request belongs to the unit it was
      // computed in, so none of them may outlive the change. The expression,
      // the answer (a plain number, the same in either unit) and the history
      // (each entry records its own unit) are kept.
      const stale = state.status.kind !== 'idle';
      return {
        ...state,
        angleUnit: action.unit,
        status: { kind: 'idle' },
        announcement: stale
          ? `Angle unit: ${action.unit}. Press equals to calculate again`
          : `Angle unit: ${action.unit}`,
      };
    }

    case 'inverseToggled':
      return {
        ...state,
        inverse: !state.inverse,
        announcement: state.inverse ? 'Inverse functions off' : 'Inverse functions on',
      };

    case 'evaluating':
      return { ...state, status: { kind: 'loading' }, announcement: '' };

    case 'evaluated': {
      // The server reports the unit it used. An answer computed in another unit
      // than the one now selected is stale, whatever happened to the request.
      if (action.response.angleUnit !== state.angleUnit) return state;
      const { expression, result, exact, angleUnit } = action.response;
      const entry: HistoryEntry = { id: state.nextId, expression, result, exact, angleUnit };
      return {
        ...state,
        status: { kind: 'result', result, exact },
        ans: { result, exact },
        history: [entry, ...state.history].slice(0, HISTORY_LIMIT),
        nextId: state.nextId + 1,
        announcement: `Result: ${result}`,
      };
    }

    case 'failed': {
      const index =
        action.position === undefined ? null : codePointToIndex(state.expression, action.position);
      return {
        ...state,
        status: {
          kind: 'error',
          code: action.code,
          message: action.message,
          position: action.position,
        },
        announcement: '',
        selection:
          index === null
            ? state.selection
            : {
                start: index,
                end: index + characterLengthAt(state.expression, index),
                version: nextVersion(state),
                focus: true,
              },
      };
    }

    case 'historyRestored': {
      const entry = state.history.find((h) => h.id === action.id);
      if (!entry) return state;
      return {
        ...state,
        expression: entry.expression,
        status: { kind: 'idle' },
        announcement: `Restored ${entry.expression}`,
        selection: {
          start: entry.expression.length,
          end: entry.expression.length,
          version: nextVersion(state),
          focus: true,
        },
      };
    }

    case 'historyCleared':
      return { ...state, history: [], announcement: 'History cleared' };
  }
}
