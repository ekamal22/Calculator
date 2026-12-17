import type { KeyVariant } from '../../components/Key';

/*
 * The field shows calculator notation: the keys insert the same symbols they are
 * labelled with (π × ÷ − √ ∛ sin⁻¹ Ans). The backend accepts that notation and the
 * ASCII names (pi, *, /, -, sqrt, cbrt, asin, ans) alike, so typed or pasted ASCII
 * works unchanged and error positions are the same either way.
 */

/** What pressing a key does. */
export type KeyAction =
  | { kind: 'insert'; text: string }
  | { kind: 'backspace' }
  | { kind: 'clear' }
  | { kind: 'evaluate' };

export interface KeyDef {
  id: string;
  /** What the key shows. */
  label: string;
  /** Accessible name. */
  name: string;
  action: KeyAction;
  variant: KeyVariant;
}

export interface FunctionKeyDef extends KeyDef {
  /** `main` keys are always on the first page; `more` keys live behind the More key on narrow screens. */
  page: 'main' | 'more';
  /** What the key becomes while the Inverse toggle is on. */
  inverse?: Pick<KeyDef, 'label' | 'name' | 'action'>;
}

const insert = (text: string): KeyAction => ({ kind: 'insert', text });

function fn(
  id: string,
  label: string,
  name: string,
  text: string,
  page: 'main' | 'more' = 'main',
  inverse?: { label: string; name: string; text: string },
): FunctionKeyDef {
  const def: FunctionKeyDef = { id, label, name, action: insert(text), variant: 'function', page };
  if (inverse) {
    def.inverse = { label: inverse.label, name: inverse.name, action: insert(inverse.text) };
  }
  return def;
}

/** The function keys in grid order (four columns). */
export const functionKeys: readonly FunctionKeyDef[] = [
  fn('sin', 'sin', 'sin sine', 'sin(', 'main', {
    label: 'sin⁻¹',
    name: 'sin⁻¹ inverse sine',
    text: 'sin⁻¹(',
  }),
  fn('cos', 'cos', 'cos cosine', 'cos(', 'main', {
    label: 'cos⁻¹',
    name: 'cos⁻¹ inverse cosine',
    text: 'cos⁻¹(',
  }),
  fn('tan', 'tan', 'tan tangent', 'tan(', 'main', {
    label: 'tan⁻¹',
    name: 'tan⁻¹ inverse tangent',
    text: 'tan⁻¹(',
  }),
  fn('ln', 'ln', 'ln natural logarithm', 'ln('),
  fn('log', 'log', 'log logarithm base 10', 'log('),
  fn('logb', 'logᵇ', 'logᵇ logarithm with a chosen base', 'log('),
  fn('pow', 'xʸ', 'xʸ power', '^'),
  fn('sqrt', '√', 'square root', '√('),
  fn('fact', 'x!', 'x! factorial', '!'),
  fn('pi', 'π', 'pi', 'π'),
  fn('e', 'e', "e Euler's number", 'e'),
  fn('percent', '%', 'percent', '%'),
  fn('pow10', '10ˣ', '10ˣ ten to the power', '10^'),
  fn('powe', 'eˣ', 'eˣ e to the power', 'e^'),
  fn('ans', 'Ans', 'Ans previous answer', 'Ans'),
  fn('sinh', 'sinh', 'sinh hyperbolic sine', 'sinh(', 'more'),
  fn('cosh', 'cosh', 'cosh hyperbolic cosine', 'cosh(', 'more'),
  fn('tanh', 'tanh', 'tanh hyperbolic tangent', 'tanh(', 'more'),
  fn('cbrt', '∛', 'cube root', '∛(', 'more'),
  fn('abs', '|x|', '|x| absolute value', 'abs(', 'more'),
  fn('log2', 'log₂', 'log₂ logarithm base 2', 'log2(', 'more'),
];

/** The digits, operators and editing keys, in grid order (four columns). */
export const padKeys: readonly KeyDef[] = [
  { id: 'open', label: '(', name: 'open parenthesis', action: insert('('), variant: 'operator' },
  { id: 'close', label: ')', name: 'close parenthesis', action: insert(')'), variant: 'operator' },
  {
    id: 'comma',
    label: ',',
    name: 'comma, argument separator',
    action: insert(','),
    variant: 'operator',
  },
  { id: 'back', label: '⌫', name: 'backspace', action: { kind: 'backspace' }, variant: 'operator' },
  { id: '7', label: '7', name: '7', action: insert('7'), variant: 'digit' },
  { id: '8', label: '8', name: '8', action: insert('8'), variant: 'digit' },
  { id: '9', label: '9', name: '9', action: insert('9'), variant: 'digit' },
  { id: 'divide', label: '÷', name: 'divide', action: insert('÷'), variant: 'operator' },
  { id: '4', label: '4', name: '4', action: insert('4'), variant: 'digit' },
  { id: '5', label: '5', name: '5', action: insert('5'), variant: 'digit' },
  { id: '6', label: '6', name: '6', action: insert('6'), variant: 'digit' },
  { id: 'multiply', label: '×', name: 'multiply', action: insert('×'), variant: 'operator' },
  { id: '1', label: '1', name: '1', action: insert('1'), variant: 'digit' },
  { id: '2', label: '2', name: '2', action: insert('2'), variant: 'digit' },
  { id: '3', label: '3', name: '3', action: insert('3'), variant: 'digit' },
  { id: 'subtract', label: '−', name: 'subtract', action: insert('−'), variant: 'operator' },
  { id: '0', label: '0', name: '0', action: insert('0'), variant: 'digit' },
  { id: 'point', label: '.', name: 'decimal point', action: insert('.'), variant: 'digit' },
  { id: 'clear', label: 'C', name: 'C clear', action: { kind: 'clear' }, variant: 'operator' },
  { id: 'add', label: '+', name: 'add', action: insert('+'), variant: 'operator' },
];

export const equalsKey: KeyDef = {
  id: 'equals',
  label: '=',
  name: 'equals',
  action: { kind: 'evaluate' },
  variant: 'accent',
};
