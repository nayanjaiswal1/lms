import { test as base } from '@playwright/test';
import { OPEN_ISSUES, issueNumbers } from './issues';

export const test = base.extend<{ expectedFailures: void }>({
  expectedFailures: [
    async ({}, use, testInfo) => {
      const open = issueNumbers(testInfo.annotations).filter((n) => OPEN_ISSUES.has(n));
      testInfo.fail(open.length > 0, `Still open: ${open.map((n) => `#${n}`).join(', ')}`);
      await use();
    },
    { auto: true },
  ],
});
