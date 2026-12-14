import { expect, test } from '../../src/fixtures';
import { issue } from '../../src/issues';


test.describe('S1 console overview', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/platform');
  });

  test('backups and restore drills have run', issue(561), async ({ page }) => {
    await expect(page.getByText(/last backup/i)).not.toContainText(/never/i);
    await expect(page.getByText(/last restore drill/i)).not.toContainText(/never/i);
  });

  test('every menu item can be clicked at 1440px', issue(585), async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    for (const name of ['Overview', 'Jobs & ops', 'Features', 'Labs']) {
      const banner = page.getByRole('banner');
      const item = banner.getByRole('button', { name }).or(banner.getByRole('link', { name }));
      await expect(item).toBeVisible();
      await item.click({ trial: true });
    }
  });

  test('writes "1 active learner", not "1 active learners"', issue(640), async ({ page }) => {
    await expect(page.getByRole('main')).not.toContainText(/\b1 active learners\b/);
  });

  test('uses one date format', issue(636), async ({ page }) => {
    await expect(page.getByRole('main')).not.toContainText(/\b\d{1,2}\/\d{1,2}\/\d{4}\b/);
  });
});

test.describe('S2 people', () => {
  test('search finds a user and opens their page', { tag: '@smoke' }, async ({ page }) => {
    await page.goto('/platform/users');
    await page.getByRole('searchbox').fill('qa');
    await page.getByRole('main').getByRole('link').first().click();
    await expect(page).toHaveURL(/\/platform\/users\/[^/]+$/);
  });

  test('an extra platform owner can be demoted from the UI', issue(597), async ({ page }) => {
    await page.goto('/platform/users');
    const owners = page.getByRole('row').filter({ hasText: /platform owner/i });
    await expect(owners.getByRole('button', { name: /remove|demote|change role/i }).first()).toBeAttached();
  });
});

test('S3 an organization opens without crashing', issue(571), async ({ page }) => {
  await page.goto('/platform/orgs');
  await page.getByRole('main').getByRole('link').first().click();
  await expect(page.getByText(/something went wrong/i)).toHaveCount(0);
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
});

test.describe('S4 What\'s new', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/platform/whats-new');
    await page.getByRole('button', { name: 'New entry' }).click();
  });

  test('a new entry starts as a draft', issue(582), async ({ page }) => {
    await expect(page.getByRole('switch', { name: 'Published' })).not.toBeChecked();
  });

  test('a javascript: link is refused before saving', issue(583), async ({ page }) => {
    const link = page.getByLabel(/link|url/i).first();
    await link.fill('javascript:alert(1)');
    await link.blur();
    await expect(link).toHaveAttribute('aria-invalid', 'true');
  });
});

test('S5 the email log shows real recipient addresses', issue(584, 635), async ({ page }) => {
  await page.goto('/platform/email');
  await expect(page.getByRole('row').nth(1)).toBeVisible();
  await expect(page.getByRole('main')).not.toContainText('[email protected]');
});

test('S6 payment tabs mark the current one', issue(638), async ({ page }) => {
  await page.goto('/platform/payments');
  await expect(page.getByRole('link', { name: /purchases/i }).and(page.locator('[aria-current="page"]'))).toBeVisible();
});

test.describe('S7 jobs and AI usage', () => {
  test('AI calls are not all failing', issue(563), async ({ page }) => {
    await page.goto('/platform/ai-usage');
    await expect(page.getByRole('main')).not.toContainText(/(\d+) of \1 (calls )?failed/i);
  });

  test('there are no dead jobs', issue(564), async ({ page }) => {
    await page.goto('/platform/jobs?status=dead');
    await expect(page.getByText(/no jobs/i)).toBeVisible();
  });

  test('org quotas are real numbers', issue(637), async ({ page }) => {
    await page.goto('/platform/jobs');
    await expect(page.getByRole('main')).not.toContainText(/\b0 \/ 0\b/);
  });

  test('no raw environment variable names are shown', issue(633, 634), async ({ page }) => {
    for (const path of ['/platform', '/platform/lab-economics']) {
      await page.goto(path);
      await expect(page.getByRole('main')).not.toContainText(/\b[A-Z][A-Z0-9]+(_[A-Z0-9]+){2,}\b/);
    }
  });
});

test('S8 the staff account has two-factor sign-in on', async ({ page }) => {
  await page.goto('/settings/security');
  await expect(page.getByText(/two-factor|2fa/i).first()).toBeVisible();
  await expect(page.getByRole('main')).toContainText(/enabled|on\b/i);
});

test.describe('S9 settings pages open (nothing is changed)', () => {
  for (const path of ['/platform/site-status', '/platform/pricing', '/platform/features', '/platform/labs']) {
    test(`${path} loads`, async ({ app }) => {
      await app.expectPageAt(path);
    });
  }

  test('severity is one labelled control', issue(639), async ({ page }) => {
    await page.goto('/platform/site-status');
    await expect(page.getByRole('combobox', { name: /severity/i })).toHaveCount(1);
    for (const box of await page.getByRole('combobox').all()) await expect(box).toHaveAccessibleName(/\S/);
  });
});

test('S10 sign-ins record the real client, not an internal address', issue(570), async ({ page }) => {
  await page.goto('/settings/security');
  await expect(page.getByRole('main')).not.toContainText(/\b10\.42\.\d+\.\d+\b/);
  await expect(page.getByRole('main')).not.toContainText(/\bnode\b/);
});
