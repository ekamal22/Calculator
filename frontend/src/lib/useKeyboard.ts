import { useEffect, useRef } from 'react';

/**
 * A window-level key handler that is active only while `active` is true, so a
 * mode that is mounted but hidden never reacts to keys. The handler returns
 * true when it consumed the event, which then has its default prevented.
 */
export function useKeyboard(handler: (event: KeyboardEvent) => boolean, active: boolean): void {
  const latest = useRef(handler);
  useEffect(() => {
    latest.current = handler;
  });

  useEffect(() => {
    if (!active) return;
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.defaultPrevented || event.isComposing) return;
      if (latest.current(event)) event.preventDefault();
    };
    window.addEventListener('keydown', onKeyDown);
    return () => {
      window.removeEventListener('keydown', onKeyDown);
    };
  }, [active]);
}
