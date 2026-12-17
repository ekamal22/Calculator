import { describe, expect, it } from 'vitest';
import { loadFixture } from '../../test/contract';
import type { OperationResponse } from '../../api/operations';
import { initialState, plan, settle, secondary, type SimpleKey, type State } from './engine';

const fixture = loadFixture('operations');
function run(keys: SimpleKey[], initial = initialState()): State {
  let state = initial;
  for (const key of keys) {
    const planned = plan(state, key);
    state = planned.state;
    if (planned.calculation) {
      const matched = fixture.cases.find(
        (c) => JSON.stringify(c.request) === JSON.stringify(planned.calculation?.request),
      );
      if (!matched)
        throw new Error(`No fixture for ${JSON.stringify(planned.calculation.request)}`);
      state = settle(
        planned,
        matched.status === 200
          ? { response: matched.response as OperationResponse }
          : { error: (matched.response as { error: { message: string } }).error.message },
      );
    }
  }
  return state;
}
describe('Simple immediate-execution engine', () => {
  it.each<[SimpleKey[], string]>([
    [['2', 'add', '3', 'multiply', '4', 'equals'], '20'],
    [['1', 'divide', '3', 'multiply', '3', 'equals'], '1'],
    [['2', 'divide', '3', 'multiply', '3', 'equals'], '2'],
    [['1', 'divide', '7', 'multiply', '7', 'equals'], '1'],
    [['1', 'divide', '3', 'equals', 'multiply', '3', 'equals'], '1'],
    [['1', 'divide', '3', 'negate', 'multiply', '3', 'equals'], '-1'],
    [['5', 'add', 'equals'], '10'],
    [['2', 'add', '3', 'equals', 'equals'], '8'],
    [['9', 'sqrt'], '3'],
    [['2', '0', '0', 'add', '1', '0', 'percent', 'equals'], '220'],
    [['2', '0', '0', 'subtract', '1', '0', 'percent', 'equals'], '180'],
    [['5', '0', 'multiply', '1', '0', 'percent', 'equals'], '5'],
    [['.', '5', 'add', '.', '5', 'equals'], '1'],
    [['3', 'add', 'multiply', '4', 'equals'], '12'],
    [['3', 'square'], '9'],
    [['4', 'reciprocal'], '0.25'],
    [['5', '0', 'percent'], '0.5'],
  ])('%j gives %s', (keys, result) => expect(run(keys).current.display).toBe(result));
  it('keeps exact tokens at each continuation', () => {
    const waiting = run(['1', 'divide', '3', 'multiply']);
    expect(waiting.current).toEqual({ display: '0.333333333333333', exact: '1/3' });
    expect(secondary(waiting)).toBe('0.333333333333333 ×');
    const next = plan(run(['3'], waiting), 'equals');
    expect(next.calculation?.request).toEqual({ operation: 'multiply', operands: ['1/3', '3'] });
  });
  it('edits only the typed entry', () => {
    expect(run(['0', '0', '7', 'negate']).current.display).toBe('-7');
    expect(run(['7', 'negate', 'negate']).current.display).toBe('7');
    expect(run(['1', '.', '.', '2', 'backspace']).current.display).toBe('1.');
    expect(
      run(['1', '2', '3', '4', '5', '6', '7', '8', '9', '0', '1', '2', '3', '4', '5', '6', '7'])
        .current.display,
    ).toBe('1234567890123456');
    expect(run(['2', 'add', '9', 'clearEntry', '3', 'equals']).current.display).toBe('5');
    expect(run(['2', 'add', '9', 'clear']).pending).toBeNull();
  });
  it.each<[SimpleKey[]]>([
    [['1', 'divide', '0', 'equals']],
    [['0', 'divide', '0', 'equals']],
    [['4', 'negate', 'sqrt']],
  ])('recovers from %j', (keys) => {
    const failed = run(keys);
    expect(failed.phase).toBe('error');
    expect(run(['7'], failed).current.display).toBe('7');
  });
});
