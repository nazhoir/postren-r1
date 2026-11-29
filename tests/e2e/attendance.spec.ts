import { expect, test } from '@playwright/test';
import { INSTITUTION_A, INSTITUTION_B } from './fixtures';
import { env, login } from './helpers';

test('UAT-GRU-02: absensi pada dua lembaga', async ({ page }) => {
  const date = env('E2E_ATTENDANCE_DATE');
  await login(page);

  for (const institutionId of [INSTITUTION_A, INSTITUTION_B]) {
    await page.goto('/attendance');
    await expect(page.getByTestId('attendance-form')).toBeVisible();
    await page.getByTestId('attendance-institution').selectOption(institutionId);

    const students = page.getByTestId('attendance-student');
    if ((await students.count()) === 0) {
      await expect(page.getByTestId('attendance-empty')).toBeVisible();
      continue;
    }
    await page.getByTestId('attendance-date').fill(date);
    await page.getByTestId('attendance-present').first().check();
    await page.getByTestId('attendance-submit').click();
    // A second submission on the same day is legitimately rejected (AC: duplicate).
    await expect(
      page.getByTestId('attendance-saved').or(page.getByTestId('attendance-duplicate-error')),
    ).toBeVisible();
  }
});
