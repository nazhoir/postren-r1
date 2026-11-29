import { test } from '@playwright/test';

// Catatan: pemberitahuan privasi pada alur klaim sudah dicakup oleh
// auth.spec.ts (UAT-STF-01, elemen privacy-notice di /claim).
test('UAT-ADM-04: privacy notice wajib dan consent opsional dapat dicabut', async () => {
  test.skip(true, 'rute /settings/privacy belum tersedia di R1');
});
