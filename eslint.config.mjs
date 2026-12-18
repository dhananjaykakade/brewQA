/**
 * ESLint checks the source files for common mistakes, such as an unused variable in a test.
 * Generated build folders and local evidence are excluded.
 *
 * @see https://eslint.org/docs/latest/use/configure/configuration-files
 * @see https://typescript-eslint.io/getting-started/
 * @see https://github.com/sindresorhus/globals
 */

import globals from 'globals';
import js from '@eslint/js';
import tseslint from 'typescript-eslint';

/** Apply the TypeScript checks to typed files, including the web pages ending in .tsx. */
const tsFiles = ['**/*.{ts,tsx,cts,mts}'];

export default [
  {
    ignores: [
      '**/.next/**',
      '**/dist/**',
      '**/out/**',
      '**/coverage/**',
      '**/next-env.d.ts',
      '**/.brewqa/**',
      '.husky/_/**',
      '**/.pnpm-store/**',
    ],
  },
  js.configs.recommended,
  ...tseslint.configs.recommended.map((config) => ({ ...config, files: tsFiles })),
  { files: ['**/*.{js,mjs,cjs}'], languageOptions: { globals: globals.node } },
  {
    files: tsFiles,
    rules: {
      '@typescript-eslint/no-explicit-any': 'error',
      '@typescript-eslint/no-unused-vars': 'error',
    },
  },
  {
    rules: {
      'sort-imports': ['error', { ignoreCase: true }],
      'no-console': ['error', { allow: ['info', 'warn', 'error'] }],
    },
  },
];
