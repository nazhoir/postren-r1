import { expect, test } from '@playwright/test';
import { INSTITUTION_A, INSTITUTION_B } from './fixtures';
import { login } from './helpers';

// SCR-03: at 375 px the table becomes cards; both renderings are accepted.
test('UAT-STF-02: daftar siswa dan relasi wali (SCR-03)', async ({ page }) => {
  await login(page);
  await page.goto('/siswa');
  await expect(page.getByTestId('student-list')).toBeVisible();

  for (const institutionId of [INSTITUTION_A, INSTITUTION_B]) {
    await page.getByTestId('student-institution-filter').selectOption(institutionId);
    // The filter hides non-matching rows; only visible rows are real results.
    const students = page.locator(
      '[data-testid="student-row"]:visible, [data-testid="student-card"]:visible',
    );
    if ((await students.count()) === 0) {
      await expect(page.getByTestId('student-empty')).toBeVisible();
      continue;
    }
    const student = students.first();
    await student.getByTestId('student-guardian').click();
    const relations = student.getByTestId('guardian-relation');
    if ((await relations.count()) === 0) {
      await expect(student.getByTestId('guardian-empty')).toBeVisible();
    } else {
      await expect(relations.first()).toBeVisible();
    }
  }
});
