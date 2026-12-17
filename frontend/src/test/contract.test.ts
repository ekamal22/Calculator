import { describe, expect, it } from 'vitest';
import { contractFetch, forState, type ContractFixture } from './contract';

const fixture: ContractFixture = {
  description: 'states',
  method: 'POST',
  path: '/api/v1/example',
  cases: [
    { name: 'plain', request: { a: 1 }, status: 200, response: { v: 'none' } },
    { name: 'fresh', state: 'fresh', request: { a: 1 }, status: 200, response: { v: 'fresh' } },
    { name: 'stale', state: 'stale', request: { a: 1 }, status: 200, response: { v: 'stale' } },
    { name: 'down', state: 'down', request: { a: 1 }, status: 503, response: { v: 'down' } },
  ],
};

describe('forState', () => {
  it('selects the cases of one state', () => {
    expect(forState(fixture, 'stale').cases.map((c) => c.name)).toEqual(['stale']);
    expect(forState(fixture, undefined).cases.map((c) => c.name)).toEqual(['plain']);
    expect(forState(fixture, 'missing').cases).toEqual([]);
  });

  it('keeps the other fields of the fixture', () => {
    const selected = forState(fixture, 'fresh');
    expect(selected.path).toBe(fixture.path);
    expect(selected.method).toBe('POST');
  });

  it('lets cases of different states share a request body', async () => {
    for (const [state, status, value] of [
      ['fresh', 200, 'fresh'],
      ['stale', 200, 'stale'],
      ['down', 503, 'down'],
    ] as const) {
      const { fetch: fake } = contractFetch(forState(fixture, state));
      const reply = await fake('/x', { method: 'POST', body: JSON.stringify({ a: 1 }) });
      expect(reply.status).toBe(status);
      expect(await reply.json()).toEqual({ v: value });
    }
  });
});
