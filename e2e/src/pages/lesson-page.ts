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
    this.article = page.getByRole('article');
    this.knowledgeChecks = page.getByRole('radiogroup');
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

  private gradeButton(check: Locator): Locator {
    return check.locator('xpath=following::button[1]');
  }

  private incorrectMessage(check: Locator): Locator {
    return check.locator('xpath=following::*[starts-with(normalize-space(.), "Incorrect")][1]');
  }

  async answerCheck(check: Locator): Promise<void> {
    const grade = this.gradeButton(check);
    const correct = grade.filter({ hasText: /^correct$/i });
    if (await correct.isVisible()) return;

    for (const option of await check.getByRole('radio').all()) {
      await option.check();
      await grade.click();
      await expect(correct.or(this.incorrectMessage(check))).toBeVisible();
      if (await correct.isVisible()) return;
    }
    throw new Error('No option of this knowledge check was graded correct');
  }

  async feedbackForWrongAnswer(check: Locator): Promise<Locator | null> {
    const grade = this.gradeButton(check);
    const incorrect = this.incorrectMessage(check);
    for (const option of await check.getByRole('radio').all()) {
      await option.check();
      await grade.click();
      await expect(grade.filter({ hasText: /^correct$/i }).or(incorrect)).toBeVisible();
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
