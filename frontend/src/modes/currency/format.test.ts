import { describe, expect, it } from 'vitest';
import type { ConvertResponse } from '../../api/currency';
import {
  announceResult,
  currencyLabel,
  groupThousands,
  resultLines,
  retrievedAt,
  staleNotice,
  updatingLine,
} from './format';

const response: ConvertResponse = {
  amount: '1250',
  from: 'USD',
  to: 'EUR',
  rate: '0.93423',
  result: '1167.79',
  rateDate: '2026-12-16',
  fetchedAt: '2026-12-17T09:14:03Z',
  stale: false,
  source: 'European Central Bank via Frankfurter',
};

describe('groupThousands', () => {
  it.each([
    ['0', '0'],
    ['123', '123'],
    ['1234', '1,234'],
    ['1234567.50', '1,234,567.50'],
    ['-1234.5', '-1,234.5'],
    ['.5', '.5'],
    ['250.', '250.'],
    ['1234.56789', '1,234.56789'], // the fraction is never grouped
    ['999999999999999.99', '999,999,999,999,999.99'],
    ['173419999999999827', '173,419,999,999,999,827'],
    ['', ''],
  ])('%j gives %j', (input, expected) => {
    expect(groupThousands(input)).toBe(expected);
  });

  it('does not change a single digit of the number', () => {
    for (const text of ['1234567890123456789', '1000000.000001', '100']) {
      expect(groupThousands(text).replaceAll(',', '')).toBe(text);
    }
  });
});

describe('retrievedAt', () => {
  it('shows a UTC timestamp to the minute', () => {
    expect(retrievedAt('2026-12-17T09:14:03Z')).toBe('2026-12-17 09:14 UTC');
    expect(retrievedAt('2026-12-17T09:14:03.123456Z')).toBe('2026-12-17 09:14 UTC');
  });

  it('shows anything else as received', () => {
    expect(retrievedAt('yesterday')).toBe('yesterday');
    expect(retrievedAt('2026-12-17T09:14:03+03:00')).toBe('2026-12-17T09:14:03+03:00');
  });
});

describe('result text', () => {
  it('is drawn from the response alone and keeps the two dates apart', () => {
    expect(resultLines(response)).toEqual({
      amount: '1,250 USD =',
      result: '1,167.79 EUR',
      rate: '1 USD = 0.93423 EUR',
      dates: 'ECB reference rates published 2026-12-16. Last retrieved 2026-12-17 09:14 UTC.',
    });
  });

  it('describes the previous result as updating, under its own rate date', () => {
    expect(updatingLine(response)).toBe(
      'Updating. Showing the previous result (rates published 2026-12-16).',
    );
  });

  it('says plainly that stale rates are saved ones, with both dates', () => {
    const notice = staleNotice({ ...response, stale: true });
    expect(notice).toContain('Live rates are unavailable right now');
    expect(notice).toContain('published 2026-12-16');
    expect(notice).toContain('last retrieved 2026-12-17 09:14 UTC');
  });

  it('announces the result, and the staleness when there is any', () => {
    expect(announceResult(response)).toBe(
      '1,250 USD is 1,167.79 EUR. Reference rates published 2026-12-16.',
    );
    expect(announceResult({ ...response, stale: true })).toContain('saved rates');
  });

  it('never calls the rates live or real-time', () => {
    const all = [
      ...Object.values(resultLines(response)),
      updatingLine(response),
      announceResult(response),
    ].join(' ');
    expect(all).not.toMatch(/real[- ]?time|live rates are (?!unavailable)/i);
  });

  it('labels a currency with its code and name', () => {
    expect(currencyLabel({ code: 'JPY', name: 'Japanese Yen' })).toBe('JPY - Japanese Yen');
  });
});
