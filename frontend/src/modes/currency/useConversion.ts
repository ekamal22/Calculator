import { useCallback, useEffect, useRef, useState, type Dispatch } from 'react';
import { ApiError } from '../../api/http';
import { useServices } from '../../api/services';
import { sendableAmount, type CurrencyAction, type CurrencyState } from './reducer';

/** How long typing must pause before the amount is sent (PRD C-6). */
export const DEBOUNCE_MS = 300;

/** Everything except the amount: a change in any of it is sent at once. */
interface Basis {
  from: string;
  to: string;
  attempt: number;
  ready: boolean;
}

/**
 * Performs the conversion requests for the current inputs.
 *
 *  - Typing waits for the debounce; a change of currency, a swap, Enter, Retry
 *    and the list becoming ready send at once.
 *  - Every request has its own sequence number, and the reducer applies only the
 *    newest, so a late answer can never overwrite a later one, even when the
 *    inputs go from A to B and back to A. Aborting the earlier request is a
 *    further layer, not the guarantee.
 *  - Nothing is sent, and no timer or listener acts, while the mode is not
 *    active (PRD C-15).
 */
export function useConversion(
  state: CurrencyState,
  dispatch: Dispatch<CurrencyAction>,
  active: boolean,
): { sendNow: () => void } {
  const { currency } = useServices();
  const [attempt, setAttempt] = useState(0);
  const nextId = useRef(0);
  const basis = useRef<Basis | null>(null);
  // The newest attempt number (Enter or Retry) that has already been acted on.
  const handled = useRef(0);
  const latest = useRef(state);
  useEffect(() => {
    latest.current = state;
  });

  const ready = state.list.kind === 'ready';
  const amount = sendableAmount(state);
  const { from, to } = state;

  useEffect(() => {
    if (!active) {
      basis.current = null;
      return;
    }
    const previous = basis.current;
    basis.current = { from, to, attempt, ready };
    if (amount === null) return;

    // A result that already answers exactly these inputs is not fetched again
    // merely because the tab was shown (a deliberate Enter or Retry still is).
    const { status } = latest.current;
    const answered =
      (status.kind === 'ready' || status.kind === 'stale') &&
      status.response.amount === amount &&
      status.response.from === from &&
      status.response.to === to;
    if (answered && handled.current === attempt) return;
    handled.current = attempt;

    const onlyTyped =
      previous !== null &&
      previous.from === from &&
      previous.to === to &&
      previous.attempt === attempt &&
      previous.ready === ready;

    const controller = new AbortController();
    const timer = setTimeout(
      () => {
        const id = ++nextId.current;
        dispatch({ type: 'requestStarted', id });
        currency.convert({ amount, from, to }, { signal: controller.signal }).then(
          (response) => {
            if (!controller.signal.aborted) dispatch({ type: 'converted', id, response });
          },
          (error: unknown) => {
            if (controller.signal.aborted) return;
            if (error instanceof ApiError) {
              dispatch({ type: 'failed', id, code: error.code, message: error.message });
            } else {
              dispatch({
                type: 'failed',
                id,
                code: 'UNKNOWN',
                message: 'Something went wrong. Try again.',
              });
            }
          },
        );
      },
      onlyTyped ? DEBOUNCE_MS : 0,
    );
    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [active, ready, amount, from, to, attempt, currency, dispatch]);

  const sendNow = useCallback(() => {
    setAttempt((n) => n + 1);
  }, []);

  // Coming back online retries a failure that the network caused.
  const failedForNetwork =
    state.status.kind === 'error' &&
    ['NETWORK_ERROR', 'TIMEOUT', 'RATES_UNAVAILABLE'].includes(state.status.code);
  useEffect(() => {
    if (!active || !failedForNetwork) return;
    window.addEventListener('online', sendNow);
    return () => {
      window.removeEventListener('online', sendNow);
    };
  }, [active, failedForNetwork, sendNow]);

  return { sendNow };
}
