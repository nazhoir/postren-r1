import { expect, test } from '@playwright/test';
import { login } from './helpers';

test('UAT-ADM-04: privacy notice wajib dan consent opsional dapat dicabut', async ({ page }) => {
  await login(page);
  await page.goto('/settings/privacy');
  await expect(page.getByTestId('privacy-notice')).toBeVisible();

  if ((await page.getByTestId('consent-purpose').count()) === 0) {
    await expect(page.getByTestId('consent-empty')).toBeVisible();
    return;
  }
  const optional = page.getByTestId('consent-optional').first();
  await optional.getByTestId('consent-decline').click();
  await expect(page.getByTestId('consent-confirm-dialog')).toBeVisible();
  await page.getByTestId('consent-confirm').click();
  await expect(page.getByTestId('consent-audit')).toBeVisible();
});
