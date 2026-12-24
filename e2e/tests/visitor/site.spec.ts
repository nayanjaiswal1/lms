import { expect, test } from '../../src/fixtures';
import { issue, stillOpen } from '../../src/issues';

test.describe('V9 site basics', () => {
  test('the sitemap lists the catalog, sign-in and course pages', issue(794), async ({ request }) => {
    const xml = await (await request.get('/sitemap.xml')).text();
    for (const path of ['/courses', '/login', '/courses/engineering-playbook']) {
      expect(xml, `sitemap lists ${path}`).toMatch(new RegExp(`<loc>[^<]*${path}</loc>`));
    }
  });

  test('the logo is not read out as letters', issue(794), async ({ page }) => {
    await page.goto('/courses');
    const tree = await page.getByRole('banner').first().ariaSnapshot();
    expect(tree).not.toMatch(/\bJS\b[\s\S]*\bPY\b[\s\S]*\bGO\b[\s\S]*\bRS\b/);
  });

  for (const path of ['/courses', '/paths', '/paths/blind-75', '/login']) {
    test(`${path} has a title of its own`, issue(794), async ({ app, page }) => {
      await page.goto(path);
      await app.expectSpecificTitle();
    });
  }
});

test.describe('V10 legal pages state their commitments', () => {
  test('grievances have acknowledgement and resolution times', stillOpen(794, 'legal: grievance timelines'), async ({ page }) => {
    await page.goto('/legal/grievance');
    await expect(page.getByRole('main')).toContainText(/acknowledg\w* within/i);
    await expect(page.getByRole('main')).toContainText(/resol\w* within/i);
  });

  test('the terms name the governing law', stillOpen(794, 'legal: governing law'), async ({ page }) => {
    await page.goto('/legal/terms');
    await expect(page.getByRole('main')).toContainText(/governing law|governed by the laws/i);
  });

  test('the DPA gives a breach notification window', stillOpen(794, 'legal: DPA breach window'), async ({ page }) => {
    await page.goto('/legal/dpa');
    await expect(page.getByRole('main')).toContainText(/breach[\s\S]*within \d+ hours/i);
  });

  test('the security page offers safe harbour to researchers', stillOpen(794, 'legal: safe harbour'), async ({ page }) => {
    await page.goto('/legal/security');
    await expect(page.getByRole('main')).toContainText(/safe harbou?r|good[- ]faith/i);
  });
});
