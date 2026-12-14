import { expect, type Locator, type Page } from '@playwright/test';
import type { Credentials } from '../env';
import { totp } from '../totp';

export class LoginPage {
  readonly email: Locator;
  readonly password: Locator;
  readonly submit: Locator;
  readonly github: Locator;
  readonly demoLink: Locator;

  constructor(readonly page: Page) {
    this.email = page.getByLabel(/^email/i);
    this.password = page.getByLabel(/^password/i);
    this.submit = page.getByRole('button', { name: /^(sign in|log in)$/i });
    this.github = page.getByRole('button', { name: /github/i });
    this.demoLink = page.getByRole('link', { name: /try the demo/i });
  }

  async goto(next?: string): Promise<void> {
    await this.page.goto(next ? `/login?next=${encodeURIComponent(next)}` : '/login');
  }

  async signIn({ email, password, totpSecret }: Credentials): Promise<void> {
    await this.email.fill(email);
    await this.password.fill(password);
    await this.submit.click();
    if (totpSecret) {
      await this.page.getByRole('textbox', { name: /code/i }).fill(totp(totpSecret));
      await this.page.getByRole('button', { name: /verify|continue|sign in/i }).click();
    }
    await expect(this.page).not.toHaveURL(/\/login/, { timeout: 90_000 });
  }
}
