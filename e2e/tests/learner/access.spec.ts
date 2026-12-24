import { test } from '../../src/fixtures';
import { ORG_ONLY_PAGES } from '../../src/data';
import { issue, stillOpen } from '../../src/issues';

test.describe('L31 a learner stays out of staff pages', () => {
  for (const path of ORG_ONLY_PAGES) {
    test(`${path} is refused`, issue(794), async ({ app }) => {
      await app.expectRefused(path);
    });
  }

  for (const path of ['/teach', '/mentoring/availability']) {
    test(`${path} is refused`, stillOpen(794, `${path} open to every role`), async ({ app }) => {
      await app.expectRefused(path);
    });
  }
});
