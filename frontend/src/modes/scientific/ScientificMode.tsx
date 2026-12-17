import { useId, useLayoutEffect, useRef, useState } from 'react';
import { CalculatorShell } from '../../components/CalculatorShell';
import { Display } from '../../components/Display';
import { ErrorMessage } from '../../components/ErrorMessage';
import { Key } from '../../components/Key';
import { Keypad } from '../../components/Keypad';
import { LiveRegion } from '../../components/LiveRegion';
import { ToolButton } from '../../components/ToolButton';
import { useKeyboard } from '../../lib/useKeyboard';
import { useMediaQuery } from '../../lib/useMediaQuery';
import type { ModeProps } from '../types';
import { HistoryPanel } from './HistoryPanel';
import { equalsKey, functionKeys, padKeys } from './keys';
import styles from './ScientificMode.module.css';
import { useScientific } from './useScientific';

/** Elements that handle Enter themselves (activating a button or link, choosing in a list). */
function handlesEnter(target: EventTarget | null): boolean {
  return target instanceof Element && target.closest('button, a, select, summary') !== null;
}

/**
 * Scientific mode: an expression field, the shared keypad components, and a
 * session history. All state transitions live in the reducer and all requests
 * in useScientific; this component only wires them to the DOM.
 */
export default function ScientificMode({ active }: ModeProps) {
  const inputRef = useRef<HTMLInputElement>(null);
  const {
    state,
    typed,
    press,
    evaluate,
    clear,
    setAngleUnit,
    toggleInverse,
    restore,
    clearHistory,
  } = useScientific(inputRef);
  const [showMore, setShowMore] = useState(false);
  const [showHistory, setShowHistory] = useState(false);
  const [showKeyboard, setShowKeyboard] = useState(false);
  const coarse = useMediaQuery('(pointer: coarse)');
  const ids = useId();
  const errorId = `${ids}-error`;
  const historyId = `${ids}-history`;

  // On touch screens the on-screen keys are the primary input, so the system
  // keyboard stays closed unless the user asks for it.
  const keyboardHidden = coarse && !showKeyboard;

  useKeyboard((event) => {
    if (event.ctrlKey || event.metaKey || event.altKey) return false;
    if (event.key === 'Enter' && !handlesEnter(event.target)) {
      evaluate();
      return true;
    }
    if (event.key === 'Escape') {
      clear();
      return true;
    }
    return false;
  }, active);

  const selection = state.selection;
  useLayoutEffect(() => {
    const field = inputRef.current;
    if (!selection || !field) return;
    if (selection.focus) field.focus({ preventScroll: false });
    field.setSelectionRange(selection.start, selection.end);
    // Only a new request (a new version) moves the selection.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [selection?.version]);

  const error = state.status.kind === 'error' ? state.status : null;
  const result = state.status.kind === 'result' ? state.status : null;
  const exactIsFraction = result?.exact.includes('/') ?? false;

  return (
    <CalculatorShell>
      <div className={styles['toolbar']}>
        <div role="group" aria-label="Angle unit" className={styles['segment']}>
          <ToolButton
            label="DEG"
            name="DEG Degrees"
            pressed={state.angleUnit === 'degrees'}
            onPress={() => {
              setAngleUnit('degrees');
            }}
          />
          <ToolButton
            label="RAD"
            name="RAD Radians"
            pressed={state.angleUnit === 'radians'}
            onPress={() => {
              setAngleUnit('radians');
            }}
          />
        </div>
        <ToolButton
          label="Inv"
          name="Inv Inverse functions"
          pressed={state.inverse}
          onPress={toggleInverse}
        />
        <ToolButton
          label="History"
          name="History"
          expanded={showHistory}
          aria-controls={historyId}
          onPress={() => {
            setShowHistory((open) => !open);
          }}
        />
        {coarse ? (
          <ToolButton
            label="Keyboard"
            name="Keyboard"
            pressed={showKeyboard}
            onPress={() => {
              setShowKeyboard((on) => !on);
            }}
          />
        ) : null}
      </div>

      <div className={styles['field']}>
        <label htmlFor={`${ids}-expression`} className="sr-only">
          Expression
        </label>
        <input
          ref={inputRef}
          id={`${ids}-expression`}
          className={styles['input']}
          type="text"
          value={state.expression}
          onChange={(event) => {
            typed(event.target.value);
          }}
          inputMode={keyboardHidden ? 'none' : 'text'}
          autoComplete="off"
          autoCorrect="off"
          autoCapitalize="off"
          spellCheck={false}
          enterKeyHint="go"
          placeholder="Enter expression"
          aria-invalid={error ? true : undefined}
          aria-describedby={error ? errorId : undefined}
        />
      </div>

      <Display
        label="Result"
        value={result?.result ?? ''}
        busy={state.status.kind === 'loading'}
        {...(exactIsFraction && result ? { secondary: `exact ${result.exact}` } : {})}
      />
      <ErrorMessage id={errorId} message={error?.message ?? null} />
      <LiveRegion message={state.announcement} />

      {showHistory ? (
        <HistoryPanel
          id={historyId}
          entries={state.history}
          onRestore={restore}
          onClear={clearHistory}
        />
      ) : null}

      <div className={styles['keys']}>
        <div className={styles['functions']} data-more={showMore}>
          <Keypad label="Functions" columns={4}>
            {functionKeys.map((key) => {
              const shown = state.inverse && key.inverse ? { ...key, ...key.inverse } : key;
              return (
                <Key
                  key={key.id}
                  label={shown.label}
                  name={shown.name}
                  variant="function"
                  data-page={key.page}
                  onPress={() => {
                    press(shown.action);
                  }}
                />
              );
            })}
            <Key
              label={showMore ? 'Back' : 'More'}
              name={showMore ? 'Back to main functions' : 'More functions'}
              variant="function"
              className={styles['moreToggle']}
              onPress={() => {
                setShowMore((on) => !on);
              }}
            />
          </Keypad>
        </div>
        <div className={styles['pad']}>
          <Keypad label="Digits and operators" columns={4}>
            {padKeys.map((key) => (
              <Key
                key={key.id}
                label={key.label}
                name={key.name}
                variant={key.variant}
                onPress={() => {
                  press(key.action);
                }}
              />
            ))}
            <Key
              label={equalsKey.label}
              name={equalsKey.name}
              variant={equalsKey.variant}
              span={4}
              onPress={() => {
                press(equalsKey.action);
              }}
            />
          </Keypad>
        </div>
      </div>
    </CalculatorShell>
  );
}
