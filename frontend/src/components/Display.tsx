import { displaySize, splitExponent, typographicMinus } from '../lib/display';
import styles from './Display.module.css';

export interface DisplayProps {
  /** The main value, as the backend formatted it. */
  value: string;
  /** A smaller line above or below, such as the exact fraction. */
  secondary?: string;
  /** Shows a busy indicator without changing the layout. */
  busy?: boolean;
  /** Makes the display a polite live region (for modes without a LiveRegion). */
  live?: boolean;
  /** Accessible name of the display. */
  label?: string;
}

/**
 * The value readout. Scientific notation such as 1.5e+30 is drawn as 1.5 x 10^30
 * while assistive technology reads the original string.
 */
export function Display({ value, secondary, busy = false, live = false, label }: DisplayProps) {
  const parts = splitExponent(value);
  // A name is only allowed on an element with a role, so a labelled display is a group.
  const roleProps = live
    ? { role: 'status', 'aria-live': 'polite' as const }
    : label
      ? { role: 'group' }
      : {};
  return (
    <div className={styles['display']} aria-busy={busy} aria-label={label} {...roleProps}>
      {secondary ? <div className={styles['secondary']}>{secondary}</div> : null}
      <div className={styles['primary']} data-size={displaySize(value)}>
        {parts ? (
          <>
            <span className="sr-only">{value}</span>
            <span aria-hidden="true">
              {typographicMinus(parts.mantissa)}
              {'×10'}
              <sup>{typographicMinus(parts.exponent)}</sup>
            </span>
          </>
        ) : (
          typographicMinus(value) || ' '
        )}
        {busy ? <span className={styles['busy']} aria-hidden="true" /> : null}
      </div>
    </div>
  );
}
