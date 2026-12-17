import { useCallback, useEffect, useReducer, useRef, type RefObject } from 'react';
import { ApiError } from '../../api/http';
import { useServices } from '../../api/services';
import type { AngleUnit, EvaluateRequest } from '../../api/types';
import { backspaceAt, insertAt } from './expression';
import type { KeyAction } from './keys';
import { initialState, reducer, type ScientificState } from './reducer';

export interface Scientific {
  state: ScientificState;
  /** The field's text changed by typing or pasting. */
  typed: (text: string) => void;
  /** Performs a key's action at the field's current selection. */
  press: (action: KeyAction) => void;
  evaluate: () => void;
  clear: () => void;
  setAngleUnit: (unit: AngleUnit) => void;
  toggleInverse: () => void;
  restore: (id: number) => void;
  clearHistory: () => void;
}

/**
 * Connects the reducer to the evaluate endpoint. The exact value of the last
 * result is what `ans` means: it is sent back as `exact`, never as the rounded
 * display string.
 */
export function useScientific(inputRef: RefObject<HTMLInputElement | null>): Scientific {
  const { scientific } = useServices();
  const [state, dispatch] = useReducer(reducer, initialState);
  const latest = useRef(state);
  const inflight = useRef<AbortController | null>(null);

  useEffect(() => {
    latest.current = state;
  });
  useEffect(
    () => () => {
      inflight.current?.abort();
    },
    [],
  );

  /** Any edit, and any change of angle unit, makes an in-flight answer stale, so it is cancelled. */
  const cancel = useCallback(() => {
    inflight.current?.abort();
    inflight.current = null;
  }, []);

  const selection = useCallback((): [number, number] => {
    const field = inputRef.current;
    const length = latest.current.expression.length;
    return [field?.selectionStart ?? length, field?.selectionEnd ?? length];
  }, [inputRef]);

  const evaluate = useCallback(() => {
    const { expression, angleUnit, ans } = latest.current;
    cancel();
    const controller = new AbortController();
    inflight.current = controller;
    dispatch({ type: 'evaluating' });

    const request: EvaluateRequest = { expression, angleUnit };
    if (ans) request.ans = ans.exact;

    scientific.evaluate(request, { signal: controller.signal }).then(
      (response) => {
        if (!controller.signal.aborted) dispatch({ type: 'evaluated', response });
      },
      (error: unknown) => {
        if (controller.signal.aborted) return;
        if (error instanceof ApiError) {
          dispatch({
            type: 'failed',
            code: error.code,
            message: error.message,
            position: error.position,
          });
        } else {
          dispatch({
            type: 'failed',
            code: 'UNKNOWN',
            message: 'Something went wrong. Try again.',
            position: undefined,
          });
        }
      },
    );
  }, [cancel, scientific]);

  const typed = useCallback(
    (text: string) => {
      cancel();
      dispatch({ type: 'typed', text });
    },
    [cancel],
  );

  const clear = useCallback(() => {
    cancel();
    dispatch({ type: 'cleared' });
  }, [cancel]);

  const press = useCallback(
    (action: KeyAction) => {
      switch (action.kind) {
        case 'insert': {
          const [start, end] = selection();
          cancel();
          const edit = insertAt(latest.current.expression, start, end, action.text);
          dispatch({ type: 'edited', text: edit.text, caret: edit.caret });
          break;
        }
        case 'backspace': {
          const [start, end] = selection();
          cancel();
          const edit = backspaceAt(latest.current.expression, start, end);
          dispatch({ type: 'edited', text: edit.text, caret: edit.caret });
          break;
        }
        case 'clear':
          clear();
          break;
        case 'evaluate':
          evaluate();
          break;
      }
    },
    [cancel, clear, evaluate, selection],
  );

  return {
    state,
    typed,
    press,
    evaluate,
    clear,
    setAngleUnit: useCallback(
      (unit: AngleUnit) => {
        // Selecting the unit already in use changes nothing and must not cancel
        // a request that is still valid.
        if (unit === latest.current.angleUnit) return;
        cancel();
        dispatch({ type: 'angleUnitSet', unit });
      },
      [cancel],
    ),
    toggleInverse: useCallback(() => {
      dispatch({ type: 'inverseToggled' });
    }, []),
    restore: useCallback(
      (id: number) => {
        cancel();
        dispatch({ type: 'historyRestored', id });
      },
      [cancel],
    ),
    clearHistory: useCallback(() => {
      dispatch({ type: 'historyCleared' });
    }, []),
  };
}
