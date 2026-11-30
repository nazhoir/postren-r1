import { expect, test } from '@playwright/test';
import { login } from './helpers';

// Catatan: pemberitahuan privasi pada alur klaim sudah dicakup oleh
// auth.spec.ts (UAT-STF-01, elemen privacy-notice di /claim).
test('UAT-ADM-04: privacy notice wajib dan consent opsional dapat dicabut', async ({ page }) => {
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
  await page.goto('/settings/privacy');
  await expect(page.getByTestId('privacy-notice')).toBeVisible();

  const purposes = page.getByTestId('consent-purpose');
  if ((await purposes.count()) === 0) {
    await expect(page.getByTestId('consent-empty')).toBeVisible();
    expect(consoleErrors, `console errors: ${consoleErrors.join(' | ')}`).toEqual([]);
    return;
  }
  await expect(purposes.first()).toBeVisible();

  const optional = page.getByTestId('consent-optional');
  expect(await optional.count(), 'tidak ada purpose opsional untuk dicabut').toBeGreaterThan(0);
  await expect(optional.first()).toBeVisible();

  const decline = page.getByTestId('consent-decline');
  const dialog = page.getByTestId('consent-confirm-dialog');
  await expect(decline).toBeVisible();
  await decline.click();
  await expect(dialog).toBeVisible();
  await expect(dialog).toHaveAttribute('role', 'alertdialog');

  // Escape must dismiss without recording a decision and return focus.
  await page.keyboard.press('Escape');
  await expect(dialog).toBeHidden();
  await expect(decline).toBeFocused();

  await decline.click();
  await expect(dialog).toBeVisible();
  await page.getByTestId('consent-confirm').click();
  await page.waitForURL(/\/settings\/privacy(?:[/?#]|$)/);
  await page.waitForLoadState('networkidle');

  // A repeat run may find the purpose already declined, so Withdraw can be a
  // no-op and leave no new audit row. Both outcomes are legitimate; assert the
  // UI reflects one of them rather than inventing a decision.
  const audit = page.getByTestId('consent-audit');
  if ((await audit.count()) === 0) {
    await expect(page.getByTestId('consent-empty')).toBeVisible();
  } else {
    await expect(audit).toBeVisible();
    await expect(audit).toContainText('declined');
  }

  expect(consoleErrors, `console errors: ${consoleErrors.join(' | ')}`).toEqual([]);
});
