import { Suspense, lazy, useEffect, useMemo, useState, type ComponentType } from 'react';
import { ServicesContext, createApiServices, type ApiServices } from './api/services';
import { ModeTabs } from './components/ModeTabs';
import { modes, type ModeDefinition } from './modes/registry';
import type { ModeProps } from './modes/types';
import styles from './App.module.css';

const tabId = (id: string) => `tab-${id}`;
const panelId = (id: string) => `panel-${id}`;

function modeFromHash(hash: string, available: readonly ModeDefinition[]): string {
  const wanted = hash.replace(/^#\/?/, '');
  const match = available.find((mode) => mode.id === wanted);
  return (match ?? available[0])?.id ?? '';
}

export interface AppProps {
  /** Injected in tests; the real services talk to the backend. */
  services?: ApiServices;
  /** Injected in tests to exercise tab handling with several modes. */
  modeList?: readonly ModeDefinition[];
}

/**
 * The application shell: a tab per registered mode. Modes load on first visit
 * and then stay mounted (hidden), so each keeps its expression and history.
 */
export default function App({ services, modeList = modes }: AppProps) {
  const apiServices = useMemo(() => services ?? createApiServices(), [services]);
  const components = useMemo(() => {
    const map = new Map<string, ComponentType<ModeProps>>();
    for (const mode of modeList) map.set(mode.id, lazy(mode.load));
    return map;
  }, [modeList]);

  const [activeId, setActiveId] = useState(() => modeFromHash(window.location.hash, modeList));
  const [visited, setVisited] = useState<ReadonlySet<string>>(() => new Set([activeId]));

  useEffect(() => {
    const onHashChange = () => {
      const next = modeFromHash(window.location.hash, modeList);
      setActiveId(next);
      setVisited((seen) => (seen.has(next) ? seen : new Set(seen).add(next)));
    };
    window.addEventListener('hashchange', onHashChange);
    return () => {
      window.removeEventListener('hashchange', onHashChange);
    };
  }, [modeList]);

  const select = (id: string) => {
    setActiveId(id);
    setVisited((seen) => (seen.has(id) ? seen : new Set(seen).add(id)));
    window.history.replaceState(null, '', `#${id}`);
  };

  return (
    <ServicesContext.Provider value={apiServices}>
      <div className={styles['app']}>
        <header className={styles['header']}>
          <h1 className={styles['title']}>Calculator</h1>
        </header>
        <main className={styles['main']}>
          {modeList.length > 1 ? (
            <ModeTabs
              tabs={modeList}
              activeId={activeId}
              onSelect={select}
              tabId={tabId}
              panelId={panelId}
            />
          ) : null}
          {modeList.map((mode) => {
            const Mode = components.get(mode.id);
            const isActive = mode.id === activeId;
            if (!Mode) return null;
            return (
              <div
                key={mode.id}
                role={modeList.length > 1 ? 'tabpanel' : undefined}
                id={panelId(mode.id)}
                aria-labelledby={modeList.length > 1 ? tabId(mode.id) : undefined}
                hidden={!isActive}
              >
                {visited.has(mode.id) ? (
                  <Suspense fallback={<p className={styles['loading']}>Loading {mode.label}...</p>}>
                    <Mode active={isActive} />
                  </Suspense>
                ) : null}
              </div>
            );
          })}
        </main>
      </div>
    </ServicesContext.Provider>
  );
}
