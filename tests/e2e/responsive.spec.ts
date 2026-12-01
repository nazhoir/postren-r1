import { expect, test } from '@playwright/test';
import { login } from './helpers';

test.describe('R1 responsif 375 px dan zoom 200%', () => {
  test.use({ viewport: { width: 375, height: 812 } });

  test('halaman publik tidak memiliki overflow horizontal', async ({ page }) => {
    for (const path of ['/login', '/claim']) {
      await page.goto(path);
      await expect(page.locator('html')).toHaveAttribute('lang', 'id');
      const overflow = await page.evaluate(
        () => document.documentElement.scrollWidth - window.innerWidth,
      );
      expect(overflow, `overflow horizontal pada ${path}`).toBeLessThanOrEqual(0);
    }
  });

  test('tombol masuk memiliki target sentuh minimal 44 px', async ({ page }) => {
    await page.goto('/login');
    const box = await page.getByTestId('login-submit').boundingBox();
    expect(box).not.toBeNull();
    expect(box!.height).toBeGreaterThanOrEqual(44);
  });

  test('halaman terautentikasi tetap tanpa overflow pada 375 px dan zoom 200%', async ({ page }) => {
    await login(page);
    for (const path of ['/dashboard', '/students']) {
      await page.goto(path);
      const normal = await page.evaluate(
        () => document.documentElement.scrollWidth - window.innerWidth,
      );
      expect(normal, `overflow horizontal pada ${path}`).toBeLessThanOrEqual(0);

      await page.evaluate(() => {
        document.documentElement.style.zoom = '2';
      });
      const zoomed = await page.evaluate(
        () => document.documentElement.scrollWidth - window.innerWidth,
      );
      expect(zoomed, `overflow horizontal zoom 200% pada ${path}`).toBeLessThanOrEqual(0);
      await page.evaluate(() => {
        document.documentElement.style.zoom = '1';
      });
    }
  });
});
