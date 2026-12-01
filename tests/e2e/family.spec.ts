import { expect, test } from '@playwright/test';
import { login } from './helpers';

// R1 TASK-047: family relation flags must be settable from the live web UI.
test('UAT-STF-02b: relasi wali dengan flag darurat dan penanggung biaya', async ({ page }) => {
  await login(page);
  await page.goto('/students');
  await expect(page.getByTestId('guardian-link-create')).toBeVisible();

  await page.getByTestId('guardian-link-guardian').fill('01a22499-f822-7022-a24d-58636e79848f');
  await page.getByTestId('guardian-link-student').fill('01a22499-f80a-700a-8ad5-e0ebf6010c17');
  await page.getByTestId('guardian-link-relationship').fill('guardian');
  await page.getByTestId('guardian-link-create').locator('input[name="emergency_contact"]').check();
  await page.getByTestId('guardian-link-create').locator('input[name="cost_bearer"]').check();
  await page.getByTestId('guardian-link-submit').click();

  await expect(page.getByTestId('student-saved')).toBeVisible();
});
