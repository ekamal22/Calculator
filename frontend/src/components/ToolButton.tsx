import type { ButtonHTMLAttributes } from 'react';
import styles from './ToolButton.module.css';

export interface ToolButtonProps extends Omit<
  ButtonHTMLAttributes<HTMLButtonElement>,
  'onClick' | 'aria-label' | 'children'
> {
  /** Visible text. */
  label: string;
  /** Accessible name; it should contain the visible text. */
  name: string;
  onPress: () => void;
  /** Marks a toggle as on (aria-pressed). */
  pressed?: boolean;
  /** Marks a button that shows or hides a region (aria-expanded). */
  expanded?: boolean;
}

/** A compact toggle or action button for option rows. */
export function ToolButton({
  label,
  name,
  onPress,
  pressed,
  expanded,
  className,
  ...rest
}: ToolButtonProps) {
  return (
    <button
      type="button"
      className={[styles['tool'], className].filter(Boolean).join(' ')}
      aria-label={name}
      aria-pressed={pressed}
      aria-expanded={expanded}
      onClick={onPress}
      {...rest}
    >
      {label}
    </button>
  );
}
