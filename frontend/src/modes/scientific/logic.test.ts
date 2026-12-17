import { describe, expect, it } from 'vitest';
import type { EvaluateResponse } from '../../api/types';
import { backspaceAt, characterLengthAt, codePointToIndex, insertAt } from './expression';
import { equalsKey, functionKeys, padKeys, type KeyAction } from './keys';
import { HISTORY_LIMIT, initialState, reducer, type ScientificState } from './reducer';

const ok = (expression: string, result: string, exact = result): EvaluateResponse => ({
  expression,
  angleUnit: 'degrees',
  result,
  exact,
});

describe('expression editing', () => {
  it('inserts at the caret and replaces a selection', () => {
    expect(insertAt('1+2', 1, 1, '5')).toEqual({ text: '15+2', caret: 2 });
    expect(insertAt('1+2', 0, 3, 'x')).toEqual({ text: 'x', caret: 1 });
    expect(insertAt('1+2', 3, 0, 'x')).toEqual({ text: 'x', caret: 1 });
  });

  it('clamps out-of-range selections', () => {
    expect(insertAt('ab', 10, 20, 'c')).toEqual({ text: 'abc', caret: 3 });
    expect(insertAt('ab', -5, -1, 'c')).toEqual({ text: 'cab', caret: 1 });
  });

  it('backspaces a character, a selection, or nothing at the start', () => {
    expect(backspaceAt('123', 3, 3)).toEqual({ text: '12', caret: 2 });
    expect(backspaceAt('123', 0, 2)).toEqual({ text: '3', caret: 0 });
    expect(backspaceAt('123', 0, 0)).toEqual({ text: '123', caret: 0 });
  });

  it('removes a whole function opener with one backspace', () => {
    expect(backspaceAt('1+sin⁻¹(', 8, 8)).toEqual({ text: '1+', caret: 2 });
    expect(backspaceAt('√(', 2, 2)).toEqual({ text: '', caret: 0 });
    expect(backspaceAt('2×∛(', 4, 4)).toEqual({ text: '2×', caret: 2 });
    expect(backspaceAt('log2(8)', 5, 5)).toEqual({ text: '8)', caret: 0 });
    expect(backspaceAt('asin(', 5, 5).text).toBe('');
    expect(backspaceAt('SIN(', 4, 4).text).toBe('');
    // Only an opener directly before the caret; a name without "(" goes one character at a time.
    expect(backspaceAt('sin', 3, 3)).toEqual({ text: 'si', caret: 2 });
    expect(backspaceAt('sin(1', 5, 5)).toEqual({ text: 'sin(', caret: 4 });
    // A selection always wins.
    expect(backspaceAt('sin(1)', 0, 4)).toEqual({ text: '1)', caret: 0 });
  });

  it('removes a symbol as one character', () => {
    expect(backspaceAt('2×π', 3, 3)).toEqual({ text: '2×', caret: 2 });
    expect(backspaceAt('Ans', 3, 3)).toEqual({ text: 'An', caret: 2 });
  });

  it('removes a surrogate pair as one character', () => {
    expect(backspaceAt('1😀', 3, 3)).toEqual({ text: '1', caret: 1 });
  });

  it('maps code point positions to UTF-16 indexes', () => {
    expect(codePointToIndex('1😀+', 0)).toBe(0);
    expect(codePointToIndex('1😀+', 2)).toBe(3);
    expect(codePointToIndex('1+', 99)).toBe(2);
    expect(characterLengthAt('1😀+', 1)).toBe(2);
    expect(characterLengthAt('1+', 0)).toBe(1);
    expect(characterLengthAt('1+', 2)).toBe(0);
  });
});

describe('key tables', () => {
  it('has unique ids', () => {
    const ids = [...functionKeys, ...padKeys, equalsKey].map((k) => k.id);
    expect(new Set(ids).size).toBe(ids.length);
  });

  it('has 15 main and 6 more function keys', () => {
    expect(functionKeys.filter((k) => k.page === 'main')).toHaveLength(15);
    expect(functionKeys.filter((k) => k.page === 'more')).toHaveLength(6);
  });

  it('fills four-column grids', () => {
    expect(padKeys.length % 4).toBe(0);
    // The main page is the 15 main keys plus the More key.
    expect((functionKeys.filter((k) => k.page === 'main').length + 1) % 4).toBe(0);
  });

  it('maps the inverse of sin, cos and tan', () => {
    const inverses = Object.fromEntries(
      functionKeys.filter((k) => k.inverse).map((k) => [k.id, k.inverse?.action]),
    );
    expect(inverses).toEqual({
      sin: { kind: 'insert', text: 'sin⁻¹(' },
      cos: { kind: 'insert', text: 'cos⁻¹(' },
      tan: { kind: 'insert', text: 'tan⁻¹(' },
    });
  });

  it('inserts calculator notation, never the ASCII stand-ins', () => {
    const inserted = Object.fromEntries(
      [...functionKeys, ...padKeys]
        .filter((k) => k.action.kind === 'insert')
        .map((k) => [k.id, k.action.kind === 'insert' ? k.action.text : '']),
    );
    expect(inserted).toMatchObject({
      pi: 'π',
      ans: 'Ans',
      sqrt: '√(',
      cbrt: '∛(',
      divide: '÷',
      multiply: '×',
      subtract: '−',
      add: '+',
      point: '.',
    });
    const all: KeyAction[] = [
      ...[...functionKeys, ...padKeys].map((k) => k.action),
      ...functionKeys.flatMap((k) => (k.inverse ? [k.inverse.action] : [])),
    ];
    for (const action of all) {
      if (action.kind !== 'insert') continue;
      // No ASCII operator or name where the display has a symbol.
      expect(action.text).not.toMatch(/[*/]|^-|\bpi\b|sqrt|cbrt|\ba(sin|cos|tan)\(|\bans\b/);
    }
  });

  it('labels every symbol key with the symbol it inserts', () => {
    for (const id of ['pi', 'sqrt', 'cbrt', 'divide', 'multiply', 'subtract', 'ans']) {
      const key = [...functionKeys, ...padKeys].find((k) => k.id === id);
      expect(key?.action).toEqual({
        kind: 'insert',
        text: expect.stringContaining(key?.label ?? '?'),
      });
    }
  });

  it('uses the logarithm syntax with an explicit base', () => {
    expect(functionKeys.find((k) => k.id === 'logb')?.action).toEqual({
      kind: 'insert',
      text: 'log(',
    });
  });

  it('never gives a key a purely visual name', () => {
    for (const key of [...functionKeys, ...padKeys, equalsKey]) {
      expect(key.name.length).toBeGreaterThan(0);
    }
  });
});

describe('reducer', () => {
  const state = (patch: Partial<ScientificState> = {}): ScientificState => ({
    ...initialState,
    ...patch,
  });

  it('types and clears the status', () => {
    const next = reducer(
      state({ status: { kind: 'error', code: 'X', message: 'm', position: 0 } }),
      { type: 'typed', text: '1+' },
    );
    expect(next.expression).toBe('1+');
    expect(next.status).toEqual({ kind: 'idle' });
  });

  it('requests a new selection for each keypad edit', () => {
    const a = reducer(state(), { type: 'edited', text: '1', caret: 1 });
    const b = reducer(a, { type: 'edited', text: '12', caret: 2 });
    expect(a.selection).toMatchObject({ start: 1, end: 1, version: 1, focus: false });
    expect(b.selection?.version).toBe(2);
  });

  it('clears the expression and announces it', () => {
    const next = reducer(state({ expression: '1+1' }), { type: 'cleared' });
    expect(next).toMatchObject({ expression: '', announcement: 'Cleared' });
  });

  it('switches the angle unit once and announces it', () => {
    const next = reducer(state(), { type: 'angleUnitSet', unit: 'radians' });
    expect(next).toMatchObject({ angleUnit: 'radians', announcement: 'Angle unit: radians' });
    expect(reducer(next, { type: 'angleUnitSet', unit: 'radians' })).toBe(next);
  });

  it.each([
    ['a result', { kind: 'result', result: '0.5', exact: '1/2' } as const],
    ['an error', { kind: 'error', code: 'DOMAIN_ERROR', message: 'x', position: 0 } as const],
    ['a pending request', { kind: 'loading' } as const],
  ])('drops %s when the angle unit changes, keeping the rest', (_name, status) => {
    const before = state({
      expression: 'sin(30)',
      status,
      ans: { result: '0.5', exact: '1/2' },
      history: [
        { id: 1, expression: 'sin(30)', result: '0.5', exact: '1/2', angleUnit: 'degrees' },
      ],
    });
    const next = reducer(before, { type: 'angleUnitSet', unit: 'radians' });
    expect(next.status).toEqual({ kind: 'idle' });
    expect(next.announcement).toBe('Angle unit: radians. Press equals to calculate again');
    expect(next.expression).toBe('sin(30)');
    expect(next.ans).toEqual(before.ans);
    expect(next.history).toEqual(before.history);
  });

  it('does not announce a recalculation when there was nothing to drop', () => {
    expect(reducer(state(), { type: 'angleUnitSet', unit: 'radians' }).announcement).toBe(
      'Angle unit: radians',
    );
  });

  it('keeps a result when the same unit is selected again', () => {
    const shown = state({ status: { kind: 'result', result: '1', exact: '1' } });
    expect(reducer(shown, { type: 'angleUnitSet', unit: 'degrees' })).toBe(shown);
  });

  it('ignores an answer computed in another unit than the selected one', () => {
    const radians = state({ angleUnit: 'radians', status: { kind: 'idle' } });
    const late = reducer(radians, { type: 'evaluated', response: ok('sin(30)', '0.5') });
    expect(late).toBe(radians);
    expect(late.history).toEqual([]);
    expect(late.ans).toBeNull();
    // The same answer in the matching unit is accepted.
    const accepted = reducer(radians, {
      type: 'evaluated',
      response: { ...ok('sin(30)', '-0.988'), angleUnit: 'radians' },
    });
    expect(accepted.status).toMatchObject({ kind: 'result', result: '-0.988' });
  });

  it('toggles the inverse functions', () => {
    const on = reducer(state(), { type: 'inverseToggled' });
    expect(on.inverse).toBe(true);
    expect(on.announcement).toBe('Inverse functions on');
    const off = reducer(on, { type: 'inverseToggled' });
    expect(off.inverse).toBe(false);
    expect(off.announcement).toBe('Inverse functions off');
  });

  it('moves to loading and then records a result as the answer and history', () => {
    const loading = reducer(state({ expression: '1/3' }), { type: 'evaluating' });
    expect(loading.status).toEqual({ kind: 'loading' });
    const done = reducer(loading, {
      type: 'evaluated',
      response: ok('1/3', '0.333333333333333', '1/3'),
    });
    expect(done.status).toEqual({ kind: 'result', result: '0.333333333333333', exact: '1/3' });
    expect(done.ans).toEqual({ result: '0.333333333333333', exact: '1/3' });
    expect(done.history).toHaveLength(1);
    expect(done.announcement).toBe('Result: 0.333333333333333');
  });

  it('keeps the newest history entries first and caps the list', () => {
    let s = state();
    for (let i = 0; i < HISTORY_LIMIT + 5; i += 1) {
      s = reducer(s, { type: 'evaluated', response: ok(String(i), String(i)) });
    }
    expect(s.history).toHaveLength(HISTORY_LIMIT);
    expect(s.history[0]?.expression).toBe(String(HISTORY_LIMIT + 4));
    expect(new Set(s.history.map((h) => h.id)).size).toBe(HISTORY_LIMIT);
  });

  it('keeps the previous answer when an evaluation fails', () => {
    const withAns = state({ ans: { result: '4', exact: '4' }, expression: '1+' });
    const failed = reducer(withAns, {
      type: 'failed',
      code: 'SYNTAX_ERROR',
      message: 'Bad',
      position: 2,
    });
    expect(failed.ans).toEqual({ result: '4', exact: '4' });
    expect(failed.status).toMatchObject({ kind: 'error', code: 'SYNTAX_ERROR', message: 'Bad' });
  });

  it('selects the offending character and focuses the field', () => {
    const failed = reducer(state({ expression: '2 + * 3' }), {
      type: 'failed',
      code: 'SYNTAX_ERROR',
      message: 'Bad',
      position: 4,
    });
    expect(failed.selection).toMatchObject({ start: 4, end: 5, focus: true });
  });

  it('counts the position in code points', () => {
    const failed = reducer(state({ expression: '😀+*' }), {
      type: 'failed',
      code: 'SYNTAX_ERROR',
      message: 'Bad',
      position: 2,
    });
    expect(failed.selection).toMatchObject({ start: 3, end: 4 });
  });

  it('leaves the selection alone for an error without a position', () => {
    const failed = reducer(state({ expression: '1/0' }), {
      type: 'failed',
      code: 'DIVISION_BY_ZERO',
      message: 'Cannot divide by zero',
      position: undefined,
    });
    expect(failed.selection).toBeNull();
  });

  it('restores a history entry, and ignores an unknown id', () => {
    const s = reducer(state(), { type: 'evaluated', response: ok('2+2', '4') });
    const id = s.history[0]?.id ?? -1;
    const restored = reducer(reducer(s, { type: 'typed', text: 'x' }), {
      type: 'historyRestored',
      id,
    });
    expect(restored.expression).toBe('2+2');
    expect(restored.selection).toMatchObject({ start: 3, end: 3, focus: true });
    expect(reducer(s, { type: 'historyRestored', id: 999 })).toBe(s);
  });

  it('clears the history but keeps the answer', () => {
    const s = reducer(state(), { type: 'evaluated', response: ok('2+2', '4') });
    const cleared = reducer(s, { type: 'historyCleared' });
    expect(cleared.history).toEqual([]);
    expect(cleared.ans).toEqual({ result: '4', exact: '4' });
  });
});
