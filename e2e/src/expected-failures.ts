import { test as base } from '@playwright/test';
import { OPEN_ISSUES, issueNumbers, stillOpenParts } from './issues';

export const test = base.extend<{ expectedFailures: void }>({
  expectedFailures: [
    async ({}, use, testInfo) => {
      const open = issueNumbers(testInfo.annotations).filter((n) => OPEN_ISSUES.has(n));
      const parts = stillOpenParts(testInfo.annotations);
      testInfo.fail(open.length > 0 || parts.length > 0, `Still open: ${[...open.map((n) => `#${n}`), ...parts].join(', ')}`);
      await use();
    },
    { auto: true },
  ],
});
