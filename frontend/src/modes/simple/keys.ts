import type { KeyVariant } from '../../components/Key';
import type { SimpleKey } from './engine';

interface KeyDefinition {
  key: SimpleKey;
  label: string;
  name: string;
  variant: KeyVariant;
}
const k = (
  key: SimpleKey,
  label: string,
  name: string,
  variant: KeyVariant = 'function',
): KeyDefinition => ({ key, label, name, variant });
export const keys: readonly KeyDefinition[] = [
  k('percent', '%', 'percent'),
  k('clearEntry', 'CE', 'CE clear entry'),
  k('clear', 'C', 'C clear all'),
  k('backspace', '⌫', 'backspace'),
  k('reciprocal', '1/x', '1/x reciprocal'),
  k('square', 'x²', 'x² square'),
  k('sqrt', '√', 'square root'),
  k('divide', '÷', 'divide', 'operator'),
  k('7', '7', '7', 'digit'),
  k('8', '8', '8', 'digit'),
  k('9', '9', '9', 'digit'),
  k('multiply', '×', 'multiply', 'operator'),
  k('4', '4', '4', 'digit'),
  k('5', '5', '5', 'digit'),
  k('6', '6', '6', 'digit'),
  k('subtract', '−', 'subtract', 'operator'),
  k('1', '1', '1', 'digit'),
  k('2', '2', '2', 'digit'),
  k('3', '3', '3', 'digit'),
  k('add', '+', 'add', 'operator'),
  k('negate', '±', 'toggle sign'),
  k('0', '0', '0', 'digit'),
  k('.', '.', 'decimal point', 'digit'),
  k('equals', '=', 'equals', 'accent'),
];
const keyboard: Record<string, SimpleKey> = {
  '+': 'add',
  '-': 'subtract',
  '*': 'multiply',
  '/': 'divide',
  '×': 'multiply',
  '÷': 'divide',
  '−': 'subtract',
  '=': 'equals',
  Enter: 'equals',
  Backspace: 'backspace',
  Escape: 'clear',
  '%': 'percent',
  '.': '.',
};
export function keyboardKey(key: string): SimpleKey | undefined {
  if (/^[0-9]$/.test(key)) return key as SimpleKey;
  return Object.hasOwn(keyboard, key) ? keyboard[key] : undefined;
}
