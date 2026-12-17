/**
 * Display helpers. They format strings that came from the API and never do
 * arithmetic: numbers are computed, rounded and parsed by the backend only.
 */

export interface Exponent {
  mantissa: string;
  exponent: string;
}

const EXPONENT_FORM = /^(-?\d(?:\.\d+)?)e([+-]?\d+)$/;

/**
 * Splits a display string in scientific notation, such as `1.5e+30`, into its
 * parts so it can be shown as 1.5 x 10^30. Returns null for plain decimals.
 */
export function splitExponent(display: string): Exponent | null {
  const match = EXPONENT_FORM.exec(display);
  if (!match) return null;
  const [, mantissa, exponent] = match;
  if (mantissa === undefined || exponent === undefined) return null;
  return { mantissa, exponent: exponent.replace(/^\+/, '') };
}

/**
 * Draws a leading hyphen-minus as the typographic minus sign, as a calculator
 * does. For people to read only: the backend accepts both and `exact` is sent
 * back unchanged.
 */
export function typographicMinus(display: string): string {
  return display.startsWith('-') ? `−${display.slice(1)}` : display;
}

/** Longest text shown at full size; longer values step the font size down. */
export function displaySize(display: string): 'normal' | 'long' | 'longer' {
  if (display.length > 18) return 'longer';
  if (display.length > 12) return 'long';
  return 'normal';
}
