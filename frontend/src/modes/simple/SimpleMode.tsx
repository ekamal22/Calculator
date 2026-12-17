import { CalculatorShell } from '../../components/CalculatorShell';
import { Display } from '../../components/Display';
import { ErrorMessage } from '../../components/ErrorMessage';
import { Key } from '../../components/Key';
import { Keypad } from '../../components/Keypad';
import { useKeyboard } from '../../lib/useKeyboard';
import type { ModeProps } from '../types';
import { secondary } from './engine';
import { keyboardKey, keys } from './keys';
import { useSimple } from './useSimple';
import styles from './SimpleMode.module.css';

export default function SimpleMode({ active }: ModeProps) {
  const { state, busy, press } = useSimple();
  useKeyboard((event) => {
    if (event.ctrlKey || event.altKey || event.metaKey) return false;
    const target = event.target;
    if (
      target instanceof Element &&
      target.closest('input, textarea, select, [contenteditable="true"]')
    )
      return false;
    // Buttons and links must retain native Enter/Space activation (including tabs).
    if (event.key === 'Enter' && target instanceof Element && target.closest('button, a, summary'))
      return false;
    const key = keyboardKey(event.key);
    if (key === undefined) return false;
    press(key);
    return true;
  }, active);
  return (
    <div className={styles['simple']}>
      <CalculatorShell>
        <Display
          label="Simple calculator display"
          value={state.error ? 'Error' : state.current.display}
          secondary={secondary(state)}
          busy={busy}
          live={active}
        />
        <ErrorMessage message={state.error} />
        <Keypad label="Simple calculator keys" columns={4}>
          {keys.map((key) => (
            <Key
              key={key.key}
              label={key.label}
              name={key.name}
              variant={key.variant}
              onPress={() => press(key.key)}
            />
          ))}
        </Keypad>
      </CalculatorShell>
    </div>
  );
}
