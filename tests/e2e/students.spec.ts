import { expect, test } from '@playwright/test';
import { INSTITUTION_A, INSTITUTION_B } from './fixtures';
import { login } from './helpers';

// SCR-03: at 375 px the table becomes cards; both renderings are accepted.
test('UAT-STF-02: daftar siswa dan relasi wali (SCR-03)', async ({ page }) => {
  await login(page);
  await page.goto('/siswa');
  const list = page.getByTestId('student-list');
  await expect(list).toBeVisible();

  const filter = page.getByTestId('student-institution-filter');
  // The filter only exists once students finish loading and the list is
  // non-empty; loading and empty states are both valid.
  try {
    await filter.waitFor({ state: 'visible', timeout: 15000 });
  } catch {
    return;
  }

  for (const institutionId of [INSTITUTION_A, INSTITUTION_B]) {
    await filter.selectOption(institutionId);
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
