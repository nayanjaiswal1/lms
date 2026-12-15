import { expect, type Locator, type Page } from '@playwright/test';

export class ProfileEditPage {
  readonly fullName: Locator;
  readonly bio: Locator;
  readonly currentRole: Locator;
  readonly handle: Locator;
  readonly github: Locator;
  readonly saveChanges: Locator;
  readonly saveLinks: Locator;

  constructor(readonly page: Page) {
    this.fullName = page.getByLabel(/full name/i);
    this.bio = page.getByLabel(/^bio/i);
    this.currentRole = page.getByLabel(/current role/i);
    this.handle = page.getByLabel(/handle|display name/i);
    this.github = page.getByLabel(/github/i);
    this.saveChanges = page.getByRole('button', { name: /save changes/i });
    this.saveLinks = page.getByRole('button', { name: /save links/i });
  }

  async goto(): Promise<void> {
    await this.page.goto('/settings/profile/edit');
    await expect(this.fullName).toBeVisible();
  }

  async saveAndReload(button: Locator = this.saveChanges): Promise<void> {
    await button.click();
    await expect(button).toBeEnabled();
    await this.page.reload();
    await expect(this.fullName).toBeVisible();
  }
}
