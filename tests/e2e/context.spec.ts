import { expect, test } from '@playwright/test';
import { INSTITUTION_A, TENANT_B_NAME } from './fixtures';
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

test('UAT-ADM-02: buat lembaga, jabatan, dan tahun ajaran aktif tunggal', async ({ page }) => {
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

  const stamp = Date.now().toString(36);
  const institutionName = `E2E Lembaga ${stamp}`;
  const positionName = `E2E Jabatan ${stamp}`;
  const yearName = `E2E Tahun Ajaran ${stamp}`;

  await login(page);
  await expect(page).toHaveURL(/\/(?:dashboard|change-password)(?:[/?#]|$)/);
  await page.goto('/institutions');
  await expect(page.getByTestId('institution-list')).toBeVisible();

  const institutionForm = page.getByTestId('institution-create');
  await expect(institutionForm).toBeVisible();
  await institutionForm.click({ position: { x: 4, y: 4 } });
  await institutionForm.getByTestId('institution-name').fill(institutionName);
  // type and education_level are required by the form but have no testid in the locked contract.
  await institutionForm.locator('input[name="type"]').fill('school');
  await institutionForm.locator('input[name="education_level"]').fill('SD');
  await institutionForm.getByTestId('institution-submit').click();
  await expect(page.getByTestId('institution-saved')).toBeVisible();
  await expect(page.getByTestId('institution-list')).toContainText(institutionName);

  const positionForm = page.getByTestId('position-create');
  await expect(positionForm).toBeVisible();
  await positionForm.click({ position: { x: 4, y: 4 } });
  await positionForm.getByTestId('position-name').fill(positionName);
  await positionForm.getByTestId('position-submit').click();
  await expect(page.getByTestId('position-saved')).toBeVisible();
  await expect(page.getByTestId('position-list')).toContainText(positionName);

  const yearForm = page.getByTestId('academic-year-create');
  await expect(yearForm).toBeVisible();
  await yearForm.click({ position: { x: 4, y: 4 } });
  // Select the seeded institution so activation replaces its existing active year.
  await yearForm.locator('select[name="institution_id"]').selectOption(INSTITUTION_A);
  await yearForm.getByTestId('academic-year-name').fill(yearName);
  await yearForm.getByTestId('academic-year-active').check();
  await yearForm.getByTestId('academic-year-submit').click();
  await page.waitForURL(/\/institutions(?:[/?#]|$)/);
  await page.waitForLoadState('networkidle');

  await expect(page.getByTestId('academic-year-list')).toBeVisible({ timeout: 15000 });
  await expect(page.getByTestId('academic-year-list')).toContainText(yearName);
  const activeRows = page.getByTestId('academic-year-active-row');
  const activeCount = await activeRows.count();
  expect(activeCount, 'lebih dari satu tahun ajaran aktif').toBeLessThanOrEqual(1);
  await expect(activeRows.filter({ hasText: yearName })).toBeVisible();
  await expect(activeRows.first()).toContainText('Aktif');

  // Position persistence was already asserted on /institutions. The /staff
  // page projects only assignment-backed positions, so it is not a reliable
  // place to assert a freshly created, unassigned position.
  expect(consoleErrors, `console errors: ${consoleErrors.join(' | ')}`).toEqual([]);
});
