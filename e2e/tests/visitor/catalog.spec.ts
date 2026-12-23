import { expect, test } from '../../src/fixtures';
import { COUNTED_PATHS, PUBLIC_LESSON, SQL_LESSON } from '../../src/data';
import { issue } from '../../src/issues';

test.describe('V4 public catalog', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/courses');
    await expect(page.getByRole('article').first()).toBeVisible();
  });

  test('course thumbnails load', issue(604), async ({ page }) => {
    for (const image of await page.getByRole('article').getByRole('img').all()) {
      await expect.poll(() => image.evaluate((img: HTMLImageElement) => img.naturalWidth)).toBeGreaterThan(0);
    }
  });

  test('a price range whose minimum is above its maximum is swapped', issue(605), async ({ page }) => {
    await page.goto('/courses?price=free');
    await page.getByRole('button', { name: 'Price range' }).click();
    await page.getByRole('spinbutton', { name: 'Minimum price' }).fill('500');
    await page.getByRole('spinbutton', { name: 'Maximum price' }).fill('100');
    await page.getByRole('button', { name: 'Apply' }).click();
    await expect(page).toHaveURL(/price_min=500/);
    await page.getByRole('button', { name: 'Price range' }).click();
    await expect(page.getByRole('spinbutton', { name: 'Minimum price' })).toHaveValue('100');
    await expect(page.getByRole('spinbutton', { name: 'Maximum price' })).toHaveValue('500');
  });

  test('names the currency prices are in', issue(605), async ({ page }) => {
    await page.goto('/courses?price=free');
    await page.getByRole('button', { name: 'Price range' }).click();
    await expect(page.getByText(/prices in (₹|INR)/i)).toBeVisible();
  });

  test('writes "1 review", not "1 reviews"', issue(631), async ({ page }) => {
    await expect(page.getByRole('main')).not.toContainText(/\b1 reviews\b/);
  });

  test('a course overview is public like its lessons', issue(590), async ({ page }) => {
    await page.goto(`/courses/${SQL_LESSON.course}`);
    await expect(page).not.toHaveURL(/\/login/);
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
  });

  test('a lesson of a public course can be read signed out', { tag: '@smoke' }, async ({ course, lesson }) => {
    const playbook = course(PUBLIC_LESSON.course);
    await playbook.goto();
    await playbook.openLesson(PUBLIC_LESSON.name);
    await expect(lesson.page).not.toHaveURL(/\/login/);
    await expect(lesson.article).not.toBeEmpty();
  });
});

test.describe('V5 paths', () => {
  test('lists the problem lists', { tag: '@smoke' }, async ({ page }) => {
    await page.goto('/paths');
    await expect(page.getByRole('link', { name: /neetcode 150/i })).toBeVisible();
  });

  for (const slug of COUNTED_PATHS) {
    test(`${slug} lists as many problems as its progress counter`, issue(606), async ({ page }) => {
      await page.goto(`/paths/${slug}`);
      const counter = await page.getByRole('main').getByText(/\/\s*\d+\s*solved/).first().textContent();
      const total = Number(counter?.match(/\d+/)?.[0]);
      expect(total).toBeGreaterThan(0);
      await expect(page.getByRole('table', { name: 'Path problems' }).getByRole('checkbox')).toHaveCount(total);
    });
  }

  test('row checkboxes are named after their problem', issue(607), async ({ page }) => {
    await page.goto('/paths/neetcode-150');
    await expect(page.getByRole('checkbox').first()).toBeVisible();
    await expect(page.getByRole('checkbox', { name: 'To do', exact: true })).toHaveCount(0);
  });
});
