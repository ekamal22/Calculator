import type { ButtonHTMLAttributes, ReactNode } from 'react';
import styles from './Key.module.css';

export type KeyVariant = 'digit' | 'operator' | 'function' | 'accent';

export interface KeyProps extends Omit<
  ButtonHTMLAttributes<HTMLButtonElement>,
  'onClick' | 'children' | 'aria-label'
> {
  /** What the key shows. */
  label: ReactNode;
  /** The accessible name, for example "ln natural logarithm" for the key labelled ln. */
  name: string;
  variant?: KeyVariant;
  onPress: () => void;
  /** Marks a toggle key as on. */
  pressed?: boolean;
  /** Columns the key spans in a Keypad. */
  span?: 1 | 2 | 3 | 4;
}

/**
 * A calculator key: a real button with a visible label and an accessible name.
 * Pointer presses do not take focus from the field being edited; keyboard
 * activation leaves focus on the key so a keypad can be tabbed through.
 */
export function Key({
  label,
  name,
  variant = 'digit',
  onPress,
  pressed,
  span = 1,
  className,
  ...rest
}: KeyProps) {
  const classes = [
    styles['key'],
    styles[variant],
    span > 1 ? styles[`span${String(span)}`] : '',
    className,
  ]
    .filter(Boolean)
    .join(' ');
  return (
    <button
      type="button"
      className={classes}
      aria-label={name}
      aria-pressed={pressed}
      onMouseDown={(event) => {
        event.preventDefault();
      }}
      onClick={onPress}
      {...rest}
    >
      {label}
    </button>
  );
}
