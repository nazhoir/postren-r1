import { expect, test } from '@playwright/test';
import { env, login } from './helpers';

test('UAT-STF-01: klaim akun memaksa ganti password pada login pertama', async ({ page }) => {
  const code = env('E2E_CLAIM_CODE');
  const nik = env('E2E_CLAIM_NIK');
  const birthDate = env('E2E_CLAIM_BIRTH_DATE');
  const newPassword = env('E2E_NEW_PASSWORD');

  await page.goto('/login');
  await expect(page.getByTestId('privacy-notice')).toBeVisible();
  await page.getByTestId('claim-tab').click();
  await page.getByTestId('claim-activation-code').fill(code);
  await page.getByTestId('claim-nik').fill(nik);
  await page.getByTestId('claim-birth-date').fill(birthDate);
  await page.getByTestId('claim-turnstile').click();
  await page.getByTestId('claim-submit').click();

  await expect(page.getByTestId('password-change-form')).toBeVisible();
  await page.getByTestId('password-change-new').fill(newPassword);
  await page.getByTestId('password-change-confirm').fill(newPassword);
  await page.getByTestId('password-change-submit').click();
  await expect(page.getByTestId('dashboard')).toBeVisible();
});

test('SCR-01: login memakai NIY', async ({ page }) => {
  await login(page);
  await expect(page.getByTestId('dashboard')).toBeVisible();

  const metrics = page.getByTestId('dashboard-metric');
  if ((await metrics.count()) === 0) {
    await expect(page.getByTestId('dashboard-empty')).toBeVisible();
  } else {
    await expect(metrics.first()).toBeVisible();
  }
});
