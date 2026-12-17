import { render, type RenderResult } from '@testing-library/react';
import axe from 'axe-core';
import type { ReactElement } from 'react';
import { expect } from 'vitest';
import { ServicesContext, type ApiServices } from '../api/services';
import type { EvaluateResponse } from '../api/types';

/**
 * A stand-in for a feature API that a test did not provide. Reading it is safe
 * (a mode may destructure every service it could use), but calling any method
 * fails with the name of the method, so a test never silently reaches a real
 * or missing service.
 */
function unprovided(feature: string): object {
  return new Proxy(
    {},
    {
      get(_target, method) {
        if (typeof method !== 'string' || method === 'then') return undefined;
        return () => {
          throw new Error(
            `Unexpected call to services.${feature}.${method}: the test did not provide it`,
          );
        };
      },
    },
  );
}

/**
 * The services a test needs, and nothing else: pass only the features under
 * test. Every other feature is an unprovided stand-in (see above), so adding a
 * member to ApiServices never requires editing this helper or the tests of
 * other modes.
 */
export function fakeServices(overrides: Partial<ApiServices> = {}): ApiServices {
  const provided = new Map<string, unknown>(Object.entries(overrides));
  return new Proxy(overrides as ApiServices, {
    get(_target, key) {
      if (typeof key !== 'string' || key === 'then') return undefined;
      return provided.has(key) ? provided.get(key) : unprovided(key);
    },
  });
}

/** Services with only the Scientific evaluate function provided. */
export function servicesWith(evaluate: ApiServices['scientific']['evaluate']): ApiServices {
  return fakeServices({ scientific: { evaluate } });
}

export function renderWithServices(ui: ReactElement, services: ApiServices): RenderResult {
  return render(<ServicesContext.Provider value={services}>{ui}</ServicesContext.Provider>);
}

export function response(
  expression: string,
  result: string,
  exact = result,
  angleUnit: EvaluateResponse['angleUnit'] = 'degrees',
): EvaluateResponse {
  return { expression, angleUnit, result, exact };
}

/** Fails the test on any axe violation. Colour contrast needs real layout, so it is checked on the tokens instead. */
export async function expectNoAxeViolations(container: Element): Promise<void> {
  const results = await axe.run(container, { rules: { 'color-contrast': { enabled: false } } });
  const summary = results.violations.map(
    (v) => `${v.id}: ${v.nodes.map((n) => n.html).join(' | ')}`,
  );
  expect(summary).toEqual([]);
}
