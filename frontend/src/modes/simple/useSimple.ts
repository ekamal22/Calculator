import { useEffect, useRef, useState } from 'react';
import { useServices } from '../../api/services';
import { ApiError } from '../../api/http';
import { initialState, plan, settle, type SimpleKey } from './engine';

/** Serialises key presses, including those made while a request is pending. */
export function useSimple() {
  const { operations } = useServices();
  const [state, setState] = useState(initialState);
  const [busy, setBusy] = useState(false);
  const current = useRef(state);
  const queue = useRef<SimpleKey[]>([]);
  const running = useRef(false);
  const controller = useRef<AbortController | null>(null);
  const mounted = useRef(true);

  useEffect(() => {
    mounted.current = true;
    return () => {
      mounted.current = false;
      queue.current = [];
      controller.current?.abort();
    };
  }, []);

  async function drain() {
    if (running.current) return;
    running.current = true;
    try {
      while (queue.current.length && mounted.current) {
        const key = queue.current.shift();
        if (key === undefined) break;
        const planned = plan(current.current, key);
        current.current = planned.state;
        setState(current.current);
        if (!planned.calculation) continue;
        const abort = new AbortController();
        controller.current = abort;
        setBusy(true);
        try {
          const response = await operations.apply(planned.calculation.request, {
            signal: abort.signal,
          });
          if (abort.signal.aborted || !mounted.current) return;
          current.current = settle(planned, { response });
        } catch (error) {
          if (abort.signal.aborted || !mounted.current) return;
          current.current = settle(planned, {
            error:
              error instanceof ApiError ? error.message : 'Cannot reach the calculator service',
          });
        } finally {
          controller.current = null;
          if (mounted.current) setBusy(false);
        }
        setState(current.current);
      }
    } finally {
      running.current = false;
    }
  }
  function press(key: SimpleKey) {
    queue.current.push(key);
    void drain();
  }
  return { state, busy, press };
}
