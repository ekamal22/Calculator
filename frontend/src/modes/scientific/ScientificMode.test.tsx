import { act, fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { ApiError } from '../../api/http';
import { createScientificApi } from '../../api/scientific';
import { createHttpClient } from '../../api/http';
import type { EvaluateRequest, EvaluateResponse } from '../../api/types';
import { contractFetch, loadFixture } from '../../test/contract';
import {
  expectNoAxeViolations,
  fakeServices,
  renderWithServices,
  response,
  servicesWith,
} from '../../test/render';
import { setMedia } from '../../test/setup';
import ScientificMode from './ScientificMode';

type Evaluate = (
  request: EvaluateRequest,
  options?: { signal?: AbortSignal },
) => Promise<EvaluateResponse>;

function setup(evaluate: Evaluate = () => Promise.resolve(response('1', '1')), active = true) {
  const spy = vi.fn(evaluate);
  const utils = renderWithServices(<ScientificMode active={active} />, servicesWith(spy));
  const field = screen.getByRole('textbox', { name: 'Expression' });
  return { ...utils, spy, field: field as HTMLInputElement };
}

const press = (name: string) => userEvent.click(screen.getByRole('button', { name }));

describe('Scientific mode: keypad', () => {
  it('inserts keys at the caret, including inside the text', async () => {
    const { field } = setup();
    await press('1');
    await press('2');
    expect(field).toHaveValue('12');
    field.setSelectionRange(1, 1);
    await press('add');
    expect(field).toHaveValue('1+2');
    expect(field.selectionStart).toBe(2);
  });

  it('replaces a selection', async () => {
    const { field } = setup();
    await userEvent.type(field, '1+2');
    field.setSelectionRange(0, 3);
    await press('9');
    expect(field).toHaveValue('9');
  });

  it('backspaces and clears', async () => {
    const { field } = setup();
    await userEvent.type(field, '123');
    await press('backspace');
    expect(field).toHaveValue('12');
    await press('C clear');
    expect(field).toHaveValue('');
  });

  it('inserts function keys with their opening parenthesis', async () => {
    const { field } = setup();
    await press('sin sine');
    await press('3');
    await press('0');
    await press('close parenthesis');
    expect(field).toHaveValue('sin(30)');
  });

  it('swaps sin, cos and tan for their inverses when Inv is on', async () => {
    const { field } = setup();
    await press('Inv Inverse functions');
    expect(screen.getByRole('button', { name: 'Inv Inverse functions' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
    await press('sin⁻¹ inverse sine');
    await press('cos⁻¹ inverse cosine');
    await press('tan⁻¹ inverse tangent');
    expect(field).toHaveValue('sin⁻¹(cos⁻¹(tan⁻¹(');
    expect(screen.queryByRole('button', { name: 'sin sine' })).not.toBeInTheDocument();
  });

  it('keeps the arbitrary-base logarithm syntax log(x, base)', async () => {
    const { field } = setup();
    await press('logᵇ logarithm with a chosen base');
    await userEvent.type(field, '8, 2)');
    expect(field).toHaveValue('log(8, 2)');
  });

  it('includes visible abbreviations in accessible function and option names', () => {
    setup();
    for (const name of [
      'ln natural logarithm',
      'log logarithm base 10',
      'logᵇ logarithm with a chosen base',
      'sinh hyperbolic sine',
      'cosh hyperbolic cosine',
      'tanh hyperbolic tangent',
      'log₂ logarithm base 2',
      'DEG Degrees',
      'RAD Radians',
      'Inv Inverse functions',
    ]) {
      expect(screen.getByRole('button', { name })).toBeInTheDocument();
    }
    fireEvent.click(screen.getByRole('button', { name: 'More functions' }));
    expect(screen.getByRole('button', { name: 'Back to main functions' })).toHaveTextContent(
      'Back',
    );
  });

  it('has the six extra functions in the DOM for the paged layout', () => {
    setup();
    for (const name of ['sinh hyperbolic sine', 'cube root', 'log₂ logarithm base 2']) {
      expect(screen.getByRole('button', { name })).toBeInTheDocument();
    }
    fireEvent.click(screen.getByRole('button', { name: 'More functions' }));
    expect(document.querySelector('[data-more="true"]')).not.toBeNull();
    fireEvent.click(screen.getByRole('button', { name: 'Back to main functions' }));
    expect(document.querySelector('[data-more="false"]')).not.toBeNull();
  });
});

describe('Scientific mode: evaluation', () => {
  it('sends the expression and angle unit and shows the result', async () => {
    const { spy, field } = setup(() => Promise.resolve(response('2+2', '4')));
    await userEvent.type(field, '2+2');
    await press('equals');
    await waitFor(() => {
      expect(screen.getByLabelText('Result')).toHaveTextContent('4');
    });
    expect(spy.mock.calls[0]?.[0]).toEqual({ expression: '2+2', angleUnit: 'degrees' });
  });

  it('evaluates on Enter in the field and clears on Escape', async () => {
    const { spy, field } = setup(() => Promise.resolve(response('7', '7')));
    await userEvent.type(field, '7{Enter}');
    await waitFor(() => {
      expect(spy).toHaveBeenCalledTimes(1);
    });
    await userEvent.keyboard('{Escape}');
    expect(field).toHaveValue('');
  });

  it('lets Enter activate a focused key instead of evaluating', async () => {
    const { spy } = setup();
    screen.getByRole('button', { name: '1' }).focus();
    await userEvent.keyboard('{Enter}');
    expect(spy).not.toHaveBeenCalled();
    expect(screen.getByRole('textbox', { name: 'Expression' })).toHaveValue('1');
  });

  it('sends radians when RAD is selected', async () => {
    const { spy, field } = setup();
    await press('RAD Radians');
    expect(screen.getByRole('button', { name: 'RAD Radians' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
    await userEvent.type(field, 'sin(pi){Enter}');
    await waitFor(() => {
      expect(spy).toHaveBeenCalled();
    });
    expect(spy.mock.calls[0]?.[0]).toEqual({ expression: 'sin(pi)', angleUnit: 'radians' });
  });

  it('sends the previous answer as its exact token, never the rounded display', async () => {
    const answers = [response('1/3', '0.333333333333333', '1/3'), response('ans*3', '1', '1')];
    const { spy, field } = setup(() => Promise.resolve(answers.shift() ?? response('0', '0')));
    await userEvent.type(field, '1/3{Enter}');
    await waitFor(() => {
      expect(screen.getByLabelText('Result')).toHaveTextContent('0.333333333333333');
    });
    expect(screen.getByText('exact 1/3')).toBeInTheDocument();
    await userEvent.clear(field);
    await userEvent.type(field, 'ans*3{Enter}');
    await waitFor(() => {
      expect(spy).toHaveBeenCalledTimes(2);
    });
    expect(spy.mock.calls[1]?.[0]).toEqual({
      expression: 'ans*3',
      angleUnit: 'degrees',
      ans: '1/3',
    });
    await waitFor(() => {
      expect(screen.getByLabelText('Result')).toHaveTextContent('1');
    });
  });

  it('does not send ans before there is a result', async () => {
    const { spy, field } = setup();
    await userEvent.type(field, '1{Enter}');
    await waitFor(() => {
      expect(spy).toHaveBeenCalled();
    });
    expect(spy.mock.calls[0]?.[0]).not.toHaveProperty('ans');
  });

  it('cancels a pending request when a new one starts and ignores the stale answer', async () => {
    const resolvers: ((value: EvaluateResponse) => void)[] = [];
    const signals: AbortSignal[] = [];
    const { field } = setup((_request, options) => {
      if (options?.signal) signals.push(options.signal);
      return new Promise((resolve) => {
        resolvers.push(resolve);
      });
    });
    await userEvent.type(field, '1{Enter}');
    await userEvent.type(field, '+1{Enter}');
    expect(signals[0]?.aborted).toBe(true);
    await act(async () => {
      resolvers[0]?.(response('1', 'STALE'));
      resolvers[1]?.(response('1+1', '2'));
      await Promise.resolve();
    });
    expect(screen.getByLabelText('Result')).toHaveTextContent('2');
    expect(screen.queryByText('STALE')).not.toBeInTheDocument();
  });

  it('drops an in-flight answer when the expression is edited', async () => {
    let resolve: (value: EvaluateResponse) => void = () => undefined;
    const { field } = setup(
      () =>
        new Promise((r) => {
          resolve = r;
        }),
    );
    await userEvent.type(field, '1{Enter}');
    expect(screen.getByLabelText('Result')).toHaveAttribute('aria-busy', 'true');
    await userEvent.type(field, '2');
    await act(async () => {
      resolve(response('1', '1'));
      await Promise.resolve();
    });
    expect(screen.getByLabelText('Result')).not.toHaveTextContent('1');
  });

  it('keeps hidden modes from reacting to the keyboard', async () => {
    const { spy, field } = setup(undefined, false);
    await userEvent.type(field, '1{Enter}');
    expect(spy).not.toHaveBeenCalled();
  });
});

describe('Scientific mode: errors', () => {
  it('shows the message, marks the field and selects the offending character', async () => {
    const { field } = setup(() =>
      Promise.reject(new ApiError('SYNTAX_ERROR', 'Unexpected "*"', 400, 4)),
    );
    await userEvent.type(field, '2 + * 3{Enter}');
    expect(await screen.findByRole('alert')).toHaveTextContent('Unexpected "*"');
    expect(field).toHaveAttribute('aria-invalid', 'true');
    expect(field).toHaveAccessibleDescription('Unexpected "*"');
    expect(field).toHaveFocus();
    expect([field.selectionStart, field.selectionEnd]).toEqual([4, 5]);
  });

  it('clears the error as soon as the expression changes', async () => {
    const { field } = setup(() =>
      Promise.reject(new ApiError('DIVISION_BY_ZERO', 'Cannot divide by zero', 422)),
    );
    await userEvent.type(field, '1/0{Enter}');
    await screen.findByRole('alert');
    await userEvent.type(field, '1');
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(field).not.toHaveAttribute('aria-invalid');
  });

  it('shows a friendly message for an unexpected failure', async () => {
    const { field } = setup(() => Promise.reject(new Error('boom')));
    await userEvent.type(field, '1{Enter}');
    expect(await screen.findByRole('alert')).toHaveTextContent('Something went wrong. Try again.');
  });

  it('shows a network failure from the real client without a code', async () => {
    const api = createScientificApi(
      createHttpClient({ fetch: () => Promise.reject(new TypeError('x')) }),
    );
    renderWithServices(<ScientificMode active />, fakeServices({ scientific: api }));
    await userEvent.type(screen.getByRole('textbox', { name: 'Expression' }), '1{Enter}');
    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Cannot reach the calculator service');
    expect(alert).not.toHaveTextContent('NETWORK_ERROR');
  });
});

describe('Scientific mode: history', () => {
  it('lists results newest first and restores an expression', async () => {
    const responses = [response('1+1', '2'), response('2*3', '6')];
    const { field } = setup(() => Promise.resolve(responses.shift() ?? response('0', '0')));
    const toggle = screen.getByRole('button', { name: 'History' });
    expect(toggle).toHaveAttribute('aria-expanded', 'false');
    await userEvent.type(field, '1+1{Enter}');
    await waitFor(() => {
      expect(screen.getByLabelText('Result')).toHaveTextContent('2');
    });
    await userEvent.clear(field);
    await userEvent.type(field, '2*3{Enter}');
    await waitFor(() => {
      expect(screen.getByLabelText('Result')).toHaveTextContent('6');
    });
    await userEvent.click(toggle);
    expect(toggle).toHaveAttribute('aria-expanded', 'true');
    const entries = screen.getAllByRole('button', { name: /Restore expression/ });
    expect(entries.map((e) => e.textContent)).toEqual(['2*3= 6', '1+1= 2']);
    await userEvent.click(entries[1] as HTMLElement);
    expect(field).toHaveValue('1+1');
    expect(field).toHaveFocus();
  });

  it('shows an empty state and clears the list', async () => {
    const { field } = setup(() => Promise.resolve(response('1', '1')));
    await userEvent.click(screen.getByRole('button', { name: 'History' }));
    expect(screen.getByText('No calculations yet.')).toBeInTheDocument();
    await userEvent.type(field, '1{Enter}');
    await screen.findByRole('button', { name: /Restore expression/ });
    await userEvent.click(screen.getByRole('button', { name: 'Clear history' }));
    expect(screen.getByText('No calculations yet.')).toBeInTheDocument();
  });
});

describe('Scientific mode: touch keyboard', () => {
  it('hides the system keyboard on coarse pointers unless asked', async () => {
    setMedia('(pointer: coarse)');
    const { field } = setup();
    expect(field).toHaveAttribute('inputmode', 'none');
    await userEvent.click(screen.getByRole('button', { name: 'Keyboard' }));
    expect(field).toHaveAttribute('inputmode', 'text');
  });

  it('offers no Keyboard toggle with a fine pointer', () => {
    const { field } = setup();
    expect(screen.queryByRole('button', { name: 'Keyboard' })).not.toBeInTheDocument();
    expect(field).toHaveAttribute('inputmode', 'text');
  });
});

describe('Scientific mode: accessibility', () => {
  it('has no axe violations, including with history open', async () => {
    const { container } = setup();
    await userEvent.click(screen.getByRole('button', { name: 'History' }));
    await expectNoAxeViolations(container);
  });

  it('announces results in a polite live region', async () => {
    const { field } = setup(() => Promise.resolve(response('2+2', '4')));
    await userEvent.type(field, '2+2{Enter}');
    await waitFor(() => {
      expect(screen.getAllByRole('status').some((s) => s.textContent === 'Result: 4')).toBe(true);
    });
  });
});

describe('Scientific mode against the shared contract fixture', () => {
  const fixture = loadFixture('evaluate');
  const successes = fixture.cases.filter(
    (c) => c.status === 200 && (c.request as EvaluateRequest).ans === undefined,
  );

  it.each(successes.map((c) => [c.name, c] as const))('%s', async (_name, testCase) => {
    const request = testCase.request as EvaluateRequest;
    const expected = testCase.response as EvaluateResponse;
    const { fetch: fake } = contractFetch(fixture, { angleUnit: 'degrees' });
    const api = createScientificApi(createHttpClient({ fetch: fake }));
    renderWithServices(<ScientificMode active />, fakeServices({ scientific: api }));
    if (request.angleUnit === 'radians') await press('RAD Radians');
    const field = screen.getByRole('textbox', { name: 'Expression' });
    await userEvent.click(field);
    await userEvent.paste(request.expression);
    await userEvent.keyboard('{Enter}');
    await waitFor(() => {
      expect(screen.getByLabelText('Result')).toHaveTextContent(
        expected.result.replace(/^(-?\d(?:\.\d+)?)e\+?(-?\d+)$/, '$1×10$2').replaceAll('-', '−'),
      );
    });
  });
});

describe('Scientific mode: angle unit consistency', () => {
  /** A service that answers like the real one: in the unit it was asked for. */
  const byUnit = (result: Record<'degrees' | 'radians', string>): Evaluate => {
    return (request) =>
      Promise.resolve(
        response(
          request.expression,
          result[request.angleUnit ?? 'degrees'],
          undefined,
          request.angleUnit,
        ),
      );
  };

  const pressed = (name: string) =>
    screen.getByRole('button', { name }).getAttribute('aria-pressed') === 'true';

  it('cancels the pending request when the unit changes and never shows its answer', async () => {
    const resolvers: ((value: EvaluateResponse) => void)[] = [];
    const signals: AbortSignal[] = [];
    const { field } = setup((_request, options) => {
      if (options?.signal) signals.push(options.signal);
      return new Promise((resolve) => {
        resolvers.push(resolve);
      });
    });
    await userEvent.type(field, 'sin(30){Enter}');
    expect(screen.getByLabelText('Result')).toHaveAttribute('aria-busy', 'true');

    await press('RAD Radians');
    expect(signals[0]?.aborted).toBe(true);
    expect(screen.getByLabelText('Result')).not.toHaveAttribute('aria-busy', 'true');

    // The degrees answer arrives late, as if the abort had not been honoured.
    await act(async () => {
      resolvers[0]?.(response('sin(30)', 'DEGREES-ANSWER', undefined, 'degrees'));
      await Promise.resolve();
    });
    expect(pressed('RAD Radians')).toBe(true);
    expect(screen.queryByText('DEGREES-ANSWER')).not.toBeInTheDocument();
    expect(screen.getByLabelText('Result')).not.toHaveTextContent('DEGREES-ANSWER');
  });

  it('also holds the other way round, radians to degrees', async () => {
    const resolvers: ((value: EvaluateResponse) => void)[] = [];
    const { field } = setup(
      () =>
        new Promise((resolve) => {
          resolvers.push(resolve);
        }),
    );
    await press('RAD Radians');
    await userEvent.type(field, 'sin(1){Enter}');
    await press('DEG Degrees');
    await act(async () => {
      resolvers[0]?.(response('sin(1)', 'RADIANS-ANSWER', undefined, 'radians'));
      await Promise.resolve();
    });
    expect(pressed('DEG Degrees')).toBe(true);
    expect(screen.queryByText('RADIANS-ANSWER')).not.toBeInTheDocument();
  });

  it('records nothing in the history for a cancelled request', async () => {
    const resolvers: ((value: EvaluateResponse) => void)[] = [];
    const { field } = setup(
      () =>
        new Promise((resolve) => {
          resolvers.push(resolve);
        }),
    );
    await userEvent.type(field, 'sin(30){Enter}');
    await press('RAD Radians');
    await act(async () => {
      resolvers[0]?.(response('sin(30)', '0.5', undefined, 'degrees'));
      await Promise.resolve();
    });
    await press('History');
    expect(screen.queryByRole('button', { name: /Restore expression/ })).not.toBeInTheDocument();
  });

  it('removes a displayed result when the unit changes, and calculates again in the new unit', async () => {
    const { spy, field } = setup(byUnit({ degrees: '0.5', radians: '-0.988031624092862' }));
    await userEvent.type(field, 'sin(30){Enter}');
    await waitFor(() => {
      expect(screen.getByLabelText('Result')).toHaveTextContent('0.5');
    });

    await press('RAD Radians');
    expect(screen.getByLabelText('Result')).not.toHaveTextContent('0.5');
    expect(screen.queryByText(/^exact /)).not.toBeInTheDocument();
    expect(field).toHaveValue('sin(30)'); // the expression stays

    await userEvent.type(field, '{Enter}');
    await waitFor(() => {
      expect(screen.getByLabelText('Result')).toHaveTextContent('−0.988031624092862');
    });
    expect(spy.mock.calls.map(([r]) => r.angleUnit)).toEqual(['degrees', 'radians']);
  });

  it('removes a displayed error when the unit changes', async () => {
    const { field } = setup((request) =>
      request.angleUnit === 'degrees'
        ? Promise.reject(
            new ApiError('DOMAIN_ERROR', 'The tangent is undefined at this angle', 422),
          )
        : Promise.resolve(response('tan(90)', '1.99', undefined, 'radians')),
    );
    await userEvent.type(field, 'tan(90){Enter}');
    expect(await screen.findByRole('alert')).toBeInTheDocument();
    await press('RAD Radians');
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(field).not.toHaveAttribute('aria-invalid');
  });

  it('keeps the answer, which is a plain number in either unit', async () => {
    const { spy, field } = setup(byUnit({ degrees: '0.5', radians: '1.5' }));
    await userEvent.type(field, 'sin(30){Enter}');
    await waitFor(() => {
      expect(screen.getByLabelText('Result')).toHaveTextContent('0.5');
    });
    await press('RAD Radians');
    await userEvent.clear(field);
    await userEvent.type(field, 'ans+1{Enter}');
    await waitFor(() => {
      expect(spy).toHaveBeenCalledTimes(2);
    });
    expect(spy.mock.calls[1]?.[0]).toEqual({
      expression: 'ans+1',
      angleUnit: 'radians',
      ans: '0.5',
    });
  });

  it('keeps each history entry in the unit it was calculated in', async () => {
    const { field } = setup(byUnit({ degrees: '0.5', radians: '-0.988031624092862' }));
    await userEvent.type(field, 'sin(30){Enter}');
    await waitFor(() => {
      expect(screen.getByLabelText('Result')).toHaveTextContent('0.5');
    });
    await press('RAD Radians');
    await userEvent.type(field, '{Enter}');
    await waitFor(() => {
      expect(screen.getByLabelText('Result')).toHaveTextContent('−0.988031624092862');
    });
    await press('History');
    expect(
      screen.getByRole('button', { name: /sin\(30\) equals 0\.5, degrees/ }),
    ).toBeInTheDocument();
    expect(
      screen.getByRole('button', { name: /sin\(30\) equals -0\.988031624092862, radians/ }),
    ).toBeInTheDocument();
  });

  it('does not cancel a valid request when the selected unit is pressed again', async () => {
    const resolvers: ((value: EvaluateResponse) => void)[] = [];
    const signals: AbortSignal[] = [];
    const { field } = setup((_request, options) => {
      if (options?.signal) signals.push(options.signal);
      return new Promise((resolve) => {
        resolvers.push(resolve);
      });
    });
    await userEvent.type(field, '1+1{Enter}');
    await press('DEG Degrees');
    expect(signals[0]?.aborted).toBe(false);
    await act(async () => {
      resolvers[0]?.(response('1+1', '2'));
      await Promise.resolve();
    });
    expect(screen.getByLabelText('Result')).toHaveTextContent('2');
  });

  it('announces that the result no longer applies', async () => {
    const { field } = setup(byUnit({ degrees: '0.5', radians: '1' }));
    await userEvent.type(field, 'sin(30){Enter}');
    await waitFor(() => {
      expect(screen.getByLabelText('Result')).toHaveTextContent('0.5');
    });
    await press('RAD Radians');
    expect(screen.getByRole('status')).toHaveTextContent(
      'Angle unit: radians. Press equals to calculate again',
    );
  });
});

describe('Scientific mode: calculator notation', () => {
  const sent = (spy: ReturnType<typeof setup>['spy'], call = 0) => spy.mock.calls[call]?.[0];

  it('shows the symbols the keys are labelled with', async () => {
    const { field } = setup();
    await press('pi');
    await press('multiply');
    await press('2');
    await press('divide');
    await press('3');
    await press('subtract');
    await press('1');
    expect(field).toHaveValue('π×2÷3−1');
    await press('C clear');
    await press('square root');
    await press('9');
    await press('close parenthesis');
    await press('cube root');
    await press('8');
    await press('close parenthesis');
    expect(field).toHaveValue('√(9)∛(8)');
    await press('C clear');
    await press('Ans previous answer');
    expect(field).toHaveValue('Ans');
  });

  it('sends the symbols to the backend exactly as shown', async () => {
    const { spy, field } = setup();
    await press('RAD Radians');
    await press('sin sine');
    await press('pi');
    await press('divide');
    await press('6');
    await press('close parenthesis');
    expect(field).toHaveValue('sin(π÷6)');
    await press('equals');
    await waitFor(() => {
      expect(spy).toHaveBeenCalled();
    });
    expect(sent(spy)).toEqual({ expression: 'sin(π÷6)', angleUnit: 'radians' });
  });

  it('keeps typed ASCII as typed and sends it unchanged', async () => {
    const { spy, field } = setup();
    await userEvent.type(field, 'sin(pi)*2/3-1+sqrt(4)+ans{Enter}');
    expect(field).toHaveValue('sin(pi)*2/3-1+sqrt(4)+ans');
    await waitFor(() => {
      expect(spy).toHaveBeenCalled();
    });
    expect(sent(spy)?.expression).toBe('sin(pi)*2/3-1+sqrt(4)+ans');
  });

  it('mixes typed ASCII with keypad symbols in one expression', async () => {
    const { spy, field } = setup();
    await userEvent.type(field, '2*');
    await press('pi');
    await press('subtract');
    await userEvent.type(field, '1{Enter}');
    expect(field).toHaveValue('2*π−1');
    await waitFor(() => {
      expect(spy).toHaveBeenCalled();
    });
    expect(sent(spy)?.expression).toBe('2*π−1');
  });

  it('places the caret after an inserted symbol, inside existing text', async () => {
    const { field } = setup();
    await userEvent.type(field, '2+3');
    field.setSelectionRange(1, 1);
    await press('multiply');
    expect(field).toHaveValue('2×+3');
    expect(field.selectionStart).toBe(2);
    await press('pi');
    expect(field).toHaveValue('2×π+3');
    expect(field.selectionStart).toBe(3);
    field.setSelectionRange(0, 5); // replace everything
    await press('square root');
    expect(field).toHaveValue('√(');
    expect(field.selectionStart).toBe(2);
  });

  it('removes a symbol or a whole function key with one backspace', async () => {
    const { field } = setup();
    await press('pi');
    await press('multiply');
    await press('Inv Inverse functions');
    await press('sin⁻¹ inverse sine');
    expect(field).toHaveValue('π×sin⁻¹(');
    await press('backspace');
    expect(field).toHaveValue('π×');
    await press('backspace');
    expect(field).toHaveValue('π');
    await press('backspace');
    expect(field).toHaveValue('');
  });

  it('marks the offending symbol when the backend reports its position', async () => {
    const { field } = setup(() =>
      Promise.reject(new ApiError('SYNTAX_ERROR', 'Unexpected "×"', 422, 3)),
    );
    await userEvent.type(field, '√(π××2)');
    await userEvent.keyboard('{Enter}');
    expect(await screen.findByRole('alert')).toBeInTheDocument();
    expect([field.selectionStart, field.selectionEnd]).toEqual([3, 4]);
    expect(field.value.slice(3, 4)).toBe('×');
  });

  it('restores an expression with symbols from the history', async () => {
    const { field } = setup((request) => Promise.resolve(response(request.expression, '2')));
    await press('pi');
    await press('divide');
    await press('pi');
    await press('multiply');
    await press('2');
    await press('equals');
    await waitFor(() => {
      expect(screen.getByLabelText('Result')).toHaveTextContent('2');
    });
    await press('C clear');
    await press('History');
    await userEvent.click(screen.getByRole('button', { name: /π÷π×2 equals 2/ }));
    expect(field).toHaveValue('π÷π×2');
    expect(field.selectionStart).toBe(5);
  });

  it('sends Ans as the exact previous result', async () => {
    const answers = [response('1/3', '0.333333333333333', '1/3'), response('Ans×3', '1', '1')];
    const { spy, field } = setup(() => Promise.resolve(answers.shift() ?? response('0', '0')));
    await userEvent.type(field, '1/3{Enter}');
    await waitFor(() => {
      expect(screen.getByLabelText('Result')).toHaveTextContent('0.333333333333333');
    });
    await press('C clear');
    await press('Ans previous answer');
    await press('multiply');
    await press('3');
    await press('equals');
    await waitFor(() => {
      expect(spy).toHaveBeenCalledTimes(2);
    });
    expect(sent(spy, 1)).toEqual({ expression: 'Ans×3', angleUnit: 'degrees', ans: '1/3' });
  });

  it('draws a negative result with the minus sign and exponents as powers of ten', async () => {
    setup(() => Promise.resolve(response('x', '-2e-7')));
    await userEvent.type(screen.getByRole('textbox', { name: 'Expression' }), 'x{Enter}');
    await waitFor(() => {
      expect(screen.getByLabelText('Result')).toHaveTextContent('−2×10−7');
    });
  });
});
