import { expect, test } from '../../src/fixtures';
import { LEARNING_VIEWS } from '../../src/data';
import { issue, stillOpen } from '../../src/issues';

test.describe('L25 notebook', () => {
  test('a page renders its notes as formatted text, read view first', issue(794), async ({ page }) => {
    await page.goto('/learning/subjects');
    const pages = page.getByRole('navigation', { name: 'Topics' }).getByRole('link');
    test.skip((await pages.count()) < 2, 'This account has no notebook pages');
    await pages.last().click();
    await expect(page.getByRole('group', { name: 'Page view' }).getByRole('button', { name: 'Read' })).toHaveAttribute('aria-pressed', 'true');
    await expect(page.getByRole('main')).not.toContainText('```');
    await expect(page.getByRole('main')).not.toContainText(/\*\*\S/);
  });

  test('a page is headed by its title, not its slug', issue(794), async ({ page }) => {
    await page.goto('/learning/subjects');
    const pages = page.getByRole('navigation', { name: 'Topics' }).getByRole('link');
    test.skip((await pages.count()) < 2, 'This account has no notebook pages');
    await pages.last().click();
    await expect(page.getByRole('main').getByRole('heading').first()).not.toHaveText(/^[a-z0-9]+(-[a-z0-9]+)+$/);
    await expect(page).not.toHaveTitle(/^[a-z0-9]+(-[a-z0-9]+)+$/);
  });

  test('revision opens for the people it is linked to', issue(794), async ({ page }) => {
    await page.goto('/learning/subjects');
    await page.getByRole('link', { name: 'Start revision' }).click();
    await expect(page.getByRole('dialog', { name: 'Revision' })).toBeVisible();
    await expect(page).not.toHaveURL(/\/unavailable/);
  });

  test('the recap counts the days it covers', issue(794), async ({ page }) => {
    await page.goto('/learning/recap');
    const line = await page.getByText(/studied on \d+ of \d+ days/i).textContent();
    const [, studied, days] = line?.match(/studied on (\d+) of (\d+) days/i) ?? [];
    expect(Number(studied)).toBeLessThanOrEqual(Number(days));
    expect(Number(days)).toBeLessThanOrEqual(7);
  });

  for (const path of LEARNING_VIEWS) {
    test(`${path} has a title of its own`, stillOpen(794, 'titles on My learning views'), async ({ app, page }) => {
      await page.goto(path);
      await app.expectSpecificTitle();
    });
  }
});
