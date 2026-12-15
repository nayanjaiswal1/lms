import type { Page } from '@playwright/test';
import { expect, test } from '../../src/fixtures';
import { TEST_MARK } from '../../src/data';
import { issue } from '../../src/issues';

test.describe('L20 editing the profile', { tag: '@writes' }, () => {
  test.describe.configure({ mode: 'serial', lock: 'learner-profile' });

  test.beforeEach(async ({ profile }) => {
    await profile.goto();
  });

  test('social links are stored', issue(566), async ({ profile }) => {
    await profile.github.fill('https://github.com/qa-test');
    await profile.saveAndReload(profile.saveLinks);
    await expect(profile.github).toHaveValue('https://github.com/qa-test');
  });

  test('a javascript: link is refused', issue(566), async ({ profile }) => {
    await profile.github.fill('javascript:alert(1)');
    await profile.saveAndReload(profile.saveLinks);
    await expect(profile.github).not.toHaveValue(/^javascript:/);
  });

  test('a name of only spaces is refused', issue(567), async ({ profile }) => {
    const name = await profile.fullName.inputValue();
    await profile.fullName.fill('   ');
    await profile.saveAndReload();
    await expect(profile.fullName).toHaveValue(name);
  });

  test('optional fields can be cleared', issue(575), async ({ profile }) => {
    await profile.bio.fill(`${TEST_MARK} bio`);
    await profile.saveAndReload();
    await profile.bio.clear();
    await profile.saveAndReload();
    await expect(profile.bio).toHaveValue('');
  });

  test('a handle with spaces or symbols is refused', issue(576), async ({ profile }) => {
    await profile.handle.fill('bad handle!!');
    await profile.saveChanges.click();
    await expect(profile.handle).toHaveAttribute('aria-invalid', 'true');
  });

  test('saving confirms it worked', issue(623), async ({ app, profile }) => {
    await profile.saveChanges.click();
    await expect(app.message(/saved|updated/i)).toBeVisible();
  });
});

test.describe('L20 profile overview', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/settings/profile/activity');
  });

  test('lifetime stats show no placeholder values', issue(629), async ({ page }) => {
    await expect(page.getByRole('main')).not.toContainText(/0\s*coming soon/i);
  });

  test('speaks plainly about recent activity', issue(621), async ({ page }) => {
    await page.goto('/settings/profile');
    await expect(page.getByRole('main')).not.toContainText(/recent AC\b/);
  });
});

test.describe('L21 privacy', { tag: '@writes' }, () => {
  test.describe.configure({ mode: 'serial', lock: 'learner-privacy' });
  const publicProfile = (page: Page) => page.getByRole('switch', { name: /public profile/i });

  test('a private profile offers no "View public profile" link', issue(577), async ({ page }) => {
    await page.goto('/settings/privacy');
    await publicProfile(page).uncheck();
    await page.getByRole('button', { name: /save visibility/i }).click();
    await expect(page.getByRole('link', { name: /view public profile/i })).toBeHidden();
  });

  test('turning the profile public sticks and publishes it', issue(625), async ({ page }) => {
    await page.goto('/settings/privacy');
    await publicProfile(page).check();
    await page.getByRole('button', { name: /save visibility/i }).click();
    await expect(publicProfile(page)).toBeChecked();

    await page.getByRole('link', { name: /view public profile/i }).click();
    await expect(page).toHaveURL(/\/u\//);
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();

    await page.goto('/settings/privacy');
    await publicProfile(page).uncheck();
    await page.getByRole('button', { name: /save visibility/i }).click();
  });

  test('a nominee contact must be an email or phone number', issue(578), async ({ app, page }) => {
    await page.goto('/settings/privacy');
    await page.getByLabel(/email or phone/i).fill('not-an-email');
    await page.getByRole('button', { name: /save nominee/i }).click();
    await expect(app.message(/nominee saved/i)).toHaveCount(0);
  });
});

test.describe('L22 preferences', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/settings/preferences');
  });

  test('the time zone follows the browser, or says how to change it', issue(592), async ({ page }) => {
    const zone = page.getByRole('combobox', { name: /time ?zone/i });
    await expect(zone.filter({ hasText: /kolkata|india/i }).or(page.getByText(/time zone/i).filter({ hasText: /utc/i }))).toBeVisible();
  });

  test('the weekly goal shows a number of hours', issue(626), async ({ page }) => {
    await expect(page.getByText(/[–-]\s*h\b/)).toHaveCount(0);
  });

  test('integrations do not point to a missing section', issue(627), async ({ page }) => {
    await page.goto('/settings/integrations');
    await expect(page.getByRole('main')).not.toContainText(/section below/i);
  });
});

test.describe('L23 billing', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/billing');
  });

  test('the current plan is not "Coming soon"', issue(579), async ({ page }) => {
    const current = page.getByRole('article').filter({ hasText: /current/i });
    await expect(current).toBeVisible();
    await expect(current).not.toContainText(/coming soon/i);
  });

  test('every price says how often it is charged', issue(651), async ({ page }) => {
    for (const price of await page.getByText(/₹\s?\d/).all()) await expect(price).toContainText(/\/\s?(mo|month|yr|year)/i);
  });

  test('features are listed by their public names', issue(628), async ({ page }) => {
    await expect(page.getByRole('main')).not.toContainText(/Lesson Compiler Bottom Dock/);
  });
});

test('L24 a course review starts empty when a star is picked', issue(588), async ({ page }) => {
  await page.goto('/courses/git/reviews');
  await page.getByRole('radio', { name: /^4 stars?/i }).check();
  await expect(page.getByRole('textbox', { name: /review/i })).toHaveValue('');
});
