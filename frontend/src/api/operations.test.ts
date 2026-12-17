import { describe, expect, it } from 'vitest';
import { contractFetch, loadFixture } from '../test/contract';
import { createHttpClient, type HttpClient } from './http';
import { createOperationsApi, type OperationRequest } from './operations';

const fixture = loadFixture('operations');
describe('operations API contract', () => {
  for (const testCase of fixture.cases.filter((c) => c.name !== 'JSON numbers')) {
    it(testCase.name, async () => {
      const { fetch, calls } = contractFetch(fixture);
      const api = createOperationsApi(createHttpClient({ fetch }));
      const outcome = await api.apply(testCase.request as OperationRequest).then(
        (value) => ({ value }),
        (error: unknown) => ({ error }),
      );
      expect(calls[0]?.url).toBe(fixture.path);
      if (testCase.status === 200) {
        expect('value' in outcome && outcome.value).toEqual(testCase.response);
      } else {
        const envelope = testCase.response as { error: { code: string; message: string } };
        expect('error' in outcome && outcome.error).toMatchObject({
          ...envelope.error,
          status: testCase.status,
        });
      }
    });
  }
  it('rejects a mismatched or malformed response', async () => {
    for (const response of [
      null,
      {},
      { operation: 'multiply', operands: ['1', '2'], result: '2', exact: '2' },
      { operation: 'add', operands: ['1', '3'], result: '4', exact: '4' },
    ]) {
      const http: HttpClient = {
        get: () => Promise.reject(new Error('unused')),
        post: <T>() => Promise.resolve(response as T),
      };
      await expect(
        createOperationsApi(http).apply({ operation: 'add', operands: ['1', '2'] }),
      ).rejects.toMatchObject({ code: 'BAD_RESPONSE' });
    }
  });
});
