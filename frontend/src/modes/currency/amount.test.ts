import { describe, expect, it } from 'vitest';
import { loadFixture } from '../../test/contract';
import { AMOUNT_MESSAGES, trimAmount, validateAmount } from './amount';

const fixture = loadFixture('convert');
const fresh = fixture.cases.filter((c) => c.state === 'fresh');

describe('amount policy, replayed from the shared contract fixture', () => {
  // The service replays exactly these cases; the form must reach the same verdict,
  // with the same wording, so it never sends what the service rejects.
  const rejected = fresh.filter(
    (c) => (c.response as { error?: { code: string } }).error?.code === 'INVALID_AMOUNT',
  );
  const accepted = fresh.filter(
    (c) => c.status === 200 && typeof (c.request as { amount: unknown }).amount === 'string',
  );

  it('has cases on both sides', () => {
    expect(rejected.length).toBeGreaterThanOrEqual(10);
    expect(accepted.length).toBeGreaterThanOrEqual(10);
  });

  it.each(rejected.map((c) => [c.name, c] as const))('rejects: %s', (_name, testCase) => {
    const { amount } = testCase.request as { amount: string };
    const message = (testCase.response as { error: { message: string } }).error.message;
    const check = validateAmount(amount);
    expect(check.kind === 'valid').toBe(false);
    expect('message' in check && check.message).toBe(message);
  });

  it.each(accepted.map((c) => [c.name, c] as const))('accepts: %s', (_name, testCase) => {
    const { amount } = testCase.request as { amount: string };
    const echoed = (testCase.response as { amount: string }).amount;
    expect(validateAmount(amount)).toEqual({ kind: 'valid', amount: echoed });
  });
});

describe('validateAmount', () => {
  it('treats an empty or blank field as idle, not as an error', () => {
    expect(validateAmount('')).toEqual({ kind: 'empty', message: AMOUNT_MESSAGES.empty });
    expect(validateAmount(' \t ')).toEqual({ kind: 'empty', message: AMOUNT_MESSAGES.empty });
  });

  it.each([
    ['250', '250'],
    ['  250  ', '250'],
    ['\t12.5\t', '12.5'],
    ['250.', '250.'],
    ['.5', '.5'],
    ['007', '007'],
    ['0.000001', '0.000001'],
    ['999999999999999', '999999999999999'],
    ['999999999999999.999999', '999999999999999.999999'],
  ])('accepts %j', (input, amount) => {
    expect(validateAmount(input)).toEqual({ kind: 'valid', amount });
  });

  it.each([
    ['-', AMOUNT_MESSAGES.negative],
    ['-0', AMOUNT_MESSAGES.negative],
    ['+5', AMOUNT_MESSAGES.format],
    ['1E3', AMOUNT_MESSAGES.format],
    ['1.2.3', AMOUNT_MESSAGES.format],
    ['..5', AMOUNT_MESSAGES.format],
    ['0x10', AMOUNT_MESSAGES.format],
    ['٣', AMOUNT_MESSAGES.format], // an Arabic-Indic digit is not an ASCII digit
    [' 250', AMOUNT_MESSAGES.format], // a no-break space is not trimmed
    ['1234567890123456.5', AMOUNT_MESSAGES.digits],
    ['1234567890123456.1234567', AMOUNT_MESSAGES.digits],
    ['.1234567', AMOUNT_MESSAGES.decimals],
    ['1.1234567', AMOUNT_MESSAGES.decimals],
  ])('rejects %j', (input, message) => {
    expect(validateAmount(input)).toEqual({ kind: 'invalid', message });
  });

  it('trims only spaces and tabs', () => {
    expect(trimAmount(' \t1 2\t ')).toBe('1 2');
    expect(trimAmount('\n1')).toBe('\n1');
  });
});
