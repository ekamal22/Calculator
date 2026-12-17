import { useRef, type KeyboardEvent } from 'react';
import styles from './ModeTabs.module.css';

export interface TabItem {
  id: string;
  label: string;
}

export interface ModeTabsProps {
  tabs: readonly TabItem[];
  activeId: string;
  onSelect: (id: string) => void;
  /** DOM id of the tab button, for aria-labelledby on the panel. */
  tabId: (id: string) => string;
  /** DOM id of the panel the tab controls. */
  panelId: (id: string) => string;
}

/**
 * A WAI-ARIA tablist with a roving tabindex. Left and Right move between tabs
 * (wrapping), Home and End jump to the first and last. Moving focus selects.
 */
export function ModeTabs({ tabs, activeId, onSelect, tabId, panelId }: ModeTabsProps) {
  const refs = useRef(new Map<string, HTMLButtonElement>());

  const move = (to: number) => {
    const target = tabs[(to + tabs.length) % tabs.length];
    if (!target) return;
    onSelect(target.id);
    refs.current.get(target.id)?.focus();
  };

  const onKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    const current = tabs.findIndex((t) => t.id === activeId);
    switch (event.key) {
      case 'ArrowRight':
        move(current + 1);
        break;
      case 'ArrowLeft':
        move(current - 1);
        break;
      case 'Home':
        move(0);
        break;
      case 'End':
        move(tabs.length - 1);
        break;
      default:
        return;
    }
    event.preventDefault();
  };

  return (
    // The arrow keys are handled on the tablist; each tab is a focusable button.
    <div
      role="tablist"
      aria-label="Calculator mode"
      className={styles['tabs']}
      onKeyDown={onKeyDown}
    >
      {tabs.map((tab) => {
        const selected = tab.id === activeId;
        return (
          <button
            key={tab.id}
            ref={(node) => {
              if (node) refs.current.set(tab.id, node);
              else refs.current.delete(tab.id);
            }}
            type="button"
            role="tab"
            id={tabId(tab.id)}
            aria-selected={selected}
            aria-controls={panelId(tab.id)}
            tabIndex={selected ? 0 : -1}
            className={styles['tab']}
            onClick={() => {
              onSelect(tab.id);
            }}
          >
            {tab.label}
          </button>
        );
      })}
    </div>
  );
}
