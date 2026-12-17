import { describe, expect, it, vi } from 'vitest';
import { contractFetch, forState, loadFixture, type ContractCase } from '../test/contract';
import { createCurrencyApi, type ConvertRequest } from './currency';
import { ApiError, createHttpClient, type HttpClient } from './http';

const convertFixture = loadFixture('convert');
const currenciesFixture = loadFixture('currencies');
const STATES = ['fresh', 'stale', 'unavailable'] as const;

function expectOutcome(
  outcome: { value: unknown } | { error: unknown },
  testCase: ContractCase,
): void {
  if (testCase.status === 200) {
    expect('value' in outcome && outcome.value).toEqual(testCase.response);
    return;
  }
  const envelope = testCase.response as { error: { code: string; message: string } };
  expect('error' in outcome && outcome.error).toBeInstanceOf(ApiError);
  expect('error' in outcome && outcome.error).toMatchObject({
    code: envelope.error.code,
    message: envelope.error.message,
    status: testCase.status,
  });
}

describe('Currency API against the shared contract fixtures', () => {
  it('replays fixtures that cover every state', () => {
    expect(convertFixture.path).toBe('/api/v1/convert');
    expect(currenciesFixture.path).toBe('/api/v1/currencies');
    for (const state of STATES) {
      expect(forState(convertFixture, state).cases.length).toBeGreaterThan(0);
      expect(forState(currenciesFixture, state).cases).toHaveLength(1);
    }
    expect(convertFixture.cases.length).toBeGreaterThan(40);
  });

  for (const state of STATES) {
    const stateFixture = forState(convertFixture, state);
    for (const testCase of stateFixture.cases) {
      it(`convert (${state}): ${testCase.name}`, async () => {
        const { fetch: fake, calls } = contractFetch(stateFixture);
        const api = createCurrencyApi(createHttpClient({ fetch: fake }));
        const outcome = await api.convert(testCase.request as ConvertRequest).then(
          (value) => ({ value }),
          (error: unknown) => ({ error }),
        );
        expect(calls[0]).toMatchObject({ url: '/api/v1/convert', method: 'POST' });
        expectOutcome(outcome, testCase);
      });
    }

    const [listCase] = forState(currenciesFixture, state).cases;
    it(`currencies (${state})`, async () => {
      if (!listCase) throw new Error('missing fixture case');
      const { fetch: fake, calls } = contractFetch(forState(currenciesFixture, state));
      const api = createCurrencyApi(createHttpClient({ fetch: fake }));
      const outcome = await api.currencies().then(
        (value) => ({ value }),
        (error: unknown) => ({ error }),
      );
      expect(calls[0]).toMatchObject({ url: '/api/v1/currencies', method: 'GET' });
      expectOutcome(outcome, listCase);
    });
  }
});

describe('Currency API shape checks', () => {
  const client = (reply: unknown): HttpClient => ({
    get: <T>() => Promise.resolve(reply as T),
    post: <T>() => Promise.resolve(reply as T),
  });
  const valid = {
    amount: '1',
    from: 'USD',
    to: 'EUR',
    rate: '0.93',
    result: '0.93',
    rateDate: '2026-12-16',
    fetchedAt: '2026-12-17T09:14:03Z',
    stale: false,
    source: 'x',
  };
  const request = { amount: '1', from: 'USD', to: 'EUR' };

  it('accepts a well-formed answer', async () => {
    await expect(createCurrencyApi(client(valid)).convert(request)).resolves.toEqual(valid);
  });

  it.each([
    ['not an object', 'x'],
    ['null', null],
    ['a missing field', { ...valid, result: undefined }],
    ['a number where text is expected', { ...valid, result: 233.56 }],
    ['stale as text', { ...valid, stale: 'no' }],
  ])('rejects a convert answer that is %s', async (_name, reply) => {
    await expect(createCurrencyApi(client(reply)).convert(request)).rejects.toMatchObject({
      code: 'BAD_RESPONSE',
    });
  });

  it.each([
    ['no list', { rateDate: 'd', stale: false, source: 's' }],
    ['a list of strings', { currencies: ['USD'], rateDate: 'd', stale: false, source: 's' }],
    [
      'an entry without a name',
      { currencies: [{ code: 'USD' }], rateDate: 'd', stale: false, source: 's' },
    ],
    ['no stale flag', { currencies: [], rateDate: 'd', source: 's' }],
  ])('rejects a currencies answer with %s', async (_name, reply) => {
    await expect(createCurrencyApi(client(reply)).currencies()).rejects.toMatchObject({
      code: 'BAD_RESPONSE',
    });
  });

  it('passes the abort signal to the client', async () => {
    const post = vi.fn(() => Promise.resolve(valid));
    const get = vi.fn(() =>
      Promise.resolve({ currencies: [], rateDate: 'd', stale: false, source: 's' }),
    );
    const api = createCurrencyApi({ get, post } as unknown as HttpClient);
    const controller = new AbortController();
    await api.convert(request, { signal: controller.signal });
    await api.currencies({ signal: controller.signal });
    expect(post).toHaveBeenCalledWith('/convert', request, { signal: controller.signal });
    expect(get).toHaveBeenCalledWith('/currencies', { signal: controller.signal });
  });
});
