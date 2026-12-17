import type { ConvertResponse } from '../../api/currency';
import { displaySize } from '../../lib/display';
import { resultLines, updatingLine } from './format';
import styles from './ResultPanel.module.css';

export interface ResultPanelProps {
  /** The result to show, with its own labels, or null when there is none. */
  response: ConvertResponse | null;
  /** A newer answer is on its way: the result is the previous one. */
  updating: boolean;
  /** What to say when there is no result. */
  emptyText: string;
}

/**
 * The result readout. Every line is drawn from the response, never from the form
 * fields, so a result is always shown under the amount and currencies it was
 * calculated for, even while the fields already hold new values.
 *
 * It is local to Currency mode because it shows the amount, result, rate,
 * and publication and retrieval dates together. Like the shared Display, it
 * wraps long values rather than clipping significant digits.
 */
export function ResultPanel({ response, updating, emptyText }: ResultPanelProps) {
  if (!response) {
    return (
      <div className={styles['panel']} role="group" aria-label="Converted amount">
        <div className={styles['empty']}>{emptyText}</div>
      </div>
    );
  }
  const lines = resultLines(response);
  return (
    <div
      className={styles['panel']}
      role="group"
      aria-label="Converted amount"
      aria-busy={updating}
      data-updating={updating}
    >
      <div className={styles['amount']}>{lines.amount}</div>
      <div className={styles['result']} data-size={displaySize(lines.result)}>
        {lines.result}
      </div>
      <div className={styles['rate']}>{lines.rate}</div>
      <div className={styles['dates']}>{updating ? updatingLine(response) : lines.dates}</div>
    </div>
  );
}
