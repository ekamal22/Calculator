/**
 * The amount policy of PRD 8.1 and ARCHITECTURE 4.5 (decision D44), mirrored from
 * the service: surrounding spaces and tabs are ignored, then 1 to 15 digits with
 * an optional decimal point and up to 6 decimals ("250", "250.", "12.5"), or a
 * decimal point followed by 1 to 6 digits (".5"). No sign, exponent, thousands
 * separator or inner space.
 *
 * This is a pattern check on text. It never parses, rounds or computes the
 * number: the service does that. The wording matches the service's messages and
 * is pinned by the shared contract fixture, which both sides replay.
 */

export type AmountCheck =
  | { kind: 'empty'; message: string }
  | { kind: 'valid'; amount: string }
  | { kind: 'invalid'; message: string };

const PATTERN = /^(?:[0-9]{1,15}(?:\.[0-9]{0,6})?|\.[0-9]{1,6})$/;
const DIGITS = /^[0-9]*$/;

export const AMOUNT_MESSAGES = {
  empty: 'Enter an amount',
  negative: 'Amount cannot be negative',
  digits: 'Use at most 15 digits before the decimal point',
  decimals: 'Use at most 6 decimal places',
  format: 'Enter a plain number such as 250 or 12.5',
} as const;

/** Removes surrounding spaces and tabs, the only whitespace the policy ignores. */
export function trimAmount(text: string): string {
  return text.replace(/^[ \t]+|[ \t]+$/g, '');
}

function problem(text: string): string {
  if (text === '') return AMOUNT_MESSAGES.empty;
  if (text.startsWith('-')) return AMOUNT_MESSAGES.negative;
  const point = text.indexOf('.');
  const whole = point < 0 ? text : text.slice(0, point);
  const fraction = point < 0 ? '' : text.slice(point + 1);
  if (DIGITS.test(whole) && DIGITS.test(fraction) && (whole !== '' || fraction !== '')) {
    if (whole.length > 15) return AMOUNT_MESSAGES.digits;
    if (fraction.length > 6) return AMOUNT_MESSAGES.decimals;
  }
  return AMOUNT_MESSAGES.format;
}

/** Checks the text of the amount field. An empty field is idle, not an error. */
export function validateAmount(input: string): AmountCheck {
  const text = trimAmount(input);
  if (PATTERN.test(text)) return { kind: 'valid', amount: text };
  if (text === '') return { kind: 'empty', message: AMOUNT_MESSAGES.empty };
  return { kind: 'invalid', message: problem(text) };
}
