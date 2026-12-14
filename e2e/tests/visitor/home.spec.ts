import { expect, test } from '../../src/fixtures';
import { issue } from '../../src/issues';

test.describe('V1 home page', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/');
  });

  test('leads to sign-up and sign-in', { tag: '@smoke' }, async ({ page }) => {
    await expect(page.getByRole('link', { name: /start free/i }).first()).toHaveAttribute('href', /\/register/);
    await expect(page.getByRole('link', { name: /log in/i }).first()).toHaveAttribute('href', /\/login/);
  });

  test('switches between individuals and organizations', async ({ page }) => {
    const name = /^organizations$/i;
    await page.getByRole('tab', { name }).or(page.getByRole('button', { name })).click();
    await expect(page.getByRole('tab', { name, selected: true }).or(page.getByRole('button', { name, pressed: true }))).toBeVisible();
  });

  test('renders course cards before they are scrolled into view', issue(615), async ({ page }) => {
    const lastCard = page.getByRole('article').last();
    await expect(lastCard).toHaveCSS('opacity', '1');
  });

  test('advertises as many courses as the catalog lists', issue(589), async ({ page }) => {
    const advertised = Number((await page.getByText(/\b\d+ courses\b/i).first().textContent())?.match(/\d+/)?.[0]);
    await page.goto('/courses');
    await expect(page.getByRole('article')).toHaveCount(advertised);
  });

  test('footer shows no development build string', issue(622, 642), async ({ app }) => {
    await expect(app.footer).not.toContainText(/-dev\.\d+/);
  });

  test('footer does not call a site that sells plans "not commercial"', issue(581), async ({ app }) => {
    await expect(app.footer).not.toContainText(/not commercial/i);
  });
});

test('V1 sign-in page paints within 3 seconds', issue(593), async ({ page }) => {
  await page.goto('/login');
  const firstPaint = await page.evaluate(
    () => performance.getEntriesByName('first-contentful-paint')[0]?.startTime ?? Number.POSITIVE_INFINITY,
  );
  expect(firstPaint).toBeLessThan(3_000);
});

test.describe('V2 organizations landing', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/org');
  });

  test('role matrix images have text alternatives', issue(613), async ({ page }) => {
    const images = page.getByRole('table').getByRole('img');
    await expect(images.first()).toBeVisible();
    for (const image of await images.all()) await expect(image).toHaveAccessibleName(/\S/);
  });

  test('the "Most popular" plan can be chosen', issue(580), async ({ page }) => {
    const popularPlan = page.getByRole('article').or(page.getByRole('listitem')).filter({ hasText: /most popular/i });
    await expect(popularPlan.getByRole('button').or(popularPlan.getByRole('link')).first()).toBeEnabled();
  });
});

test.describe('V3 demo tour', () => {
  test('stays inside the demo when a course card is opened', issue(591), async ({ page, login }) => {
    await login.goto();
    await login.demoLink.click();
    await expect(page).toHaveURL(/\/demo\/tour/);

    await page.getByRole('main').getByRole('link').filter({ has: page.getByRole('heading') }).first().click();
    await expect(page).toHaveURL(/\/demo\//);
    await expect(page.getByText(/demo/i).first()).toBeVisible();
  });
});
