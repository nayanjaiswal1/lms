import { expect, test } from '../../src/fixtures';
import { COUNTED_PATHS, SQL_LESSON } from '../../src/data';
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

  test('rejects a price range whose minimum is above its maximum', issue(605), async ({ page }) => {
    await page.getByRole('spinbutton', { name: /min/i }).fill('500');
    await page.getByRole('spinbutton', { name: /max/i }).fill('100');
    await expect(page.getByText(/minimum.*(greater|more) than.*maximum|min.*max/i)).toBeVisible();
  });

  test('shows the currency next to prices', issue(605), async ({ page }) => {
    await expect(page.getByText(/₹|INR/).first()).toBeVisible();
  });

  test('writes "1 review", not "1 reviews"', issue(631), async ({ page }) => {
    await expect(page.getByRole('main')).not.toContainText(/\b1 reviews\b/);
  });

  test('a course overview is public like its lessons', issue(590), async ({ page }) => {
    await page.goto(`/courses/${SQL_LESSON.course}`);
    await expect(page).not.toHaveURL(/\/login/);
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
  });

  test('a lesson can be read signed out', { tag: '@smoke' }, async ({ lesson }) => {
    await lesson.goto(SQL_LESSON.course, SQL_LESSON.id);
    await expect(lesson.article).not.toBeEmpty();
  });
});

test.describe('V5 paths', () => {
  test('lists the problem lists', { tag: '@smoke' }, async ({ page }) => {
    await page.goto('/paths');
    await expect(page.getByRole('link', { name: /neetcode 150/i })).toBeVisible();
  });

  for (const { slug, count } of COUNTED_PATHS) {
    test(`${slug} holds the ${count} problems its name promises`, issue(606), async ({ page }) => {
      await page.goto(`/paths/${slug}`);
      await expect(page.getByRole('main').getByRole('checkbox')).toHaveCount(count);
    });
  }

  test('row checkboxes are named after their problem', issue(607), async ({ page }) => {
    await page.goto('/paths/neetcode-150');
    await expect(page.getByRole('checkbox').first()).toBeVisible();
    await expect(page.getByRole('checkbox', { name: 'To do', exact: true })).toHaveCount(0);
  });
});
