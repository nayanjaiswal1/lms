import playwright from 'eslint-plugin-playwright';
import tseslint from 'typescript-eslint';

export default tseslint.config(
  { ignores: ['node_modules/', 'playwright-report/', 'test-results/', 'blob-report/', '.auth/', 'load/'] },
  ...tseslint.configs.recommendedTypeChecked,
  {
    languageOptions: { parserOptions: { projectService: { allowDefaultProject: ['eslint.config.mjs'] }, tsconfigRootDir: import.meta.dirname } },
    rules: {
      // A missing await on a Playwright call is the most common cause of flaky tests.
      '@typescript-eslint/no-floating-promises': 'error',
      '@typescript-eslint/no-misused-promises': 'error',
    },
  },
  {
    files: ['tests/**/*.ts'],
    ...playwright.configs['flat/recommended'],
    rules: {
      ...playwright.configs['flat/recommended'].rules,
      // Page objects hold the assertions for multi-step checks; tests call them.
      'playwright/expect-expect': ['error', { assertFunctionNames: ['expectPageAt', 'expectRefused', 'expectSpecificTitle', 'saveAndReload', 'signIn'] }],
      // test.skip(condition, reason) is how a test says it has nothing to check here; a bare skip is still flagged.
      'playwright/no-skipped-test': ['warn', { allowConditional: true }],
    },
  },
  {
    // Fixtures that set nothing up still take a first argument; Playwright requires the {} pattern.
    files: ['src/expected-failures.ts'],
    rules: { 'no-empty-pattern': 'off' },
  },
);
