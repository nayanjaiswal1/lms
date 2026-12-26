import { expect, test } from '../../src/fixtures';
import { LEGAL_PAGES } from '../../src/data';
import { env } from '../../src/env';
import { details, issue } from '../../src/issues';
import { need } from '../../src/need';

test.describe('V6 sign in', () => {
  test('uses a real Turnstile key, not Cloudflare\'s test key', details(issue(560), { tag: '@production' }), async ({ page, login }) => {
    await login.goto();
    const isTurnstile = (url: string) => url.includes('challenges.cloudflare.com');
    await expect.poll(() => page.frames().some((frame) => isTurnstile(frame.url()))).toBe(true);
    const testKey = /\/[123]x0{20,}/;
    expect(page.frames().filter((frame) => isTurnstile(frame.url()) && testKey.test(frame.url()))).toHaveLength(0);
  });

  test('never shows a GitHub button that cannot be used', issue(610), async ({ login }) => {
    await login.goto();
    await expect(login.submit).toBeVisible();
    await expect(login.github.and(login.page.locator('[aria-disabled="true"], [disabled]'))).toHaveCount(0);
  });

  test('keeps the email after a wrong password', issue(610), async ({ app, login }) => {
    await login.goto();
    await login.email.fill('qa.nobody@example.com');
    await login.password.fill('wrong password');
    await login.submit.click();
    await expect(app.message(/\S/).first()).toBeVisible();
    await expect(login.email).toHaveValue('qa.nobody@example.com');
  });

  test('returns to the ?next= page after signing in', { tag: '@smoke' }, async ({ page, login }) => {
    const learner = need(env.credentials('learner'), 'Needs E2E_LEARNER_EMAIL / _PASSWORD');
    await login.goto('/settings/profile');
    await login.signIn(learner);
    await expect(page).toHaveURL(/\/settings\/profile/);
  });
});

test.describe('V7 sign up', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/register');
  });

  test('every checkbox has an accessible name', issue(595), async ({ page }) => {
    const boxes = page.getByRole('checkbox');
    await expect(boxes.first()).toBeVisible();
    for (const box of await boxes.all()) await expect(box).toHaveAccessibleName(/\S/);
  });

  test('says why the social sign-up buttons are disabled', issue(595), async ({ page, login }) => {
    await expect(page.getByRole('checkbox').first()).toBeVisible();
    const locked = page.getByRole('link', { name: /^(google|github|linkedin)$/i }).and(page.locator('[aria-disabled="true"]'));
    if (await locked.count()) await expect(login.socialNotice).toBeVisible();
  });

  test('creates an account with email', { tag: '@writes' }, async ({ page }) => {
    const email = `qa.signup+${Date.now()}@example.com`;
    await page.getByLabel(/name/i).first().fill('QA-TEST Signup');
    await page.getByLabel(/^email/i).fill(email);
    await page.getByLabel(/^password/i).fill(`Qa-test-${Date.now()}!`);
    for (const box of await page.getByRole('checkbox').all()) await box.check();
    await page.getByRole('button', { name: /create account|sign up/i }).click();
    await expect(page).not.toHaveURL(/\/register/);
  });
});

test('V8 forgot password answers without revealing whether the account exists', { tag: '@writes' }, async ({ page }) => {
  await page.goto('/forgot-password');
  await page.getByLabel(/^email/i).fill('qa.nobody@example.com');
  await page.getByRole('button', { name: /reset|send/i }).click();
  await expect(page.getByText(/if an account exists|check your email/i)).toBeVisible();
});

test.describe('legal and contact pages', () => {
  for (const path of [...LEGAL_PAGES.map((p) => `/legal/${p}`), '/contact']) {
    test(`${path} has a way back to the site`, issue(611), async ({ page }) => {
      await page.goto(path);
      await expect(page.getByRole('banner').getByRole('link').first()).toBeVisible();
    });
  }

  test('the refund policy covers subscriptions', issue(612), async ({ page }) => {
    await page.goto('/legal/refund-policy');
    await expect(page.getByRole('main')).toContainText(/subscription/i);
  });
});
