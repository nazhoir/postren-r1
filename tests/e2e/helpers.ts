import { expect, test, type Page } from '@playwright/test';
import { createHmac } from 'node:crypto';

const BASE32_ALPHABET = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567';

function base32Decode(secret: string): Buffer {
  const clean = secret.toUpperCase().replace(/=+$/, '').replace(/\s+/g, '');
  let bits = '';
  for (const char of clean) {
    const value = BASE32_ALPHABET.indexOf(char);
    if (value < 0) continue;
    bits += value.toString(2).padStart(5, '0');
  }
  const bytes: number[] = [];
  for (let i = 0; i + 8 <= bits.length; i += 8) {
    bytes.push(parseInt(bits.slice(i, i + 8), 2));
  }
  return Buffer.from(bytes);
}

// RFC 6238 SHA-1, 6 digits, 30-second period — matches infra/security/totp.go.
export function totpCode(secret: string, now = Date.now()): string {
  const counter = Math.floor(now / 1000 / 30);
  const buffer = Buffer.alloc(8);
  buffer.writeBigUInt64BE(BigInt(counter));
  const digest = createHmac('sha1', base32Decode(secret)).update(buffer).digest();
  const offset = digest[digest.length - 1] & 0x0f;
  const code = (digest.readUInt32BE(offset) & 0x7fffffff) % 1000000;
  return code.toString().padStart(6, '0');
}

// Credentials come from the operator; no pilot NIK/password is stored in the repo.
export function env(name: string): string {
  const value = process.env[name];
  if (!value) test.skip(true, `${name} belum diset, lihat tests/e2e/README.md`);
  return value ?? '';
}

// A forced-change account lands on /change-password instead of /dashboard;
// callers assert the destination they actually need.
export async function login(page: Page): Promise<void> {
  await page.goto('/login');
  await page.getByTestId('login-niy').fill(env('E2E_NIY'));
  await page.getByTestId('login-password').fill(env('E2E_PASSWORD'));
  await page.getByTestId('login-submit').click();
  // WebKit may still be committing the form POST when this helper returns;
  // a following goto() would cancel it and leave the session unset.
  await expect(page).toHaveURL(/\/(?:dashboard|change-password)(?:[/?#]|$)/);
}
