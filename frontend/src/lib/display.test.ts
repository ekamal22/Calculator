import { describe, expect, it } from 'vitest';
import { displaySize, splitExponent, typographicMinus } from './display';

describe('splitExponent', () => {
  it.each([
    ['1.5e+30', '1.5', '30'],
    ['-2e-7', '-2', '-7'],
    ['7.257415615308e+306', '7.257415615308', '306'],
  ])('splits %s', (input, mantissa, exponent) => {
    expect(splitExponent(input)).toEqual({ mantissa, exponent });
  });

  it.each(['123', '0.5', 'abc', '1.5e', '12e+3', ''])('leaves %j alone', (input) => {
    expect(splitExponent(input)).toBeNull();
  });
});

describe('displaySize', () => {
  it('steps the size down for long values', () => {
    expect(displaySize('123')).toBe('normal');
    expect(displaySize('1234567890123')).toBe('long');
    expect(displaySize('1234567890123456789')).toBe('longer');
  });
});

describe('typographicMinus', () => {
  it('draws a leading hyphen as the minus sign and leaves everything else alone', () => {
    expect(typographicMinus('-0.5')).toBe('−0.5');
    expect(typographicMinus('-7')).toBe('−7');
    expect(typographicMinus('0.5')).toBe('0.5');
    expect(typographicMinus('1e-7')).toBe('1e-7');
    expect(typographicMinus('')).toBe('');
  });
});
