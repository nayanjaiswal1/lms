import { expect, type Locator, type Page } from '@playwright/test';

export class CoursePage {
  readonly heading: Locator;
  readonly enrolButton: Locator;
  readonly actionsButton: Locator;
  readonly startLink: Locator;

  constructor(
    readonly page: Page,
    readonly slug: string,
  ) {
    this.heading = page.getByRole('heading', { level: 1 });
    this.enrolButton = page.getByRole('button', { name: /^enrol+(ing…)?$/i });
    this.actionsButton = page.getByRole('button', { name: 'Course actions' });
    this.startLink = page.getByRole('link', { name: /continue learning|start course|resume/i }).first();
  }

  async goto(): Promise<void> {
    await this.page.goto(`/courses/${this.slug}`);
    await expect(this.heading).toBeVisible();
  }

  async isEnrolled(): Promise<boolean> {
    await expect(this.enrolButton.or(this.actionsButton)).toBeVisible();
    return this.actionsButton.isVisible();
  }

  async ensureNotEnrolled(): Promise<void> {
    if (await this.isEnrolled()) await this.unenrol();
  }

  async enrol(): Promise<void> {
    await this.enrolButton.click();
    await expect(this.actionsButton).toBeVisible();
  }

  async unenrol(): Promise<void> {
    await this.actionsButton.click();
    await this.page.getByRole('menuitem', { name: 'Unenroll' }).click();
    await this.page.getByRole('alertdialog').getByRole('button', { name: 'Unenroll' }).click();
    await expect(this.enrolButton).toBeVisible();
  }

  async expandOutline(): Promise<void> {
    const closed = this.page.getByRole('main').locator('details:not([open]) > summary');
    for (let left = await closed.count(); left > 0; left--) await closed.first().click();
    await expect(closed).toHaveCount(0);
  }

  async openLesson(name: string | RegExp): Promise<void> {
    await this.expandOutline();
    await this.page.getByRole('link', { name }).first().click();
    await expect(this.page.getByRole('article').first()).toBeVisible();
  }

  async openFirstLab(): Promise<void> {
    await this.openLesson(/^lab\b/i);
  }
}
