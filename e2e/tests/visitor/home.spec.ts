import { expect, test } from '../../src/fixtures';
import { issue } from '../../src/issues';

test.describe('V1 home page', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/');
  });

  test('leads to sign-up and sign-in', { tag: '@smoke' }, async ({ page }) => {
    await expect(page.getByRole('link', { name: /start free/i }).first()).toHaveAttribute('href', /\/register/);
    await expect(page.getByRole('link', { name: /^sign in$/i }).first()).toHaveAttribute('href', /\/login/);
  });

  test('switches between individuals and organizations', async ({ page }) => {
    await page.getByRole('link', { name: /^for organizations$/i }).first().click();
    await expect(page).toHaveURL(/\/org\b/);
    await page.getByRole('link', { name: /^for individuals$/i }).first().click();
    await expect(page).not.toHaveURL(/\/org\b/);
  });

  test('renders course cards before they are scrolled into view', issue(615), async ({ page }) => {
    const lastCard = page.getByRole('article').last();
    await expect(lastCard).toHaveCSS('opacity', '1');
  });

  test('advertises as many courses as the catalog lists', issue(589), async ({ page }) => {
    const claim = await page.getByText(/\b\d+ public courses\b/i).first().textContent();
    const advertised = Number(claim?.match(/(\d+) public courses/i)?.[1]);
    expect(advertised).toBeGreaterThan(0);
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
  await expect
    .poll(() => page.evaluate(() => performance.getEntriesByName('first-contentful-paint')[0]?.startTime ?? null))
    .not.toBeNull();
  const firstPaint = await page.evaluate(() => performance.getEntriesByName('first-contentful-paint')[0]?.startTime ?? 0);
  expect(firstPaint).toBeLessThan(3_000);
});

test.describe('V2 organizations landing', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/org');
  });

  test('the role matrix answers every cell in words', issue(613), async ({ page }) => {
    const cells = page.getByRole('table', { name: /what each role can do/i }).getByRole('cell');
    await expect(cells.first()).toBeVisible();
    for (const cell of await cells.all()) await expect(cell).toHaveText(/\S/);
  });

  test('every plan offers a next step', issue(580), async ({ page }) => {
    const plans = page.getByRole('region', { name: /free to start/i }).getByRole('article');
    await expect(plans.first()).toBeVisible();
    for (const plan of await plans.all()) await expect(plan.getByRole('link').first()).toBeVisible();
  });
});

test.describe('V3 demo tour', () => {
  test('stays inside the demo when a course card is opened', issue(591), async ({ page, login }) => {
    await login.goto();
    await login.demoLink.click();
    await page.getByRole('link', { name: /start exploring/i }).click();
    await expect(page).toHaveURL(/\/demo\/tour/);

    await page.getByRole('main').getByRole('link').filter({ has: page.getByRole('heading') }).first().click();
    await expect(page).toHaveURL(/\/demo\//);
    await expect(page.getByText(/demo/i).first()).toBeVisible();
  });
});
