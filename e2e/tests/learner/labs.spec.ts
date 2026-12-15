import { expect, test } from '../../src/fixtures';
import { details, issue } from '../../src/issues';

const runningLab = /stop lab|end lab|open terminal/i;

test.describe('L10 labs', () => {
  test('outline tags labs as labs, not readings', issue(644, 647, 687), async ({ course, page }) => {
    await course('git').goto();
    const labRow = page.getByRole('link', { name: /^lab\b/i }).first();
    await expect(labRow).toBeVisible();
    await expect(labRow).not.toContainText(/reading/i);
  });

  test('a lab page does not give away the graded answer', issue(665, 687), async ({ course, page }) => {
    const linux = course('linux');
    await linux.goto();
    await linux.openFirstLab();
    await expect(page.getByRole('main')).not.toContainText('RISTRETTO');
  });

  test('an enrolled learner can launch a lab', details({ tag: '@writes' }, issue(572)), async ({ app, course, lesson }) => {
    const git = course('git');
    await git.goto();
    await git.openFirstLab();
    await lesson.launchLab.click();
    await expect(app.message(/insufficient permissions/i)).toHaveCount(0);
    await expect(lesson.page.getByRole('button', { name: runningLab }).first()).toBeVisible({ timeout: 120_000 });
  });

  test('a lab is ready within a minute', details({ tag: ['@writes', '@slow'] }, issue(594)), async ({ course, lesson }) => {
    test.slow();
    const git = course('git');
    await git.goto();
    await git.openFirstLab();
    await lesson.launchLab.click();
    await expect(lesson.page.getByRole('button', { name: runningLab }).first()).toBeVisible({ timeout: 60_000 });
  });
});

test.describe('L11 lab-gated Kubernetes lessons', { tag: ['@writes', '@slow'] }, () => {
  test('lesson 1 can be completed once its checks are answered', issue(677), async ({ course, lesson }) => {
    test.slow();
    const kubernetes = course('fast-kubernetes');
    await kubernetes.goto();
    await kubernetes.startLink.click();
    await lesson.resetCompletion();
    await lesson.answerAllChecks();
    await expect(lesson.markComplete).toBeEnabled();
  });
});

test.describe('L13 outline "Mark lab as done"', { tag: '@writes' }, () => {
  test('grants XP once, however often it is toggled', issue(679), async ({ course, page }) => {
    const git = course('git');
    const labToggle = page.getByRole('checkbox', { name: /lab/i }).first();
    const totalXp = async () => {
      await page.goto('/settings/profile');
      const text = await page.getByRole('main').getByText(/[\d,]+\s*XP/).first().textContent();
      return Number(text?.replace(/\D/g, ''));
    };

    await git.goto();
    await labToggle.check();
    const afterFirstTick = await totalXp();

    await git.goto();
    await labToggle.uncheck();
    await labToggle.check();
    expect(await totalXp()).toBe(afterFirstTick);
  });
});
