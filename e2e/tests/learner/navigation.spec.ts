import { expect, test } from '../../src/fixtures';
import { LEARNER_SECTIONS } from '../../src/data';
import { issue } from '../../src/issues';

test('L1 dashboard greets a signed-in learner', { tag: '@smoke' }, async ({ page }) => {
  await page.goto('/dashboard');
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
  await expect(page.getByRole('link', { name: /resume|continue/i }).first()).toBeVisible();
});

test.describe('L1 email recap dialog', () => {
  test.use({ dismissRecapDialog: false });

  test('starts with recaps off and "Not now" is remembered', issue(573), async ({ page, course }) => {
    const recap = page.getByRole('dialog', { name: /email recaps?/i });
    await course('git').goto();
    const shown = await recap.waitFor({ state: 'visible', timeout: 5_000 }).then(() => true, () => false);
    test.skip(!shown, 'This account already answered the recap dialog');

    for (const toggle of await recap.getByRole('switch').all()) await expect(toggle).not.toBeChecked();
    await recap.getByRole('button', { name: /not now/i }).click();
    await page.reload();
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
    await expect(recap).toBeHidden();
  });
});

test.describe('L2 finding your way around', () => {
  test('the header navigation lists the learner areas', issue(569), async ({ app, page }) => {
    await page.goto('/dashboard');
    for (const area of [/courses/i, /dashboard/i]) {
      await expect(app.mainNav.getByRole('link', { name: area })).toBeVisible();
    }
  });

  test('page search finds more than the dashboard', issue(620), async ({ app, page }) => {
    await page.goto('/dashboard');
    const results = await app.search('cou');
    await expect(results.filter({ hasText: /courses/i }).first()).toBeVisible();
  });
});

test.describe('L19 learner sections', () => {
  for (const path of LEARNER_SECTIONS) {
    test(`${path} opens for a learner`, issue(562), async ({ app }) => {
      await app.expectPageAt(path);
    });
  }

  test('the 404 page links home, not to an internal reset route', issue(619), async ({ app, page }) => {
    await page.goto('/this-page-does-not-exist-qa');
    await expect(app.notFound).toBeVisible();
    await expect(page.getByRole('link', { name: /back to home/i })).not.toHaveAttribute('href', /last-visited/);
  });

  test('earned XP has a home outside toasts', issue(697), async ({ page }) => {
    await page.goto('/settings/profile');
    await expect(page.getByRole('main').getByText(/\bXP\b/).first()).toBeVisible();
  });
});
