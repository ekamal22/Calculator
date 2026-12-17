import { describe, expect, it } from 'vitest';
import { contractFetch, loadFixture } from '../test/contract';
import { ApiError, createHttpClient } from './http';
import { createScientificApi } from './scientific';
import type { EvaluateRequest } from './types';

const fixture = loadFixture('evaluate');

describe('Scientific API against the shared contract fixture', () => {
  it('replays a fixture with cases', () => {
    expect(fixture.cases.length).toBeGreaterThan(20);
    expect(fixture.path).toBe('/api/v1/evaluate');
  });

  for (const testCase of fixture.cases) {
    it(testCase.name, async () => {
      const { fetch: fake, calls } = contractFetch(fixture);
      const api = createScientificApi(createHttpClient({ fetch: fake }));
      const outcome = await api.evaluate(testCase.request as EvaluateRequest).then(
        (value) => ({ value }),
        (error: unknown) => ({ error }),
      );

      expect(calls[0]?.url).toBe(fixture.path);
      if (testCase.status === 200) {
        expect('value' in outcome && outcome.value).toEqual(testCase.response);
      } else {
        const envelope = testCase.response as {
          error: { code: string; message: string; position?: number };
        };
        expect('error' in outcome && outcome.error).toBeInstanceOf(ApiError);
        expect('error' in outcome && outcome.error).toMatchObject({
          code: envelope.error.code,
          message: envelope.error.message,
          status: testCase.status,
          position: envelope.error.position,
        });
      }
    });
  }

  it('rejects a success response with the wrong shape', async () => {
    const api = createScientificApi({
      get: () => Promise.reject(new Error('unused')),
      post: <T>() => Promise.resolve({ result: 1 } as T),
    });
    await expect(api.evaluate({ expression: '1' })).rejects.toMatchObject({ code: 'BAD_RESPONSE' });
  });
});
