import { ESLint } from 'eslint';
import { readdirSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

/**
 * The module boundaries are enforced by `no-restricted-imports` rules in
 * eslint.config.js. This test asks ESLint for the configuration that applies to
 * a file and checks that an import would be rejected there, so a change that
 * loosens a rule fails here as well as in review.
 */
const eslint = new ESLint({ cwd: process.cwd() });

async function patternsFor(file: string): Promise<RegExp[]> {
  const config = await eslint.calculateConfigForFile(file);
  const rule = config?.rules?.['no-restricted-imports'] as
    [string, { patterns?: { regex: string }[] }] | undefined;
  return (rule?.[1].patterns ?? []).map((p) => new RegExp(p.regex));
}

async function forbids(file: string, source: string): Promise<boolean> {
  return (await patternsFor(file)).some((re) => re.test(source));
}

describe('module boundaries', () => {
  it('stops a mode from importing the registry or App', async () => {
    const file = 'src/modes/scientific/ScientificMode.tsx';
    expect(await forbids(file, '../registry')).toBe(true);
    expect(await forbids(file, '../../App')).toBe(true);
  });

  it('allows a mode to use shared components, lib, api and its own files', async () => {
    const file = 'src/modes/scientific/ScientificMode.tsx';
    for (const source of [
      '../../components/Key',
      '../../lib/useKeyboard',
      '../../api/services',
      './reducer',
      '../types',
    ]) {
      expect(await forbids(file, source), source).toBe(false);
    }
  });

  it('stops components and lib from importing modes or api', async () => {
    for (const file of ['src/components/Key.tsx', 'src/lib/display.ts']) {
      expect(await forbids(file, '../modes/scientific/reducer'), file).toBe(true);
      expect(await forbids(file, '../api/services'), file).toBe(true);
      expect(await forbids(file, './Key'), file).toBe(false);
    }
  });

  it('stops api from importing modes or components', async () => {
    const file = 'src/api/scientific.ts';
    expect(await forbids(file, '../modes/scientific/reducer')).toBe(true);
    expect(await forbids(file, '../components/Key')).toBe(true);
    expect(await forbids(file, './http')).toBe(false);
  });

  it('builds a sibling-mode rule for every mode folder next to another', async () => {
    // With one mode there is no sibling to forbid; the rule is generated from the
    // folders in src/modes, so adding src/modes/simple fences both modes in at once.
    const patterns = (await patternsFor('src/modes/scientific/ScientificMode.tsx')).map(String);
    const modeFolders = readdirSync('src/modes', { withFileTypes: true })
      .filter((d) => d.isDirectory())
      .map((d) => d.name);
    if (modeFolders.length > 1) {
      for (const other of modeFolders.filter((m) => m !== 'scientific')) {
        expect(patterns.some((p) => p.includes(other))).toBe(true);
      }
    } else {
      expect(modeFolders).toEqual(['scientific']);
    }
  });
});
