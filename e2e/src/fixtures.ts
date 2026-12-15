import { existsSync } from 'node:fs';
import { expect } from '@playwright/test';
import { authFile, type Role } from './env';
import { test as base } from './expected-failures';
import { AppShell } from './pages/app-shell';
import { CoursePage } from './pages/course-page';
import { LessonPage } from './pages/lesson-page';
import { LoginPage } from './pages/login-page';
import { ProfileEditPage } from './pages/profile-edit-page';

export interface Options {
  role: Role;
  dismissRecapDialog: boolean;
}

interface Pages {
  app: AppShell;
  login: LoginPage;
  course: (slug: string) => CoursePage;
  lesson: LessonPage;
  profile: ProfileEditPage;
}

export const test = base.extend<Options & Pages>({
  role: ['visitor', { option: true }],
  dismissRecapDialog: [true, { option: true }],

  storageState: async ({ role }, use) => {
    if (role === 'visitor') return use(undefined);
    const file = authFile(role);
    test.skip(!existsSync(file), `No signed-in state for "${role}". Set its E2E_${role.toUpperCase()}_* variables.`);
    await use(file);
  },

  page: async ({ page, dismissRecapDialog }, use) => {
    if (dismissRecapDialog) {
      await page.addLocatorHandler(page.getByRole('dialog', { name: /email recaps?/i }), async (dialog) => {
        await dialog.getByRole('button', { name: /not now/i }).click();
      });
    }
    await use(page);
  },

  app: async ({ page }, use) => use(new AppShell(page)),
  login: async ({ page }, use) => use(new LoginPage(page)),
  course: async ({ page }, use) => use((slug: string) => new CoursePage(page, slug)),
  lesson: async ({ page }, use) => use(new LessonPage(page)),
  profile: async ({ page }, use) => use(new ProfileEditPage(page)),
});

export { expect };
