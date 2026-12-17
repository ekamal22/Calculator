import { ToolButton } from '../../components/ToolButton';
import { typographicMinus } from '../../lib/display';
import type { HistoryEntry } from './reducer';
import styles from './HistoryPanel.module.css';

export interface HistoryPanelProps {
  id: string;
  entries: readonly HistoryEntry[];
  onRestore: (id: number) => void;
  onClear: () => void;
}

/** The session history: newest first, selecting an entry restores its expression. */
export function HistoryPanel({ id, entries, onRestore, onClear }: HistoryPanelProps) {
  return (
    <section id={id} aria-label="History" className={styles['panel']}>
      {entries.length === 0 ? (
        <p className={styles['empty']}>No calculations yet.</p>
      ) : (
        <>
          <ol className={styles['list']}>
            {entries.map((entry) => (
              <li key={entry.id}>
                <button
                  type="button"
                  className={styles['entry']}
                  aria-label={`${entry.expression} equals ${entry.result}, ${entry.angleUnit}. Restore expression`}
                  onClick={() => {
                    onRestore(entry.id);
                  }}
                >
                  <span className={styles['expression']}>{entry.expression}</span>
                  <span className={styles['result']}>= {typographicMinus(entry.result)}</span>
                </button>
              </li>
            ))}
          </ol>
          <ToolButton label="Clear history" name="Clear history" onPress={onClear} />
        </>
      )}
    </section>
  );
}
