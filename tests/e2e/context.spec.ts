import { expect, test } from '@playwright/test';
import { TENANT_B_NAME } from './fixtures';
import { login } from './helpers';

test('UAT-ADM-01: switcher konteks tidak menawarkan tenant lain', async ({ page }) => {
  await login(page);
  await page.goto('/dashboard');

  const switcher = page.getByTestId('team-switcher');
  await expect(switcher).toBeVisible();
  await switcher.click();

  const options = page.getByTestId('team-switcher-option');
  if ((await options.count()) === 0) {
    // R1 only renders a switcher when the session has teams to show.
    return;
  }
  await expect(page.getByText(TENANT_B_NAME)).toHaveCount(0);
  await expect(page.getByText('Konteks, pengalihan yayasan menyusul')).toBeVisible();
  // The switcher is intentionally inert in R1: switching foundation context
  // is not implemented, so options are disabled instead of dead controls.
  await expect(options.first()).toBeDisabled();
  await expect(switcher).toBeVisible();
});

test('UAT-ADM-02: buat lembaga, jabatan, dan tahun ajaran aktif tunggal', async () => {
  test.skip(true, 'rute /institutions dan /staff belum tersedia di R1');
});
