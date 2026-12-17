import type { Operation, OperationRequest, OperationResponse } from '../../api/operations';
import { typographicMinus } from '../../lib/display';

export type Binary = 'add' | 'subtract' | 'multiply' | 'divide';
export type Digit = '0' | '1' | '2' | '3' | '4' | '5' | '6' | '7' | '8' | '9';
export type SimpleKey =
  | Digit
  | Binary
  | '.'
  | 'equals'
  | 'clear'
  | 'clearEntry'
  | 'backspace'
  | 'negate'
  | 'sqrt'
  | 'square'
  | 'reciprocal'
  | 'percent';
export interface Operand {
  display: string;
  exact?: string;
}
interface Pending {
  left: Operand;
  operation: Binary;
}
interface Repeat {
  right: Operand;
  operation: Binary;
}
export interface State {
  current: Operand;
  phase: 'entry' | 'waiting' | 'result' | 'error';
  pending: Pending | null;
  repeat: Repeat | null;
  error: string | null;
}
interface Calculation {
  request: OperationRequest;
  after: 'unary' | 'binary' | 'equals';
  nextOperator?: Binary;
  repeat?: Repeat;
}
export interface Plan {
  state: State;
  calculation?: Calculation;
}
export type Outcome = { response: OperationResponse } | { error: string };
export const symbols: Record<Binary, string> = {
  add: '+',
  subtract: '−',
  multiply: '×',
  divide: '÷',
};
const zero = (): Operand => ({ display: '0' });
export function initialState(): State {
  return { current: zero(), phase: 'entry', pending: null, repeat: null, error: null };
}
const token = (operand: Operand) => operand.exact ?? operand.display;
function binary(key: SimpleKey): key is Binary {
  return Object.hasOwn(symbols, key);
}
export function secondary(state: State): string {
  return state.pending
    ? `${typographicMinus(state.pending.left.display)} ${symbols[state.pending.operation]}`
    : '';
}
function edit(state: State, display: string): Plan {
  return { state: { ...state, current: { display }, phase: 'entry', repeat: null, error: null } };
}
function calculate(
  state: State,
  operation: Operation,
  operands: Operand[],
  after: Calculation['after'],
  extra: Pick<Calculation, 'nextOperator' | 'repeat'> = {},
): Plan {
  return {
    state,
    calculation: { request: { operation, operands: operands.map(token) }, after, ...extra },
  };
}

/** Pure key transition: only digit editing is local; all maths is a request. */
export function plan(previous: State, key: SimpleKey): Plan {
  if (key === 'clear') return { state: initialState() };
  if (previous.phase === 'error') {
    if (!/^\d$/.test(key) && key !== '.' && key !== 'clearEntry') return { state: previous };
    previous = initialState();
  }
  const state = previous;
  const { current, pending, repeat, phase } = state;
  if (key === 'clearEntry') return edit(state, '0');
  if (/^\d$/.test(key) || key === '.') {
    const base = phase === 'entry' ? current.display : '0';
    if (key === '.') return base.includes('.') ? { state } : edit(state, `${base}.`);
    if (base.replace(/[-.]/g, '').length >= 16) return { state };
    if (base === '0') return edit(state, key);
    if (base === '-0') return edit(state, `-${key}`);
    return edit(state, base + key);
  }
  if (key === 'backspace') {
    if (phase !== 'entry') return { state };
    const rest = current.display.slice(0, -1);
    return edit(state, rest === '' || rest === '-' ? '0' : rest);
  }
  if (binary(key)) {
    if (pending && phase !== 'waiting') {
      return calculate(state, pending.operation, [pending.left, current], 'binary', {
        nextOperator: key,
      });
    }
    return {
      state: {
        ...state,
        pending: { left: current, operation: key },
        phase: 'waiting',
        repeat: null,
      },
    };
  }
  if (key === 'equals') {
    if (pending) {
      return calculate(state, pending.operation, [pending.left, current], 'equals', {
        repeat: { operation: pending.operation, right: current },
      });
    }
    if (repeat)
      return calculate(state, repeat.operation, [current, repeat.right], 'equals', { repeat });
    return { state: { ...state, phase: 'result' } };
  }
  if (key === 'negate' && phase === 'entry' && current.exact === undefined) {
    return edit(
      state,
      current.display.startsWith('-') ? current.display.slice(1) : `-${current.display}`,
    );
  }
  if (key === 'percent') {
    const operands =
      pending && (pending.operation === 'add' || pending.operation === 'subtract')
        ? [pending.left, current]
        : [current];
    return calculate(state, 'percent', operands, 'unary');
  }
  if (key === 'square') return calculate(state, 'power', [current, { display: '2' }], 'unary');
  if (key === 'reciprocal') return calculate(state, 'divide', [{ display: '1' }, current], 'unary');
  if (key === 'sqrt' || key === 'negate') return calculate(state, key, [current], 'unary');
  return { state };
}

/** Pure settlement; preserve exact results and never recalculate in the browser. */
export function settle(planned: Plan, outcome: Outcome): State {
  const { state, calculation } = planned;
  if (!calculation) return state;
  if ('error' in outcome) return { ...initialState(), phase: 'error', error: outcome.error };
  const current = { display: outcome.response.result, exact: outcome.response.exact };
  if (calculation.after === 'binary' && calculation.nextOperator) {
    return {
      ...state,
      current,
      pending: { left: current, operation: calculation.nextOperator },
      phase: 'waiting',
      repeat: null,
    };
  }
  if (calculation.after === 'equals')
    return {
      ...state,
      current,
      phase: 'result',
      pending: null,
      repeat: calculation.repeat ?? null,
    };
  return { ...state, current, phase: 'result', repeat: null };
}
