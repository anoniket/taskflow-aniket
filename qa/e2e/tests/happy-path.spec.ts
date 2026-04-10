import { expect, test } from '@playwright/test';

/**
 * TaskFlow happy-path end-to-end test.
 *
 * Walks the full user journey: log in with seeded credentials, create a project,
 * add a task, change its status to done, and log out. Uses accessible selectors
 * (getByRole, getByLabel, getByText) instead of CSS classes or data-testid so
 * the test is resilient to styling changes and doubles as accessibility coverage.
 *
 * Runs against the live stack started by `docker compose up -d`. Base URL is
 * configured in playwright.config.ts as http://localhost:3000.
 *
 * Test data uses Date.now() suffixes so reruns don't collide with previous runs.
 */

test('user can log in, create a project, add a task, and mark it done', async ({ page }) => {
  const runId = Date.now();
  const projectName = `E2E Test Project ${runId}`;
  const taskTitle = `E2E Test Task ${runId}`;

  // ---- Step 1: Land on login page ----
  await page.goto('/');
  await expect(page).toHaveURL(/\/login/);
  await expect(page.getByRole('heading', { name: /welcome back/i })).toBeVisible();

  // ---- Step 2: Log in with the seeded credentials ----
  await page.getByLabel(/email/i).fill('test@example.com');
  await page.getByLabel(/password/i).fill('password123');
  await page.getByRole('button', { name: /^log in$/i }).click();

  // ---- Step 3: Projects list loads, seeded project visible ----
  await expect(page).toHaveURL(/\/projects$/);
  await expect(page.getByRole('heading', { name: /^projects$/i })).toBeVisible();
  await expect(page.getByText('Website Redesign')).toBeVisible();

  // ---- Step 4: Create a new project via the modal ----
  await page.getByRole('button', { name: /new project/i }).click();
  const projectDialog = page.getByRole('dialog');
  await expect(projectDialog).toBeVisible();

  await projectDialog.getByLabel(/name/i).fill(projectName);
  await projectDialog.getByLabel(/description/i).fill('Created by Playwright happy-path');
  await projectDialog.getByRole('button', { name: /create project/i }).click();

  // Dialog closes and the new project card appears
  await expect(projectDialog).not.toBeVisible();
  await expect(page.getByText(projectName)).toBeVisible();

  // ---- Step 5: Click into the new project ----
  await page.getByText(projectName).click();
  await expect(page).toHaveURL(/\/projects\/[0-9a-f-]+$/);
  await expect(page.getByRole('heading', { name: projectName })).toBeVisible();

  // Empty state is visible because no tasks yet
  await expect(page.getByText(/no tasks yet/i)).toBeVisible();

  // ---- Step 6: Create a task via the New task dialog ----
  // Use the first "New task" button (there's one in the header, one in the empty state)
  await page.getByRole('button', { name: /new task/i }).first().click();
  const taskDialog = page.getByRole('dialog');
  await expect(taskDialog).toBeVisible();

  await taskDialog.getByLabel(/title/i).fill(taskTitle);
  await taskDialog.getByRole('button', { name: /create task/i }).click();

  // Dialog closes and the task appears in the list
  await expect(taskDialog).not.toBeVisible();
  await expect(page.getByText(taskTitle)).toBeVisible();

  // ---- Step 7: Change the task status to Done via the inline Select ----
  // Scope to the task row containing our task title
  const taskRow = page.locator('[class*="card"]', { hasText: taskTitle }).first();
  await expect(taskRow).toBeVisible();

  // The inline status select is a combobox with current value "To do"
  const statusSelect = taskRow.getByRole('combobox');
  await expect(statusSelect).toContainText(/to do/i);
  await statusSelect.click();

  // Pick "Done" from the dropdown options
  await page.getByRole('option', { name: /^done$/i }).click();

  // Verify the select now shows "Done"
  await expect(statusSelect).toContainText(/done/i);

  // ---- Step 8: Log out via the user menu in the navbar ----
  // The user dropdown trigger is a button with the user's name and avatar initials
  await page.getByRole('button', { name: /test user|^t$/i }).first().click();
  await page.getByRole('menuitem', { name: /log out/i }).click();

  // ---- Step 9: Back on the login page ----
  await expect(page).toHaveURL(/\/login/);
  await expect(page.getByRole('heading', { name: /welcome back/i })).toBeVisible();
});
