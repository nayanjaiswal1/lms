import { expect, test } from '../../src/fixtures';
import { SQL_LESSON, TEST_MARK } from '../../src/data';
import { details, issue } from '../../src/issues';
import { need } from '../../src/need';

test.describe('L4 reading a lesson', () => {
  test.beforeEach(async ({ lesson }) => {
    await lesson.goto(SQL_LESSON.course, SQL_LESSON.id);
  });

  test('the article is plain content, not one big button', issue(568, 680), async ({ lesson }) => {
    await expect(lesson.page.getByRole('button').filter({ has: lesson.article })).toHaveCount(0);
    for (const button of await lesson.page.getByRole('button').all()) await expect(button).toHaveAccessibleName(/\S/);
  });

  test('has one main landmark and a skip link', issue(641), async ({ page }) => {
    await expect(page.getByRole('main')).toHaveCount(1);
    await expect(page.getByRole('link', { name: /skip to (main )?content/i })).toBeAttached();
  });

  test('an enrolled learner sees no lock on the lesson being read', issue(608), async ({ page }) => {
    await expect(page.getByRole('img', { name: /requires enrollment/i })).toHaveCount(0);
  });

  test('leaving a lesson with nothing unsaved asks nothing', issue(686), async ({ page }) => {
    const dialogs: string[] = [];
    page.on('dialog', async (dialog) => {
      dialogs.push(dialog.type());
      await dialog.accept();
    });
    await page.getByRole('link', { name: /dashboard|back to course/i }).first().click();
    await expect(page).not.toHaveURL(/\/learn\//);
    expect(dialogs).toEqual([]);
  });
});

test.describe('L4 Engineering Playbook translation', () => {
  test.beforeEach(async ({ course }) => {
    const playbook = course('engineering-playbook');
    await playbook.goto();
    await playbook.openLesson(/jwt/i);
  });

  test('the language options are exposed to assistive technology', issue(672, 671, 702), async ({ page }) => {
    await page.getByRole('button', { name: /language/i }).or(page.getByRole('combobox', { name: /language/i })).click();
    await expect(page.getByRole('option', { name: /hindi \(latin\)|hinglish/i })).toBeVisible();
  });

  test('does not point readers to internal authoring files', issue(670, 682), async ({ lesson }) => {
    await expect(lesson.article).not.toContainText(/\b\d{2}-code\.md\b/);
  });

  test('plain code samples carry no "running code is disabled" icon', issue(674), async ({ page }) => {
    await expect(page.getByRole('img', { name: /running code is disabled/i })).toHaveCount(0);
  });
});

test.describe('L5 knowledge checks', () => {
  test.beforeEach(async ({ lesson }) => {
    await lesson.goto(SQL_LESSON.course, SQL_LESSON.id);
  });

  test('show code as code, not raw backticks', issue(689), async ({ lesson }) => {
    await expect(lesson.knowledgeChecks.first()).toBeVisible();
    for (const check of await lesson.knowledgeChecks.all()) await expect(check).not.toContainText('`');
  });

  test('a wrong answer comes with a hint', details({ tag: '@writes', lock: 'sql-lesson' }, issue(645, 690)), async ({ lesson }) => {
    const feedback = need(await lesson.feedbackForWrongAnswer(lesson.knowledgeChecks.first()), 'Every option was graded correct; nothing to check');
    await expect(feedback).not.toHaveText(/^\s*(incorrect|not quite)[,.]?\s*(try again\.?)?\s*$/i);
  });

  test('answers are still shown after a reload', details({ tag: '@writes', lock: 'sql-lesson' }, issue(632, 699)), async ({ lesson, page }) => {
    const check = lesson.knowledgeChecks.first();
    await lesson.answerCheck(check);
    await page.reload();
    await expect(check.getByRole('radio', { checked: true })).toHaveCount(1);
  });
});

test.describe('L6 marking a lesson complete', { tag: '@writes' }, () => {
  test.describe.configure({ mode: 'serial', lock: 'sql-lesson' });

  test.beforeEach(async ({ lesson }) => {
    await lesson.goto(SQL_LESSON.course, SQL_LESSON.id);
    await lesson.resetCompletion();
  });

  test('a disabled button says what is missing', issue(587), async ({ lesson }) => {
    const explained = lesson.page.getByRole('button', { name: /mark as complete/i, disabled: true, description: /\S/ });
    const enabled = lesson.page.getByRole('button', { name: /mark as complete/i, disabled: false });
    await expect(explained.or(enabled)).toBeVisible();
  });

  test('a double click completes the lesson once', issue(586), async ({ lesson }) => {
    await lesson.answerAllChecks();
    await lesson.markComplete.dblclick();
    await expect(lesson.completed).toBeVisible();
  });

  test('progress updates without leaving the page', issue(685), async ({ lesson, page }) => {
    const progress = page.getByRole('progressbar').first();
    const before = await progress.getAttribute('aria-valuenow');
    await lesson.answerAllChecks();
    await lesson.markComplete.click();
    await expect(lesson.completed).toBeVisible();
    await expect(progress).not.toHaveAttribute('aria-valuenow', before ?? '');
  });
});

test.describe('L7 SQL sandbox', () => {
  test('runs a query and shows rows', { tag: '@smoke' }, async ({ lesson }) => {
    await lesson.goto(SQL_LESSON.course, SQL_LESSON.id);
    await lesson.runSql.first().click();
    await expect(lesson.page.getByRole('table').first().getByRole('row').nth(1)).toBeVisible();
  });

  test('shows a clear error for invalid SQL and can reset the query', async ({ lesson, page }) => {
    await lesson.goto(SQL_LESSON.course, SQL_LESSON.id);
    const editor = page.getByRole('textbox', { name: /sql|query|editor/i }).first();
    const original = await editor.textContent();
    await editor.click();
    await page.keyboard.press('ControlOrMeta+A');
    await page.keyboard.type('SELEC nonsense');
    await lesson.runSql.first().click();
    await expect(page.getByText(/syntax error/i).first()).toBeVisible();

    await page.getByRole('button', { name: /reset query/i }).first().click();
    await expect(editor).toHaveText(original ?? '');
  });
});

test.describe('L8 Java code boxes', () => {
  test('an empty run explains itself in plain words', issue(698), async ({ course, page }) => {
    const java = course('java-mastery');
    await java.goto();
    await java.startLink.click();
    const editor = page.getByRole('textbox', { name: /code|editor/i }).first();
    await editor.click();
    await page.keyboard.press('ControlOrMeta+A');
    await page.keyboard.press('Delete');
    await page.getByRole('button', { name: /^run/i }).first().click();
    await expect(page.getByText(/code is required\./)).toHaveCount(0);
    await expect(page.getByText(/file0\.code\.java/)).toHaveCount(0);
  });
});

test.describe('L9 Python coding challenges', () => {
  test('the problems load', issue(676), async ({ course, page }) => {
    const python = course('advanced-python-interview');
    await python.goto();
    await python.openLesson(/coding challenges/i);
    await expect(page.getByText(/couldn.t load the problems/i)).toHaveCount(0);
    await expect(page.getByRole('main').getByRole('link').first()).toBeVisible();
  });
});

test.describe('L17 lesson notes', () => {
  test('a note is saved and survives a reload', details({ tag: '@writes', lock: 'sql-lesson-note' }, issue(565, 681)), async ({ app, lesson, page }) => {
    const note = `${TEST_MARK} note ${Date.now()}`;
    await lesson.goto(SQL_LESSON.course, SQL_LESSON.id);
    await lesson.noteBox.fill(note);
    await lesson.saveNote.click();
    await expect(app.message(/saved/i)).toBeVisible();

    await page.reload();
    await expect(lesson.noteBox).toHaveValue(note);

    await lesson.noteBox.clear();
    await lesson.saveNote.click();
  });
});
