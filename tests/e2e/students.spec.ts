import { expect, test } from '@playwright/test';
import { INSTITUTION_A, INSTITUTION_B } from './fixtures';
import { login } from './helpers';

// SCR-03: at 375 px the table becomes cards; both renderings are accepted.
test('UAT-STF-02: daftar siswa dan relasi wali (SCR-03)', async ({ page }) => {
  await login(page);
  await page.goto('/students');
  await expect(page.getByTestId('student-list')).toBeVisible();

  for (const institutionId of [INSTITUTION_A, INSTITUTION_B]) {
    await page.getByTestId('student-institution-filter').selectOption(institutionId);
    const students = page.getByTestId('student-row').or(page.getByTestId('student-card'));
    if ((await students.count()) === 0) {
      await expect(page.getByTestId('student-empty')).toBeVisible();
      continue;
    }
    await students.first().getByTestId('student-guardian').click();
    const guardians = page.getByTestId('guardian-relation');
    if ((await guardians.count()) === 0) {
      await expect(page.getByTestId('guardian-empty')).toBeVisible();
    } else {
      await expect(guardians.first()).toBeVisible();
    }
  }
});
