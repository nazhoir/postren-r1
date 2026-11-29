import { defineConfig, devices } from '@playwright/test';

// Prerequisites (no webServer is started here): a running templ app with
// tests/fixtures/seed.sql + seed_tenant_b.sql applied. See tests/e2e/README.md.
const baseURL = process.env.E2E_BASE_URL ?? 'http://127.0.0.1:8090';

export default defineConfig({
  testDir: './tests/e2e',
  fullyParallel: true,
  retries: 1,
  workers: 2,
  reporter: 'list',
  use: {
    baseURL,
    trace: 'on-first-retry',
  },
  projects: [
    { name: 'chromium', use: { ...devices['Desktop Chrome'] } },
    { name: 'firefox', use: { ...devices['Desktop Firefox'] } },
    // WebKit on Windows/Linux is Playwright's engine, not Safari itself;
    // real Safari iOS/macOS remains a manual UAT item (uat-plan.md §3).
    { name: 'webkit', use: { ...devices['Desktop Safari'] } },
    // channel 'msedge' uses system-installed Edge, which Playwright does not ship.
    { name: 'msedge', use: { ...devices['Desktop Edge'], channel: 'msedge' } },
  ],
  // webServer intentionally omitted: point E2E_BASE_URL at an already-running app.
});
