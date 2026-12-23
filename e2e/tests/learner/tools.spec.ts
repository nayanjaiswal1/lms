import { expect, test } from '../../src/fixtures';
import { issue, stillOpen } from '../../src/issues';

test.describe('L29 habits, planner and board', () => {
  test('a habit can be added from the habits page', issue(794), async ({ page }) => {
    await page.goto('/habits');
    await expect(page.getByRole('heading', { level: 1, name: 'Habit Tracker' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Add habit' }).first()).toBeVisible();
    await expect(page.getByRole('main')).not.toContainText(/habitto/i);
  });

  for (const path of ['/habits', '/now', '/board']) {
    test(`${path} has a way back to the rest of the site`, issue(794), async ({ page }) => {
      await page.goto(path);
      await expect(page.getByRole('banner').getByRole('link', { name: /back to dashboard|go to dashboard/i })).toBeVisible();
    });

    test(`${path} has the full site navigation`, stillOpen(794, 'slim header on focus tools'), async ({ app, page }) => {
      await page.goto(path);
      await expect(app.mainNav.or(page.getByRole('navigation', { name: 'Primary' }))).toBeVisible();
    });
  }
});

test.describe('L30 phone layout', () => {
  test.use({ viewport: { width: 500, height: 900 } });

  test('the catalog can be searched on a phone', issue(794), async ({ page }) => {
    await page.goto('/courses');
    await expect(page.getByRole('textbox', { name: 'Search courses…' })).toBeVisible();
  });

  test('the closed menu drawer is hidden from screen readers', issue(794), async ({ page }) => {
    await page.goto('/courses');
    await expect(page.getByRole('complementary', { name: 'Main navigation' })).toBeHidden();
    await page.getByRole('button', { name: 'Open menu' }).click();
    await expect(page.getByRole('button', { name: 'Close menu' })).toBeVisible();
  });
});
