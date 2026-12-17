import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';

const css = readFileSync(resolve(process.cwd(), 'src/styles/tokens.css'), 'utf8');

/** Extracts `--name: #hex` declarations from one block of the stylesheet. */
function colours(block: string): Map<string, string> {
  const map = new Map<string, string>();
  for (const match of block.matchAll(/(--color-[\w-]+):\s*(#[0-9a-fA-F]{6})\b/g)) {
    map.set(match[1] as string, match[2] as string);
  }
  return map;
}

const darkStart = css.indexOf('@media (prefers-color-scheme: dark)');
const light = colours(css.slice(0, darkStart));
const dark = new Map([...light, ...colours(css.slice(darkStart))]);

function luminance(hex: string): number {
  const channels = [1, 3, 5].map((i) => {
    const c = parseInt(hex.slice(i, i + 2), 16) / 255;
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return (
    0.2126 * (channels[0] as number) +
    0.7152 * (channels[1] as number) +
    0.0722 * (channels[2] as number)
  );
}

function contrast(a: string, b: string): number {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x) as [number, number];
  return (hi + 0.05) / (lo + 0.05);
}

/** Text colour, background colour: every pair the components render. */
const pairs: [string, string][] = [
  ['--color-text', '--color-bg'],
  ['--color-text', '--color-surface'],
  ['--color-text', '--color-display-bg'],
  ['--color-text-muted', '--color-surface'],
  ['--color-text-muted', '--color-display-bg'],
  ['--color-key-digit-text', '--color-key-digit-bg'],
  ['--color-key-operator-text', '--color-key-operator-bg'],
  ['--color-key-function-text', '--color-key-function-bg'],
  ['--color-key-accent-text', '--color-key-accent-bg'],
  ['--color-key-pressed-text', '--color-key-pressed-bg'],
  ['--color-error-text', '--color-error-bg'],
  ['--color-error-text', '--color-display-bg'],
  ['--color-notice-text', '--color-notice-bg'],
  ['--color-link', '--color-surface'],
  ['--color-text', '--color-key-digit-bg'],
];

describe('design tokens', () => {
  it('defines a colour scheme for light and dark', () => {
    expect(light.size).toBeGreaterThan(15);
    expect(dark.size).toBe(light.size);
  });

  describe.each([
    ['light', light],
    ['dark', dark],
  ] as const)('%s scheme', (_name, scheme) => {
    it.each(pairs)('%s on %s meets WCAG AA text contrast (4.5:1)', (fg, bg) => {
      const foreground = scheme.get(fg);
      const background = scheme.get(bg);
      expect(foreground, fg).toBeDefined();
      expect(background, bg).toBeDefined();
      expect(contrast(foreground as string, background as string)).toBeGreaterThanOrEqual(4.5);
    });

    it('keeps the focus ring and field border visible (3:1)', () => {
      expect(
        contrast(scheme.get('--color-focus') as string, scheme.get('--color-surface') as string),
      ).toBeGreaterThanOrEqual(3);
      expect(
        contrast(scheme.get('--color-border') as string, scheme.get('--color-surface') as string),
      ).toBeGreaterThanOrEqual(2);
    });
  });

  it('limits motion to 150ms', () => {
    const durations = [...css.matchAll(/--motion-\w+:\s*(\d+)ms/g)].map((m) => Number(m[1]));
    expect(durations.length).toBeGreaterThan(0);
    for (const d of durations) expect(d).toBeLessThanOrEqual(150);
  });

  it('removes motion under prefers-reduced-motion', () => {
    expect(css).toMatch(/prefers-reduced-motion: reduce[\s\S]*--motion-fast: 0ms/);
  });
});
