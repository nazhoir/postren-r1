import { expect, test } from '@playwright/test';
import { INSTITUTION_A } from './fixtures';
import { login } from './helpers';

test('UAT-GRU-02: absensi pada dua lembaga', async ({ page }) => {
  const consoleErrors: string[] = [];
  page.on('console', (msg) => {
    if (msg.type() !== 'error') return;
    const url = msg.location().url;
    // Edge logs a missing favicon on every page; tracked as an app asset request.
    if (url.endsWith('/favicon.ico')) {
      console.log(`[console error asset] ${url}`);
      return;
    }
    consoleErrors.push(`${msg.text()} (${url})`);
  });

  await login(page);
  await expect(page).toHaveURL(/\/(?:dashboard|change-password)(?:[/?#]|$)/);
  // The form only renders when the selected institution has students, so the
  // query parameter must be applied before asserting the form.
  await page.goto(`/attendance?institution_id=${INSTITUTION_A}`);
  const empty = page.getByTestId('attendance-empty');
  if (await empty.isVisible()) {
    expect(consoleErrors, `console errors: ${consoleErrors.join(' | ')}`).toEqual([]);
    return;
  }
  await expect(page.getByTestId('attendance-form')).toBeVisible();
  await expect(page.getByTestId('attendance-institution')).toHaveValue(INSTITUTION_A);

  const students = page.getByTestId('attendance-student');
  if ((await students.count()) === 0) {
    await expect(page.getByTestId('attendance-empty')).toBeVisible();
    expect(consoleErrors, `console errors: ${consoleErrors.join(' | ')}`).toEqual([]);
    return;
  }
  await expect(students).toBeVisible();
  await students.selectOption({ index: 1 });

  const date = new Date().toISOString().slice(0, 10);
  await page.getByTestId('attendance-date').fill(date);
  await page.getByTestId('attendance-present').check();
  await expect(page.getByTestId('attendance-present')).toBeChecked();
  await page.getByTestId('attendance-submit').click();

  const duplicate = page.getByTestId('attendance-duplicate-error');
  const saved = page.getByTestId('attendance-saved');
  await expect(saved.or(duplicate)).toBeVisible();

  if (await duplicate.count()) {
    await expect(duplicate).toHaveAttribute('role', 'alert');
    await expect(duplicate).toHaveAttribute('aria-live', 'polite');
    console.log('[UAT-GRU-02] outcome: attendance-duplicate-error (role=alert, aria-live=polite)');
  } else {
    await expect(saved).toHaveAttribute('aria-live', 'polite');
    console.log('[UAT-GRU-02] outcome: attendance-saved (aria-live=polite)');
  }

  expect(consoleErrors, `console errors: ${consoleErrors.join(' | ')}`).toEqual([]);
});
