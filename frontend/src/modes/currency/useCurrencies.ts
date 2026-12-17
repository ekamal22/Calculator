import { useCallback, useEffect, useMemo, useRef, type Dispatch } from 'react';
import { ApiError } from '../../api/http';
import { useServices } from '../../api/services';
import { createSafeStorage } from '../../lib/storage';
import { loadPair } from './pair';
import type { CurrencyAction, ListStatus } from './reducer';

/**
 * Loads the currency list once, the first time the mode is active. A mode that
 * was never visited is never mounted, and a hidden one does not start a load,
 * so an inactive Currency mode makes no request (PRD C-15).
 */
export function useCurrencies(
  list: ListStatus,
  dispatch: Dispatch<CurrencyAction>,
  active: boolean,
): { retry: () => void } {
  const { currency } = useServices();
  const storage = useMemo(() => createSafeStorage(), []);
  const mounted = useRef(true);
  useEffect(() => {
    mounted.current = true;
    return () => {
      mounted.current = false;
    };
  }, []);

  const idle = list.kind === 'idle';
  useEffect(() => {
    if (!active || !idle) return;
    dispatch({ type: 'listLoading' });
    currency.currencies().then(
      (response) => {
        if (!mounted.current) return;
        dispatch({
          type: 'listLoaded',
          currencies: response.currencies,
          pair: loadPair(storage, response.currencies),
        });
      },
      (error: unknown) => {
        if (!mounted.current) return;
        dispatch({
          type: 'listFailed',
          message: error instanceof ApiError ? error.message : 'Something went wrong. Try again.',
        });
      },
    );
  }, [active, idle, currency, dispatch, storage]);

  const retry = useCallback(() => {
    dispatch({ type: 'listReset' });
  }, [dispatch]);
  return { retry };
}
