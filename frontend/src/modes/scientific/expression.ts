/**
 * Pure helpers for editing the expression text. They work on strings and
 * selections only, so the caret behaviour is testable without a DOM.
 */

export interface Edit {
  text: string;
  /** Caret position (UTF-16 index) after the edit. */
  caret: number;
}

/** Replaces the selection [start, end) with `insert` and puts the caret after it. */
export function insertAt(text: string, start: number, end: number, insert: string): Edit {
  const from = clamp(Math.min(start, end), text.length);
  const to = clamp(Math.max(start, end), text.length);
  return { text: text.slice(0, from) + insert + text.slice(to), caret: from + insert.length };
}

/**
 * A function name with its opening parenthesis, as a function key inserts it.
 * Longer names come first so `sin⁻¹(` is not matched as a shorter name.
 */
const FUNCTION_OPENER =
  /(?:sin⁻¹|cos⁻¹|tan⁻¹|asin|acos|atan|sinh|cosh|tanh|sin|cos|tan|log2|log|ln|abs|sqrt|cbrt|exp|√|∛)\($/i;

/**
 * Deletes the selection; with nothing selected, a whole function opener such as
 * `sin⁻¹(` or `√(` before the caret (one key press inserted it, so one press
 * removes it), else the single character before the caret.
 */
export function backspaceAt(text: string, start: number, end: number): Edit {
  const from = clamp(Math.min(start, end), text.length);
  const to = clamp(Math.max(start, end), text.length);
  if (from !== to) return { text: text.slice(0, from) + text.slice(to), caret: from };
  if (from === 0) return { text, caret: 0 };
  const opener = FUNCTION_OPENER.exec(text.slice(0, from));
  if (opener) {
    const start = from - opener[0].length;
    return { text: text.slice(0, start) + text.slice(from), caret: start };
  }
  // Step over a surrogate pair as one character.
  const code = text.charCodeAt(from - 1);
  const width = code >= 0xdc00 && code <= 0xdfff && from >= 2 ? 2 : 1;
  return { text: text.slice(0, from - width) + text.slice(from), caret: from - width };
}

/**
 * Converts an API error position, counted in Unicode code points, into a UTF-16
 * index. Positions past the end map to the end of the text.
 */
export function codePointToIndex(text: string, position: number): number {
  let index = 0;
  let count = 0;
  for (const char of text) {
    if (count === position) return index;
    index += char.length;
    count += 1;
  }
  return text.length;
}

/** The UTF-16 length of the character at `index`, or 0 at the end of the text. */
export function characterLengthAt(text: string, index: number): number {
  const point = text.codePointAt(index);
  if (point === undefined) return 0;
  return point > 0xffff ? 2 : 1;
}

function clamp(value: number, max: number): number {
  return Math.max(0, Math.min(value, max));
}
