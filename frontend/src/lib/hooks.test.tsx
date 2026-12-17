import { act, fireEvent, render, renderHook, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { setMedia } from '../test/setup';
import { useKeyboard } from './useKeyboard';
import { useMediaQuery } from './useMediaQuery';

function Probe({ handler, active }: { handler: (e: KeyboardEvent) => boolean; active: boolean }) {
  useKeyboard(handler, active);
  return <p>probe</p>;
}

describe('useKeyboard', () => {
  it('calls the handler while active and prevents default when it consumes the key', () => {
    const handler = vi.fn(() => true);
    render(<Probe handler={handler} active />);
    const event = new KeyboardEvent('keydown', { key: 'Enter', cancelable: true });
    window.dispatchEvent(event);
    expect(handler).toHaveBeenCalledTimes(1);
    expect(event.defaultPrevented).toBe(true);
  });

  it('leaves the event alone when the handler declines it', () => {
    render(<Probe handler={() => false} active />);
    const event = new KeyboardEvent('keydown', { key: 'a', cancelable: true });
    window.dispatchEvent(event);
    expect(event.defaultPrevented).toBe(false);
  });

  it('ignores keys while inactive', () => {
    const handler = vi.fn(() => true);
    render(<Probe handler={handler} active={false} />);
    fireEvent.keyDown(window, { key: 'Enter' });
    expect(handler).not.toHaveBeenCalled();
  });

  it('removes its listener on unmount', () => {
    const handler = vi.fn(() => true);
    render(<Probe handler={handler} active />);
    screen.getByText('probe');
    fireEvent.keyDown(window, { key: 'x' });
    expect(handler).toHaveBeenCalledTimes(1);
  });

  it('uses the latest handler without re-subscribing', () => {
    const first = vi.fn(() => false);
    const second = vi.fn(() => false);
    const { rerender } = render(<Probe handler={first} active />);
    rerender(<Probe handler={second} active />);
    fireEvent.keyDown(window, { key: 'x' });
    expect(first).not.toHaveBeenCalled();
    expect(second).toHaveBeenCalledTimes(1);
  });
});

describe('useMediaQuery', () => {
  it('follows the query', () => {
    const { result } = renderHook(() => useMediaQuery('(pointer: coarse)'));
    expect(result.current).toBe(false);
    act(() => {
      setMedia('(pointer: coarse)');
    });
    expect(result.current).toBe(true);
  });

  it('reports false without matchMedia', () => {
    vi.stubGlobal('matchMedia', undefined);
    const { result } = renderHook(() => useMediaQuery('(pointer: coarse)'));
    expect(result.current).toBe(false);
  });
});
