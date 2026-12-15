import { expect, test } from '../../src/fixtures';
import { issue } from '../../src/issues';


test('O1 the dashboard shows the organization', issue(652), async ({ app, page }) => {
  await page.goto('/dashboard');
  await expect(app.mainNav.getByRole('link', { name: /organi[sz]ation|members/i }).first()).toBeVisible();
});

test('O2 organization settings open', issue(652), async ({ app }) => {
  await app.expectPageAt('/org/settings');
});

test.describe('O3 creating an organization (not submitted)', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/org/create');
    await page.getByLabel(/^name/i).fill('QA-TEST Org');
  });

  test('the slug error clears once the slug is valid', issue(653), async ({ page }) => {
    await expect(page.getByLabel(/slug/i)).toHaveValue('qa-test-org');
    await expect(page.getByText(/slug must be at least/i)).toHaveCount(0);
  });

  test('the address preview uses the real domain', issue(653), async ({ page }) => {
    await expect(page.getByText(/sadhaklab\.in\/qa-test-org/)).toBeVisible();
  });
});

test('O4 members, batches, invites, roles and the audit log are reachable', issue(652), async ({ page }) => {
  await page.goto('/org/settings');
  for (const area of [/members/i, /batches/i, /invit/i, /roles/i, /audit/i]) {
    await expect(page.getByRole('link', { name: area }).first()).toBeVisible();
  }
});
