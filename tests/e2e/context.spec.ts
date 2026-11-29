import { expect, test } from '@playwright/test';
import { TENANT_B_NAME } from './fixtures';
import { env, login } from './helpers';

test('UAT-ADM-01: switcher konteks tidak menawarkan tenant lain', async ({ page }) => {
  await login(page);
  const switcher = page.getByTestId('team-switcher');
  await expect(switcher).toBeVisible();
  await switcher.click();

  const options = page.getByTestId('team-switcher-option');
  if ((await options.count()) === 0) {
    await expect(page.getByTestId('team-switcher-empty')).toBeVisible();
    return;
  }
  await expect(page.getByText(TENANT_B_NAME)).toHaveCount(0);
  await options.first().click();
  await expect(page.getByTestId('context-label')).not.toBeEmpty();
});

test('UAT-ADM-02: buat lembaga, jabatan, dan tahun ajaran aktif tunggal', async ({ page }) => {
  const institutionName = env('E2E_INSTITUTION_NAME');
  const positionName = env('E2E_POSITION_NAME');
  const yearName = env('E2E_ACADEMIC_YEAR_NAME');

  await login(page);
  await page.goto('/institutions');
  await expect(page.getByTestId('institution-list')).toBeVisible();
  await page.getByTestId('institution-create').click();
  await page.getByTestId('institution-name').fill(institutionName);
  await page.getByTestId('institution-submit').click();
  await expect(page.getByTestId('institution-saved')).toBeVisible();

  await page.goto('/staff');
  await expect(page.getByTestId('position-list')).toBeVisible();
  await page.getByTestId('position-create').click();
  await page.getByTestId('position-name').fill(positionName);
  await page.getByTestId('position-submit').click();
  await expect(page.getByTestId('position-saved')).toBeVisible();

  await page.goto('/institutions');
  await page.getByTestId('academic-year-create').click();
  await page.getByTestId('academic-year-name').fill(yearName);
  await page.getByTestId('academic-year-active').check();
  await page.getByTestId('academic-year-submit').click();
  await expect(page.getByTestId('academic-year-list')).toBeVisible();
  expect(await page.getByTestId('academic-year-active-row').count()).toBeLessThanOrEqual(1);
});
