import { expect, test } from '../../src/fixtures';
import { COURSES, SQL_LESSON } from '../../src/data';
import { env } from '../../src/env';
import { issue } from '../../src/issues';

test.describe('L3 browse and enrol', () => {
  test('the signed-in catalog lists every course', { tag: '@smoke' }, async ({ page }) => {
    await page.goto('/courses/browse');
    await expect(page.getByRole('article')).toHaveCount(COURSES.length);
  });

  test(
    'enrolling once, even on a double click',
    { tag: '@writes', lock: `course:${env.scratchCourse}` },
    async ({ app, course }) => {
      const scratch = course(env.scratchCourse);
      await scratch.goto();
      await scratch.ensureNotEnrolled();

      await scratch.enrolButton.dblclick();
      await expect(scratch.actionsButton).toBeVisible();
      await expect(app.message(/already enrolled|something went wrong/i)).toHaveCount(0);
    },
  );

  test('page title and breadcrumb use the course name, not its slug', issue(616, 617), async ({ page, course }) => {
    const sql = course(SQL_LESSON.course);
    await sql.goto();
    const name = (await sql.heading.textContent())?.trim() ?? '';
    await expect(page).not.toHaveTitle(new RegExp(`^${SQL_LESSON.course}`));
    await expect(page.getByRole('navigation', { name: /breadcrumb/i })).toContainText(name);
  });

  test('readings are not counted as "solved"', issue(630), async ({ course }) => {
    const sql = course(SQL_LESSON.course);
    await sql.goto();
    await expect(sql.page.getByRole('main')).not.toContainText(/\d+ of \d+ solved/i);
  });
});

test.describe('L18 Interview Prep course', () => {
  test('contains no personal study plan', issue(669, 609), async ({ course }) => {
    const prep = course('interview-prep-45');
    await prep.goto();
    await expect(prep.page.getByRole('main')).not.toContainText(/100-Day Code Comeback/i);
  });

  test('system design case studies have content', issue(678), async ({ course, lesson }) => {
    const prep = course('interview-prep-45');
    await prep.goto();
    await prep.openLesson(/system design/i);
    await expect(lesson.article).not.toContainText(/not available yet/i);
    await expect(lesson.article).not.toBeEmpty();
  });
});

test.describe('L12 100 Days of DevOps', () => {
  test('the outline is grouped by day', issue(673), async ({ course }) => {
    const devops = course('100-days-of-devops');
    await devops.goto();
    await devops.expandOutline();
    await expect(devops.page.getByRole('main').getByText(/^Day 1\b/).first()).toBeVisible();
    await expect(devops.page.getByRole('main').getByText(/^Day 100\b/).first()).toBeAttached();
  });

  test('"This course includes" counts the labs', issue(647), async ({ course }) => {
    const devops = course('100-days-of-devops');
    await devops.goto();
    await expect(devops.page.getByText(/\d+ labs?\b/i).first()).toBeVisible();
  });
});
