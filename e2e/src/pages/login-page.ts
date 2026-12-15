import { expect, type Locator, type Page } from '@playwright/test';
import type { Credentials } from '../env';
import { totp } from '../totp';

const SIGN_IN_TIMEOUT = 90_000;

export class LoginPage {
  readonly email: Locator;
  readonly password: Locator;
  readonly submit: Locator;
  readonly github: Locator;
  readonly socialNotice: Locator;
  readonly demoLink: Locator;

  constructor(readonly page: Page) {
    this.email = page.getByLabel(/^email/i);
    this.password = page.getByLabel(/^password/i);
    this.submit = page.getByRole('button', { name: /^(sign in|log in)$/i });
    this.github = page.getByRole('link', { name: /^github$/i }).or(page.getByRole('button', { name: /^github$/i }));
    this.socialNotice = page.getByRole('paragraph').filter({ hasText: /google|github/i });
    this.demoLink = page.getByRole('link', { name: /try (the )?demo/i });
  }

  async goto(next?: string): Promise<void> {
    await this.page.goto(next ? `/login?next=${encodeURIComponent(next)}` : '/login');
  }

  async signIn({ email, password, totpSecret }: Credentials): Promise<void> {
    await this.email.fill(email);
    await this.password.fill(password);
    // Submitting before Turnstile solves sends an empty token and the API answers 400.
    await expect(this.page.locator('input[name="cf-turnstile-response"]')).not.toHaveValue('', { timeout: 30_000 });
    await this.submit.click();
    if (totpSecret) {
      await this.page.getByRole('textbox', { name: /code/i }).fill(totp(totpSecret));
      await this.page.getByRole('button', { name: /verify|continue|sign in/i }).click();
    }
    await expect(this.page).not.toHaveURL(/\/login/, { timeout: SIGN_IN_TIMEOUT });
    // A seeded account that has not accepted the current terms is sent to /legal/accept first.
    if (new URL(this.page.url()).pathname.startsWith('/legal/accept')) {
      await this.page.getByRole('checkbox').check();
      await this.page.getByRole('button', { name: /agree and continue/i }).click();
    }
  }
}
