import { expect, test } from '@playwright/test';
import { env, totpCode } from './helpers';

// Uses a dedicated operator-provisioned account without MFA. Enrolling TOTP
// changes that account permanently, so it must not be reused by other specs.
test('MFA TOTP: pendaftaran dan verifikasi pada login berikutnya', async ({ page }) => {
  const niy = env('E2E_MFA_NIY');
  const password = env('E2E_MFA_PASSWORD');

  await page.goto('/login');
  await page.getByTestId('login-niy').fill(niy);
  await page.getByTestId('login-password').fill(password);
  await page.getByTestId('login-submit').click();
  await expect(page).toHaveURL(/\/(?:dashboard|change-password)(?:[/?#]|$)/);

  await page.goto('/settings/security');
  await expect(page.getByTestId('security-enroll')).toBeVisible();
  await page.getByTestId('security-enroll').click();
  const secret = (await page.getByTestId('security-secret').textContent())?.trim();
  expect(secret, 'TOTP secret must be shown once').toBeTruthy();

  await page.getByTestId('security-code').fill(totpCode(secret!));
  await page.getByTestId('security-confirm').click();
  await expect(page.getByTestId('security-message')).toContainText('MFA berhasil diaktifkan');

  await page.context().clearCookies();
  await page.goto('/login');
  await page.getByTestId('login-niy').fill(niy);
  await page.getByTestId('login-password').fill(password);
  await page.getByTestId('login-submit').click();
  await expect(page).toHaveURL(/\/mfa\/verify(?:[/?#]|$)/);
  await expect(page.getByTestId('mfa-totp-notice')).toBeVisible();

  await page.getByTestId('mfa-code').fill('000000');
  await page.getByTestId('mfa-submit').click();
  await expect(page.getByTestId('mfa-error')).toBeVisible();
  await expect(page).not.toHaveURL(/\/dashboard(?:[/?#]|$)/);

  await page.getByTestId('mfa-code').fill(totpCode(secret!));
  await page.getByTestId('mfa-submit').click();
  await expect(page).toHaveURL(/\/dashboard(?:[/?#]|$)/);
  await expect(page.getByTestId('dashboard')).toBeVisible();
});
