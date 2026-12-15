import { defineConfig, devices } from '@playwright/test';
import { env } from './src/env';
import type { Options } from './src/fixtures';

const isCI = !!process.env.CI;

const roleProject = (name: string, testDir: string, role: Options['role']) => ({
  name,
  testDir,
  dependencies: role === 'visitor' ? [] : ['setup'],
  use: { ...devices['Desktop Chrome'], role },
});

export default defineConfig<Options>({
  testDir: './tests',
  fullyParallel: true,
  forbidOnly: isCI,
  retries: isCI ? 2 : 0,
  failOnFlakyTests: isCI,
  reporter: isCI ? [['blob'], ['github']] : [['list'], ['html', { open: 'never' }]],
  grepInvert: env.allowWrites ? undefined : /@writes/,

  expect: { timeout: 10_000 },

  use: {
    baseURL: env.baseURL,
    locale: 'en-IN',
    timezoneId: 'Asia/Kolkata',
    trace: 'on-first-retry',
    screenshot: 'only-on-failure',
    permissions: ['camera', 'microphone'],
    launchOptions: { args: ['--use-fake-device-for-media-stream', '--use-fake-ui-for-media-stream'] },
  },

  projects: [
    { name: 'setup', testMatch: /auth\.setup\.ts/ },
    roleProject('visitor', './tests/visitor', 'visitor'),
    roleProject('learner', './tests/learner', 'learner'),
    roleProject('staff', './tests/staff', 'staff'),
    roleProject('org-owner', './tests/org', 'owner'),
    roleProject('org-admin', './tests/org', 'admin'),
    roleProject('instructor', './tests/instructor', 'instructor'),
    roleProject('mentor', './tests/mentor', 'mentor'),
    { name: 'mcp', testDir: './tests/mcp' },
  ],
});
