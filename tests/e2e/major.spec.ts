import { expect, test } from '@playwright/test';
import { INSTITUTION_B } from './fixtures';
import { login } from './helpers';

// R1 AC-11-08-02 / TASK-017: academic structure UI must create a major and
// enroll a student without breaking the one-active-major-per-institution rule.
test('UAT-ADM-02b: jurusan dan pendaftaran siswa', async ({ page }) => {
  await login(page);
  await page.goto('/institutions');
  await expect(page.getByTestId('major-create')).toBeVisible();

  const name = `E2E Jurusan ${Date.now().toString(36)}`;
  await page.getByTestId('major-create').locator('select[name="institution_id"]').selectOption(INSTITUTION_B);
  await page.getByTestId('major-name').fill(name);
  await page.getByTestId('major-quota').fill('12');
  await page.getByTestId('major-submit').click();
  await expect(page.getByTestId('institution-saved')).toBeVisible();

  // Seed has a student and an active major in institution B. Re-running the
  // test is safe because an existing enrollment is treated as success.
  await page.getByTestId('major-enroll').locator('select[name="institution_id"]').selectOption(INSTITUTION_B);
  await page.getByTestId('major-enroll-student').fill('01a22499-f809-7009-89b0-bbc6d1dce7f2');
  await page.getByTestId('major-enroll-major').fill('01a22499-f82c-702c-acbf-cad5e0ebf601');
  await page.getByTestId('major-enroll-submit').click();
  await expect(page.getByTestId('institution-saved')).toBeVisible();
});
