import type { Page } from '@playwright/test';
import { expect, test } from '../../src/fixtures';
import { issue } from '../../src/issues';

const SECTION_QUIZ = /^quiz: big picture/i;
const MAX_QUESTIONS = 100;

async function answerAndSubmit(page: Page): Promise<void> {
  const submit = page.getByRole('button', { name: /^submit/i });
  const next = page.getByRole('button', { name: /^next/i });
  for (let question = 0; question < MAX_QUESTIONS; question++) {
    await page.getByRole('radio').first().check();
    await expect(submit.or(next).first()).toBeVisible();
    if (await submit.isVisible()) break;
    await next.click();
  }
  await submit.click();
  await page.getByRole('alertdialog').getByRole('button', { name: /submit/i }).click();
}

test.describe('L14 and L15 a section quiz, start to result', { tag: '@writes' }, () => {
  test.describe.configure({ lock: 'git-quiz' });

  test.beforeEach(async ({ course, page }) => {
    const git = course('git');
    await git.goto();
    await git.openLesson(SECTION_QUIZ);
    await page.getByRole('button', { name: /start assessment/i }).click();
  });

  test('a practice quiz does not demand camera proctoring', issue(598, 683), async ({ page }) => {
    await expect(page.getByText(/camera/i).filter({ hasText: /required/i })).toHaveCount(0);
  });

  test('the result reviews each answer and leads back to the course', issue(599, 684, 693, 643, 694), async ({ page }) => {
    await page.getByRole('button', { name: /begin/i }).click();
    await answerAndSubmit(page);
    await expect(page).toHaveURL(/\/assessments\/result\//);

    const survey = page.getByRole('dialog');
    await expect(survey).toBeVisible();
    await expect(survey.getByRole('radio', { name: /^1 star/i })).not.toBeFocused();
    await page.keyboard.press('Escape');
    await expect(survey).toBeHidden();

    const review = page.getByRole('main');
    await expect(review.getByText(/your answer/i).first()).toBeVisible();
    await expect(review.getByText(/correct answer/i).first()).toBeVisible();
    await expect(review).not.toContainText(/\boption [1-9]\b/i);

    await page.getByRole('link', { name: /back to course|git/i }).first().click();
    await expect(page).toHaveURL(/\/courses\/git/);
  });
});

test('L16 my assessments lists every completed attempt', issue(600), async ({ page }) => {
  await page.goto('/assessments');
  const completed = page.getByText(/completed/i).first();
  await expect(completed).toBeVisible();
  await expect(page.getByText(/no assessments assigned yet/i)).toHaveCount(0);
});
