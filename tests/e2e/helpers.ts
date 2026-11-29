import { expect, test, type Page } from '@playwright/test';

// Credentials come from the operator; no pilot NIK/password is stored in the repo.
export function env(name: string): string {
  const value = process.env[name];
  if (!value) test.skip(true, `${name} belum diset — lihat tests/e2e/README.md`);
  return value ?? '';
}

export async function login(page: Page): Promise<void> {
  await page.goto('/login');
  await page.getByTestId('login-niy').fill(env('E2E_NIY'));
  await page.getByTestId('login-password').fill(env('E2E_PASSWORD'));
  await page.getByTestId('login-submit').click();
  await expect(page.getByTestId('dashboard')).toBeVisible();
}
