import globals from 'globals';
import js from '@eslint/js';
import tseslint from 'typescript-eslint';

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
