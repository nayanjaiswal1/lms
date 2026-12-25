import AxeBuilder from '@axe-core/playwright';
import type { Page } from '@playwright/test';
import { expect, test } from '../../src/fixtures';
import { PUBLIC_LESSON } from '../../src/data';
import { env } from '../../src/env';
import { need } from '../../src/need';

async function blockingViolations(page: Page): Promise<string[]> {
  const { violations } = await new AxeBuilder({ page })
    .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa'])
    .exclude('iframe')
    .analyze();
  return violations
    .filter((v) => v.impact === 'serious' || v.impact === 'critical')
    .flatMap((v) => v.nodes.map((n) => `${v.id}: ${n.target.join(' ')}`));
}

test.describe('Accessibility: no serious or critical WCAG 2.1 AA problem', () => {
  test.use({ contextOptions: { reducedMotion: 'reduce' } });

  for (const path of ['/', '/courses', '/login', '/register', '/paths', `/courses/${PUBLIC_LESSON.course}`]) {
    test(path, async ({ page }) => {
      await page.goto(path);
      await expect(page.getByRole('heading').first()).toBeVisible();
      expect(await blockingViolations(page)).toEqual([]);
    });
  }

  test('signed-in pages', async ({ page, login }) => {
    test.slow();
    const learner = need(env.credentials('learner'), 'Needs E2E_LEARNER_EMAIL / _PASSWORD');
    await login.goto('/dashboard');
    await login.signIn(learner);
    for (const path of ['/dashboard', '/learning', '/labs', '/settings/profile']) {
      await page.goto(path);
      await expect(page.getByRole('heading').first()).toBeVisible();
      expect.soft(await blockingViolations(page), path).toEqual([]);
    }
  });
});
