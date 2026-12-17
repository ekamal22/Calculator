import type { ReactNode } from 'react';
import styles from './Keypad.module.css';

export interface KeypadProps {
  /** Accessible name of the group, for example "Digits and operators". */
  label: string;
  /** Number of grid columns. */
  columns: 3 | 4 | 5 | 6;
  children: ReactNode;
  className?: string;
  [dataAttribute: `data-${string}`]: string | undefined;
}

/** A grid of keys. Keys may span columns through their `span` prop. */
export function Keypad({ label, columns, children, className, ...data }: KeypadProps) {
  return (
    <div
      role="group"
      aria-label={label}
      className={[styles['keypad'], className].filter(Boolean).join(' ')}
      data-columns={columns}
      {...data}
    >
      {children}
    </div>
  );
}
