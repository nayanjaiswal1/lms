import { expect, test } from '../../src/fixtures';
import { ENROLMENT_TABS, GATED_FEATURES, NAMED_ADMIN_PAGES } from '../../src/data';
import { details, issue, stillOpen } from '../../src/issues';

test.describe('O5 people directory', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/users');
  });

  test('the search filters the list', issue(794), async ({ page }) => {
    await page.getByRole('searchbox', { name: 'Search by name or email' }).fill('qa.');
    await expect(page).toHaveURL(/[?&]search=qa\./);
    const rows = page.getByRole('main').getByRole('row').filter({ has: page.getByRole('link') });
    await expect(rows.first()).toBeVisible();
    for (const row of await rows.all()) await expect(row).toContainText(/qa\./i);
  });

  test('names sort the same whatever their case', issue(794), async ({ page }) => {
    const names = (await page.getByRole('main').getByRole('row').getByRole('link').allTextContents()).map((n) => n.trim()).filter(Boolean);
    expect(names.length).toBeGreaterThan(1);
    expect(names).toEqual([...names].sort((a, b) => a.localeCompare(b, 'en', { sensitivity: 'base' })));
  });

  test('a user\'s audit trail shows the real sign-in address', stillOpen(794, 'sign-in IP is the cluster address'), async ({ page }) => {
    await page.getByRole('searchbox', { name: 'Search by name or email' }).fill('qa.learner');
    await page.getByRole('main').getByRole('row').getByRole('link').first().click();
    await page.getByRole('navigation', { name: 'User sections' }).getByRole('link', { name: 'Audit Log' }).click();
    await expect(page.getByRole('main')).not.toContainText(/\b10\.42\./);
  });
});

test('O6 the roles search filters the list', issue(794), async ({ page }) => {
  await page.goto('/admin/rbac/roles');
  await page.getByRole('searchbox', { name: 'Search roles' }).fill('mentor');
  await expect(page).toHaveURL(/[?&]search=mentor/);
  await expect(page.getByRole('link', { name: 'Mentor', exact: true })).toBeVisible();
  await expect(page.getByRole('link', { name: 'Instructor', exact: true })).toHaveCount(0);
});

test.describe('O7 course editor', () => {
  test('the editor opens', issue(794), async ({ app, page }) => {
    await app.expectPageAt('/courses/docker/edit');
    await expect(page.getByRole('heading', { level: 1, name: 'Docker Essentials' })).toBeVisible();
  });

  test('course analytics opens from the teaching hub', issue(794), async ({ app, page }) => {
    await page.goto('/teach/analytics');
    await page.getByRole('link', { name: 'Docker Essentials' }).first().click();
    await expect(page).toHaveURL(/\/courses\/docker\/edit\/analytics$/);
    await expect(app.notFound).toBeHidden();
    await expect(app.crash).toBeHidden();
  });

  test('course settings open', stillOpen(794, 'course settings crash'), async ({ app }) => {
    await app.expectPageAt('/courses/docker/edit/settings');
  });
});

test.describe('O8 course sections need no silent redirect', () => {
  for (const tab of ENROLMENT_TABS) {
    test(`/courses/docker/${tab} stays put`, issue(794), async ({ app, page }) => {
      await app.expectPageAt(`/courses/docker/${tab}`);
      await expect(page).toHaveURL(new RegExp(`/courses/docker/${tab}$`));
    });
  }

  test('the catalog offers a wishlist on course cards', issue(794), async ({ page }) => {
    await page.goto('/courses');
    await expect(page.getByRole('button', { name: /wishlist/i }).first()).toBeVisible();
  });
});

test.describe('O9 switched-off features say which feature', () => {
  for (const feature of GATED_FEATURES) {
    test(`/${feature} opens or names the feature`, issue(794), async ({ page }) => {
      await page.goto(`/${feature}`);
      await expect(page).toHaveURL(new RegExp(`/${feature}|feature=${feature.replace('-', '_')}`));
    });
  }

  for (const path of ['/groups/projects', '/org/settings/content-approval', '/org/settings/labs']) {
    test(`${path} opens for the organization's managers`, issue(794), async ({ app }) => {
      await app.expectPageAt(path);
    });
  }
});

test.describe('O10 organization setup and settings', () => {
  test('setting up again says it is already set up', issue(794), async ({ page }) => {
    await page.goto('/org/setup');
    await expect(page.getByRole('heading', { level: 1, name: /already set up/i })).toBeVisible();
  });

  for (const path of ['/org/settings/content-approval', '/org/settings/labs', '/org/settings/jobs']) {
    test(`${path} has one page heading`, issue(794), async ({ page }) => {
      await page.goto(path);
      await expect(page.getByRole('heading', { level: 1 })).toHaveCount(1);
    });
  }

  test('a job payload hides who an email went to', issue(794), async ({ page }) => {
    await page.goto('/org/settings/jobs');
    const job = page.getByRole('link', { name: /^email\./ }).first();
    test.skip((await job.count()) === 0, 'No email jobs to open');
    await job.click();
    await expect(page.getByRole('main')).toContainText('Payload');
    await expect(page.getByRole('main')).not.toContainText(/"to(_name)?":\s*"(?!\[redacted\])/);
  });

  test('the settings menu links to members and invites', stillOpen(794, 'members and invites missing from settings menu'), async ({ page }) => {
    await page.goto('/org/settings');
    const menu = page.getByRole('navigation', { name: 'Settings sections' });
    await expect(menu.getByRole('link', { name: /members/i })).toBeVisible();
    await expect(menu.getByRole('link', { name: /invit/i })).toBeVisible();
  });
});

test.describe('O11 page titles name the page', () => {
  for (const path of NAMED_ADMIN_PAGES) {
    test(`${path}`, issue(794), async ({ app, page }) => {
      await page.goto(path);
      await app.expectSpecificTitle();
    });
  }
});

test.describe('O12 lists and tools', () => {
  test('mentor questions name the student, course and mentor', issue(794), async ({ page }) => {
    await page.goto('/tickets?kind=mentorship');
    await expect(page.getByRole('main')).not.toContainText(/\b[0-9a-f]{8}…/);
  });

  test('the planning matrix has four different quadrants', issue(794), async ({ page }) => {
    await page.goto('/gitlab/planning');
    const quadrants = page.getByRole('region', { name: 'Eisenhower matrix' }).getByRole('heading', { level: 3 });
    await expect(quadrants).toHaveCount(4);
    expect(new Set(await quadrants.allTextContents()).size).toBe(4);
  });

  test('the assessments search filters the list', issue(794), async ({ page }) => {
    await page.goto('/assessments');
    await page.getByRole('searchbox', { name: 'Search assessments by title' }).fill('docker');
    await expect(page).toHaveURL(/[?&]search=docker/);
  });

  test('every lab category offered has labs', details({ tag: '@slow' }, issue(794)), async ({ page }) => {
    await page.goto('/labs/catalog');
    const filters = page.getByRole('group', { name: 'Catalog filters' });
    await filters.getByRole('combobox', { name: 'Category' }).click();
    const categories = (await page.getByRole('option').allTextContents()).filter((c) => !/all categories/i.test(c));
    await page.keyboard.press('Escape');
    for (const category of categories) {
      await filters.getByRole('combobox', { name: 'Category' }).click();
      await page.getByRole('option', { name: category, exact: true }).click();
      await expect(filters, `${category} has labs`).not.toContainText(/\b0 labs\b/);
    }
  });

  test('the question bank opens', stillOpen(794, 'question bank crash'), async ({ app }) => {
    await app.expectPageAt('/question-bank');
  });

  test('the lab usage breadcrumb leads somewhere', stillOpen(794, 'admin labs breadcrumb 404'), async ({ app, page }) => {
    await page.goto('/admin/labs/usage');
    await page.getByRole('navigation', { name: 'Breadcrumb' }).getByRole('link', { name: 'Labs' }).click();
    await expect(app.notFound).toBeHidden();
  });
});
