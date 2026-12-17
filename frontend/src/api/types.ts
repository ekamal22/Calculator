/**
 * Wire types shared by every feature API. They mirror the contract in
 * ARCHITECTURE.md section 6 and the fixtures in contract/.
 */

/**
 * A calculation result. `result` is the display string (at most 15 significant
 * digits) and is for people only. `exact` is the exact value, `n` or `n/d`; it
 * is opaque to the client and is sent back wherever a number is accepted, so
 * display rounding never feeds a calculation.
 */
export interface NumericResult {
  result: string;
  exact: string;
}

export type AngleUnit = 'degrees' | 'radians';

export interface EvaluateRequest {
  expression: string;
  angleUnit?: AngleUnit;
  /** The previous result as an exact token, never its display string. */
  ans?: string;
}

export interface EvaluateResponse extends NumericResult {
  expression: string;
  angleUnit: AngleUnit;
}

/** The error envelope every endpoint uses. */
export interface ErrorEnvelope {
  error: { code: string; message: string; position?: number };
}
