import { expect, test } from '../../src/fixtures';
import { issue, stillOpen } from '../../src/issues';

test('S11 the queue tiles on the overview open their queues', issue(794), async ({ page }) => {
  await page.goto('/platform');
  await expect(page.getByRole('link', { name: /open tickets/i })).toHaveAttribute('href', /\/platform\/queues\/tickets/);
  await expect(page.getByRole('link', { name: /content reports/i })).toHaveAttribute('href', /\/platform\/queues\/reports/);
});

test.describe('S12 jobs', () => {
  test('the job list opens without a filter', stillOpen(794, 'platform jobs list crash'), async ({ app }) => {
    await app.expectPageAt('/platform/jobs');
  });

  test('a dead job opens to show why it failed', issue(794), async ({ app, page }) => {
    await page.goto('/platform/jobs?status=dead');
    const job = page.getByRole('main').getByRole('table').getByRole('link').first();
    test.skip((await job.count()) === 0, 'No dead jobs to open');
    await job.click();
    await expect(page).toHaveURL(/\/platform\/jobs\/[^/?]+$/);
    await expect(app.crash).toBeHidden();
  });
});

test.describe('S13 AI usage and email', () => {
  test('AI calls are counted against an organization', stillOpen(794, 'AI usage not attributed to orgs'), async ({ page }) => {
    await page.goto('/platform/ai-usage/orgs');
    await expect(page.getByRole('main')).not.toContainText(/no organization/i);
  });

  test('the weekly digest can be opted out of', stillOpen(794, 'weekly digest marked transactional'), async ({ page }) => {
    await page.goto('/platform/email');
    const weekly = page.getByRole('row').filter({ hasText: /your week on mindforge/i });
    test.skip((await weekly.count()) === 0, 'No weekly digest in the log');
    await expect(weekly.first()).not.toContainText(/transactional/i);
  });

  test('email subjects are written for people', stillOpen(794, 'raw email subjects'), async ({ page }) => {
    await page.goto('/platform/email');
    await expect(page.getByRole('main')).not.toContainText(/\b(auth_verify|session_evicted)\b/);
  });
});
