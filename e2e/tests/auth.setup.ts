import { statSync } from 'node:fs';
import { test as setup } from '@playwright/test';
import { SIGNED_IN_ROLES, authFile, env } from '../src/env';
import { need } from '../src/need';
import { LoginPage } from '../src/pages/login-page';

const REUSE_FOR_MS = 12 * 60 * 60 * 1000;

const isFresh = (file: string): boolean => {
  try {
    return Date.now() - statSync(file).mtimeMs < REUSE_FOR_MS;
  } catch {
    return false;
  }
};

for (const role of SIGNED_IN_ROLES) {
  setup(`sign in as ${role}`, async ({ page }) => {
    const credentials = need(env.credentials(role), `E2E_${role.toUpperCase()}_EMAIL / _PASSWORD not set`);
    setup.skip(isFresh(authFile(role)), 'Saved session is still fresh');
    setup.setTimeout(120_000);

    const login = new LoginPage(page);
    await login.goto();
    await login.signIn(credentials);
    await page.context().storageState({ path: authFile(role) });
  });
}
