import { test } from '../../src/fixtures';
import { ORG_ONLY_PAGES } from '../../src/data';
import { issue } from '../../src/issues';

test.describe('L31 a learner stays out of staff pages', () => {
  for (const path of [...ORG_ONLY_PAGES, '/teach', '/mentoring/availability']) {
    test(`${path} is refused`, issue(794), async ({ app }) => {
      await app.expectRefused(path);
    });
  }
});
