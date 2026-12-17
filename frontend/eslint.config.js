import js from '@eslint/js';
import { readdirSync, statSync } from 'node:fs';
import { join } from 'node:path';
import reactHooks from 'eslint-plugin-react-hooks';
import reactRefresh from 'eslint-plugin-react-refresh';
import globals from 'globals';
import tseslint from 'typescript-eslint';

// Module boundaries (ARCHITECTURE.md section 7.4).
//
//   * A mode may import components/, lib/, api/ (through useServices()), styles/
//     and its own files. It may not import another mode, the registry or App.
//   * components/ and lib/ are presentation and helpers: they may not import
//     modes/ or api/.
//   * api/ may not import modes/ or components/.
//
// The list of modes is read from the folders in src/modes, so a new mode is
// fenced in automatically. Relative imports are matched by name because the
// project uses relative paths.
const modeNames = readdirSync('src/modes').filter((name) =>
  statSync(join('src/modes', name)).isDirectory(),
);
const up = '^(\\.\\./)+';

const modeBoundaries = modeNames.map((mode) => {
  const others = modeNames.filter((m) => m !== mode);
  const patterns = [
    {
      regex: `${up}(registry|App)(\\.|/|$)`,
      message:
        'A mode must not import the registry or App; modes are attached through the registry.',
    },
  ];
  if (others.length > 0) {
    patterns.push({
      regex: `${up}(${others.join('|')})(/|$)`,
      message: 'Modes must not import each other. Move shared code into components/, lib/ or api/.',
    });
    patterns.push({
      regex: `(^|/)modes/(${others.join('|')})(/|$)`,
      message: 'Modes must not import each other.',
    });
  }
  return {
    files: [`src/modes/${mode}/**/*.{ts,tsx}`],
    rules: { 'no-restricted-imports': ['error', { patterns }] },
  };
});

const forbid = (names, message) => ({
  patterns: [{ regex: `(${up}|^)(${names.join('|')})(/|$)`, message }],
});

export default tseslint.config(
  { ignores: ['dist', 'coverage', 'node_modules'] },
  js.configs.recommended,
  ...tseslint.configs.recommendedTypeChecked,
  {
    files: ['**/*.{ts,tsx}'],
    languageOptions: {
      ecmaVersion: 2023,
      globals: { ...globals.browser },
      parserOptions: { projectService: true, tsconfigRootDir: import.meta.dirname },
    },
    plugins: { 'react-hooks': reactHooks, 'react-refresh': reactRefresh },
    rules: {
      ...reactHooks.configs.recommended.rules,
      'react-refresh/only-export-components': ['error', { allowConstantExport: true }],
      '@typescript-eslint/consistent-type-imports': 'error',
      '@typescript-eslint/no-unused-vars': ['error', { argsIgnorePattern: '^_' }],
      eqeqeq: 'error',
      'no-console': 'error',
    },
  },
  ...modeBoundaries,
  {
    files: ['src/components/**/*.{ts,tsx}', 'src/lib/**/*.{ts,tsx}'],
    rules: {
      'no-restricted-imports': [
        'error',
        forbid(['modes', 'api'], 'components/ and lib/ must not import modes/ or api/.'),
      ],
    },
  },
  {
    files: ['src/api/**/*.{ts,tsx}'],
    rules: {
      'no-restricted-imports': [
        'error',
        forbid(['modes', 'components'], 'api/ must not import modes/ or components/.'),
      ],
    },
  },
  {
    files: ['**/*.test.{ts,tsx}', 'src/test/**/*.{ts,tsx}'],
    rules: {
      'react-refresh/only-export-components': 'off',
      '@typescript-eslint/no-unsafe-assignment': 'off',
      '@typescript-eslint/no-unsafe-member-access': 'off',
      '@typescript-eslint/no-unsafe-argument': 'off',
      '@typescript-eslint/unbound-method': 'off',
    },
  },
  {
    files: ['*.js', '*.config.ts'],
    ...tseslint.configs.disableTypeChecked,
    languageOptions: { globals: { ...globals.node } },
  },
);
