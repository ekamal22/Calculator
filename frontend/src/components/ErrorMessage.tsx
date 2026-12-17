import styles from './ErrorMessage.module.css';

export interface ErrorMessageProps {
  /** Plain-language message, or null for none. Error codes are never shown. */
  message: string | null;
  id?: string;
}

/** An inline error, announced to assistive technology as an alert. */
export function ErrorMessage({ message, id }: ErrorMessageProps) {
  if (!message) return null;
  return (
    <div role="alert" id={id} className={styles['error']}>
      {message}
    </div>
  );
}
