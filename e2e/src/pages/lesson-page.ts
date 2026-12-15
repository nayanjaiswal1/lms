import { expect, type Locator, type Page } from '@playwright/test';

export class LessonPage {
  readonly article: Locator;
  readonly knowledgeChecks: Locator;
  readonly markComplete: Locator;
  readonly completed: Locator;
  readonly noteBox: Locator;
  readonly saveNote: Locator;
  readonly runSql: Locator;
  readonly launchLab: Locator;

  constructor(readonly page: Page) {
    this.article = page.getByRole('article').first();
    this.knowledgeChecks = page.getByRole('group').filter({ has: page.getByRole('radiogroup') });
    this.markComplete = page.getByRole('button', { name: /mark as complete/i });
    this.completed = page.getByRole('button', { name: /^completed$/i });
    this.noteBox = page.getByRole('textbox', { name: /note/i });
    this.saveNote = page.getByRole('button', { name: /save note/i });
    this.runSql = page.getByRole('button', { name: /run sql/i });
    this.launchLab = page.getByRole('button', { name: /launch lab/i });
  }

  async goto(course: string, lessonId: string): Promise<void> {
    await this.page.goto(`/courses/${course}/learn/${lessonId}`);
    await expect(this.article).toBeVisible();
  }

  private grade(check: Locator): Locator {
    return check.getByRole('button', { name: 'Check answer' });
  }

  private result(check: Locator): Locator {
    return check.getByRole('status');
  }

  private correct(check: Locator): Locator {
    return this.result(check).filter({ hasText: /^(correct|you answered this correctly)$/i });
  }

  private async tryOption(check: Locator, option: Locator): Promise<void> {
    await option.check();
    await this.grade(check).click();
    await expect(this.result(check)).toHaveText(/\S/);
  }

  async answerCheck(check: Locator): Promise<void> {
    await expect(check.getByRole('radio').first()).toBeVisible();
    if (await this.correct(check).isVisible()) return;

    for (const option of await check.getByRole('radio').all()) {
      await this.tryOption(check, option);
      if (await this.correct(check).isVisible()) return;
    }
    throw new Error('No option of this knowledge check was graded correct');
  }

  async feedbackForWrongAnswer(check: Locator): Promise<Locator | null> {
    const incorrect = this.result(check).filter({ hasText: /not quite/i });
    for (const option of await check.getByRole('radio').all()) {
      await this.tryOption(check, option);
      if (await incorrect.isVisible()) return incorrect;
    }
    return null;
  }

  async answerAllChecks(): Promise<void> {
    for (const check of await this.knowledgeChecks.all()) await this.answerCheck(check);
  }

  async resetCompletion(): Promise<void> {
    await expect(this.markComplete.or(this.completed)).toBeVisible();
    if (await this.completed.isVisible()) {
      await this.completed.click();
      await expect(this.markComplete).toBeVisible();
    }
  }
}
