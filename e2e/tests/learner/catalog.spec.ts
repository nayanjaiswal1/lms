import { expect, test } from '../../src/fixtures';
import { issue } from '../../src/issues';

test.describe('L26 signed-in catalog', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/courses');
    await expect(page.getByRole('article').first()).toBeVisible();
  });

  test('the course search filters the catalog, not only enrolled courses', issue(794), async ({ page }) => {
    await page.getByRole('textbox', { name: 'Search courses…' }).fill('docker');
    await expect(page).toHaveURL(/[?&]q=docker/);
    await expect(page.getByRole('link', { name: 'Docker Essentials' }).first()).toBeVisible();
    for (const card of await page.getByRole('article').all()) await expect(card).toContainText(/docker|devops|container/i);
  });

  test('every level offered has courses', issue(794), async ({ page }) => {
    const filters = page.getByRole('navigation', { name: 'Filter courses' });
    await filters.getByRole('button', { name: 'Level' }).click();
    const levels = (await page.getByRole('menu', { name: 'Level' }).getByRole('menuitem').allTextContents()).filter((l) => !/^all$/i.test(l.trim()));
    expect(levels.length).toBeGreaterThan(0);
    await page.keyboard.press('Escape');
    for (const level of levels) {
      await filters.getByRole('button', { name: 'Level' }).click();
      await page.getByRole('menu', { name: 'Level' }).getByRole('menuitem', { name: level.trim() }).click();
      await expect(page.getByText(/no courses match/i), `${level} has courses`).toHaveCount(0);
      await expect(page.getByRole('article').first()).toBeVisible();
    }
  });

  test('sorting offers no price order while every course is free', issue(794), async ({ page }) => {
    await page.getByRole('navigation', { name: 'Filter courses' }).getByRole('button', { name: 'Sort' }).click();
    await expect(page.getByRole('menu', { name: 'Sort' }).getByRole('menuitem', { name: /price/i })).toHaveCount(0);
  });

});

test.describe('L27 retired routes', () => {
  for (const path of ['/courses/browse', '/courses/v2']) {
    test(`${path} leads to the catalog`, issue(794), async ({ page }) => {
      await page.goto(path);
      await expect(page).toHaveURL(/\/courses$/);
    });
  }

  test('/paths/discover leads to more paths', issue(794), async ({ page }) => {
    await page.goto('/paths/discover');
    await expect(page).toHaveURL(/\/paths/);
    await expect(page.getByRole('heading', { name: /discover more paths|pick a path/i })).toBeVisible();
  });

  test('/now/focus-wall opens the focus wall', issue(794), async ({ app, page }) => {
    await app.expectPageAt('/now/focus-wall');
    await expect(page.getByRole('heading', { level: 1, name: 'Focus Wall' })).toBeVisible();
  });
});

test('L28 a path shows the same progress on the list and on its page', issue(794), async ({ page }) => {
  await page.goto('/paths');
  const card = page.getByRole('main').locator('a, article, li').filter({ hasText: /leetcode 150 roadmap/i }).filter({ hasText: /% complete/ }).last();
  test.skip((await card.count()) === 0, 'This account does not follow the LeetCode 150 Roadmap');
  const onList = (await card.textContent())?.match(/(\d+)% complete/)?.[1];
  await page.getByRole('main').getByRole('link', { name: /leetcode 150 roadmap/i }).first().click();
  await expect(page.getByRole('main')).toContainText(`${onList}% complete`);
});
