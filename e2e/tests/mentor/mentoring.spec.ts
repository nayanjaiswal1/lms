import { expect, test } from '../../src/fixtures';
import { issue } from '../../src/issues';

test('M1 the mentor home opens', issue(656), async ({ app }) => {
  await app.expectPageAt('/mentoring');
});

test.describe('M2 and M3 the mentor\'s own profile', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/mentors');
  });

  test('a mentor is not offered sessions with themselves', issue(656), async ({ page }) => {
    await page.getByRole('link', { name: /my profile|your profile|view profile/i }).first().click();
    await expect(page.getByRole('button', { name: /book a session/i })).toHaveCount(0);
    await expect(page.getByRole('button', { name: /message mentor/i })).toHaveCount(0);
    await expect(page.getByRole('link', { name: /edit profile/i }).or(page.getByRole('button', { name: /edit profile/i }))).toBeVisible();
  });

  test('a mentor can publish availability', issue(656), async ({ page }) => {
    await page.getByRole('link', { name: /my profile|your profile|view profile/i }).first().click();
    await expect(page.getByRole('button', { name: /availability/i }).or(page.getByRole('link', { name: /availability/i }))).toBeVisible();
  });
});

test('M4 conversations speak to mentors as mentors', issue(656), async ({ page }) => {
  await page.goto('/mentoring/conversations');
  await expect(page.getByRole('main')).not.toContainText(/message a mentor/i);
});

test('M5 the mentor home leads to mentor questions', issue(794), async ({ page }) => {
  await page.goto('/mentoring');
  await expect(page).toHaveURL(/\/tickets\?kind=mentorship/);
});
