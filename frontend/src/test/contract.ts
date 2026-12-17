import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';

export interface ContractCase {
  name: string;
  /**
   * The server condition the case assumes, for endpoints whose answer depends on
   * outside data (for example `fresh`, `stale` or `unavailable` exchange rates).
   * Absent means the endpoint has a single condition. The backend replay builds a
   * handler for each state; the frontend selects a state with `forState`.
   */
  state?: string;
  request?: unknown;
  status: number;
  response: unknown;
}

export interface ContractFixture {
  description: string;
  method: 'GET' | 'POST';
  path: string;
  cases: ContractCase[];
}

/** Loads a shared fixture from the repository's contract/ folder, the same files the backend tests replay. */
export function loadFixture(name: string): ContractFixture {
  // Vitest runs from the frontend folder, so the shared fixtures sit one level up.
  const file = resolve(process.cwd(), '..', 'contract', `${name}.json`);
  return JSON.parse(readFileSync(file, 'utf8')) as ContractFixture;
}

/**
 * The cases of one state, as a fixture of their own. Cases of different states
 * may share a request body (the same conversion is fresh in one state and stale
 * in another), so a fake `fetch` must be built from a single state.
 */
export function forState(fixture: ContractFixture, state: string | undefined): ContractFixture {
  return { ...fixture, cases: fixture.cases.filter((c) => c.state === state) };
}

function sameJson(a: unknown, b: unknown): boolean {
  return JSON.stringify(a) === JSON.stringify(b);
}

export interface RecordedRequest {
  url: string;
  method: string;
  body: unknown;
}

/**
 * A fetch replacement that answers from a fixture: the request body picks the
 * case, and the case's status and response come back as a real Response.
 * `defaults` are fields a client always sends, so a fixture request may omit them.
 */
export function contractFetch(
  fixture: ContractFixture,
  defaults: Record<string, unknown> = {},
): { fetch: typeof fetch; calls: RecordedRequest[] } {
  const calls: RecordedRequest[] = [];
  const fake = (input: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
    const url = typeof input === 'string' ? input : input instanceof URL ? input.href : input.url;
    const body: unknown = typeof init?.body === 'string' ? JSON.parse(init.body) : undefined;
    calls.push({ url, method: init?.method ?? 'GET', body });
    const withDefaults = (request: unknown) =>
      typeof request === 'object' && request !== null ? { ...defaults, ...request } : request;
    const match = fixture.cases.find((c) => sameJson(withDefaults(c.request), withDefaults(body)));
    if (!match) {
      return Promise.reject(new Error(`No contract case matches ${JSON.stringify(body)}`));
    }
    return Promise.resolve(
      new Response(JSON.stringify(match.response), {
        status: match.status,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
  };
  return { fetch: fake, calls };
}
