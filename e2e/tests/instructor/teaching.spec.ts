import { expect, test } from '../../src/fixtures';
import { TEST_MARK } from '../../src/data';
import { details, issue } from '../../src/issues';

test('I1 the header leads to teaching', issue(654), async ({ app, page }) => {
  await page.goto('/dashboard');
  await expect(app.mainNav.getByRole('link', { name: /teach|my courses/i })).toBeVisible();
});

test.describe('I2 creating a draft course', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/courses/new');
  });

  test('a missing title is flagged on the field', issue(655), async ({ page }) => {
    await page.getByRole('button', { name: /create course/i }).click();
    await expect(page.getByLabel(/title/i).first()).toHaveAttribute('aria-invalid', 'true');
  });

  test('a draft is saved', details({ tag: '@writes' }, issue(654)), async ({ app, page }) => {
    await page.getByLabel(/title/i).first().fill(`${TEST_MARK} draft course ${Date.now()}`);
    await page.getByLabel(/description/i).first().fill('Created by the end-to-end suite.');
    await page.getByRole('button', { name: /create course/i }).click();
    await expect(app.message(/insufficient permissions/i)).toHaveCount(0);
    await expect(page).not.toHaveURL(/\/courses\/new$/);
  });
});
