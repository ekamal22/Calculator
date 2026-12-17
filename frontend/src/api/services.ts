import { createContext, useContext } from 'react';
import { createHttpClient, type HttpClient } from './http';
// [M2] import { createOperationsApi, type OperationsApi } from './operations';
import { createScientificApi, type ScientificApi } from './scientific';
// [M3] import { createCurrencyApi, type CurrencyApi } from './currency';

/**
 * One member per feature API. Components depend on these interfaces, so tests
 * inject fakes and a mode never touches `fetch` directly.
 *
 * Registration points for the remaining modes (keep the tab order). Each mode
 * owns three lines: its import, its interface member and its factory entry.
 *   - Simple mode replaces the three lines marked [M2], before `scientific`.
 *   - Currency mode replaces the three lines marked [M3], after `scientific`.
 * A mode keeps its wire types in its own api file, never in `types.ts`, and
 * tests build services with `fakeServices()` (src/test/render.tsx), so nothing
 * else in this file or in the shared test helpers changes when a mode is added.
 */
export interface ApiServices {
  // [M2] operations: OperationsApi
  scientific: ScientificApi;
  // [M3] currency: CurrencyApi
}

export function createApiServices(http: HttpClient = createHttpClient()): ApiServices {
  return {
    // [M2] operations: createOperationsApi(http),
    scientific: createScientificApi(http),
    // [M3] currency: createCurrencyApi(http),
  };
}

export const ServicesContext = createContext<ApiServices | null>(null);

/** The injected services. Throws outside a provider, which is a programming error. */
export function useServices(): ApiServices {
  const services = useContext(ServicesContext);
  if (!services) throw new Error('useServices must be used inside <ServicesContext>');
  return services;
}
