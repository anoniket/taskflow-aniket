import { defineConfig, devices } from '@playwright/test';

/**
 * Playwright configuration for TaskFlow E2E tests.
 *
 * Runs against the live docker compose stack at http://localhost:3000.
 * Single worker, serial execution, zero retries — tests should be deterministic.
 */
export default defineConfig({
  testDir: './tests',

  // Serial execution — one test at a time, one browser instance
  fullyParallel: false,
  workers: 1,

  // No retries. Flaky tests should be fixed, not retried.
  retries: 0,

  // Fail the build if test.only is accidentally left in committed code
  forbidOnly: !!process.env.CI,

  // Reasonable timeouts for local Docker
  timeout: 30 * 1000,
  expect: {
    timeout: 5 * 1000,
  },

  reporter: [
    ['html', { open: 'never' }],
    ['list'],
  ],

  use: {
    baseURL: 'http://localhost:3000',

    // Reasonable action and navigation timeouts
    actionTimeout: 5 * 1000,
    navigationTimeout: 10 * 1000,

    // Record trace on first retry (which is never, since retries=0) —
    // effectively always record on failure
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
    video: 'retain-on-failure',
  },

  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },
  ],
});
