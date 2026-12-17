import { act, fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { ApiError, createHttpClient } from '../../api/http';
import { createOperationsApi, type OperationResponse } from '../../api/operations';
import { contractFetch, loadFixture } from '../../test/contract';
import { expectNoAxeViolations, fakeServices, renderWithServices } from '../../test/render';
import SimpleMode from './SimpleMode';

const fixture = loadFixture('operations');
const display = () => screen.getByRole('status', { name: 'Simple calculator display' });
function setup() {
  const { fetch, calls } = contractFetch(fixture);
  const result = renderWithServices(
    <SimpleMode active />,
    fakeServices({ operations: createOperationsApi(createHttpClient({ fetch })) }),
  );
  return { ...result, calls };
}
function key(value: string) {
  fireEvent.keyDown(window, { key: value });
}

describe('Simple mode', () => {
  it('queues exact continuation key presses in order', async () => {
    const { calls } = setup();
    for (const value of ['1', '/', '3', '*', '3', 'Enter']) key(value);
    await waitFor(() => expect(calls).toHaveLength(2));
    expect(calls[1]?.body).toEqual({ operation: 'multiply', operands: ['1/3', '3'] });
    await waitFor(() => expect(display()).toHaveTextContent('1'));
    expect(display()).not.toHaveTextContent('0.333');
  });
  it('uses accessible native keys and is axe clean', async () => {
    const { container } = setup();
    const user = userEvent.setup();
    expect(screen.getAllByRole('button')).toHaveLength(24);
    await user.click(screen.getByRole('button', { name: '9' }));
    await user.click(screen.getByRole('button', { name: 'square root' }));
    await waitFor(() => expect(display()).toHaveTextContent('3'));
    await expectNoAxeViolations(container);
  });
  it('includes visible abbreviations in accessible key names', () => {
    setup();
    expect(screen.getByRole('button', { name: 'CE clear entry' })).toHaveTextContent('CE');
    expect(screen.getByRole('button', { name: 'C clear all' })).toHaveTextContent('C');
    expect(screen.getByRole('button', { name: '1/x reciprocal' })).toHaveTextContent('1/x');
    expect(screen.getByRole('button', { name: 'x² square' })).toHaveTextContent('x²');
  });
  it('does not intercept native keyboard activation', async () => {
    setup();
    const user = userEvent.setup();
    screen.getByRole('button', { name: '7' }).focus();
    await user.keyboard('{Enter}');
    expect(display()).toHaveTextContent('7');
    await user.keyboard(' ');
    expect(display()).toHaveTextContent('77');
  });
  it('reports errors and recovers on the next digit', async () => {
    setup();
    for (const value of ['1', '/', '0', '=']) key(value);
    expect(await screen.findByRole('alert')).toHaveTextContent('Cannot divide by zero');
    key('9');
    expect(display()).toHaveTextContent('9');
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });
  it('handles a network failure and clear', async () => {
    const apply = vi.fn(() =>
      Promise.reject(new ApiError('NETWORK_ERROR', 'Cannot reach the calculator service', 0)),
    );
    renderWithServices(<SimpleMode active />, fakeServices({ operations: { apply } }));
    for (const value of ['1', '+', '2', '=']) key(value);
    expect(await screen.findByRole('alert')).toHaveTextContent('Cannot reach');
    key('Escape');
    expect(display()).toHaveTextContent('0');
  });
  it('does not start a second operation before the first settles', async () => {
    let finish: (response: OperationResponse) => void = () => undefined;
    const apply = vi
      .fn()
      .mockImplementationOnce(
        () =>
          new Promise<OperationResponse>((resolve) => {
            finish = resolve;
          }),
      )
      .mockResolvedValueOnce({
        operation: 'multiply',
        operands: ['1/3', '3'],
        result: '1',
        exact: '1',
      });
    renderWithServices(<SimpleMode active />, fakeServices({ operations: { apply } }));
    for (const value of ['1', '/', '3', '*', '3', '=']) key(value);
    expect(apply).toHaveBeenCalledTimes(1);
    expect(display()).toHaveAttribute('aria-busy', 'true');
    await act(async () => {
      finish({
        operation: 'divide',
        operands: ['1', '3'],
        result: '0.333333333333333',
        exact: '1/3',
      });
      await Promise.resolve();
    });
    expect(apply).toHaveBeenCalledTimes(2);
    expect(apply.mock.calls[1]?.[0]).toEqual({ operation: 'multiply', operands: ['1/3', '3'] });
    expect(display()).toHaveTextContent('1');
  });
  it('ignores global keys while hidden', () => {
    const apply = vi.fn();
    renderWithServices(<SimpleMode active={false} />, fakeServices({ operations: { apply } }));
    key('1');
    key('+');
    key('2');
    key('=');
    expect(apply).not.toHaveBeenCalled();
    expect(screen.getByRole('group', { name: 'Simple calculator display' })).toHaveTextContent('0');
  });
});
