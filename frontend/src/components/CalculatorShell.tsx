import type { ReactNode } from 'react';
import styles from './CalculatorShell.module.css';

export interface CalculatorShellProps {
  children: ReactNode;
  /** Mode-specific notes or attribution shown below the card content. */
  footer?: ReactNode;
}

/** The card every mode lives in: responsive frame, spacing and the footer slot. */
export function CalculatorShell({ children, footer }: CalculatorShellProps) {
  return (
    <div className={styles['shell']}>
      <div className={styles['body']}>{children}</div>
      {footer ? <footer className={styles['footer']}>{footer}</footer> : null}
    </div>
  );
}
