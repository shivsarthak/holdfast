import { defineConfig, devices } from '@playwright/test';

const PORT = 4173;

// The harness builds the static SPA and serves it with `vite preview`. Tests run
// headless (Playwright's default) against the built bundle — no backend required,
// so the suite is CI-friendly out of the box. The API is proxied at a dead port so
// every /api call fails deterministically (a signed-out visitor) regardless of what
// happens to be listening on the default backend port. The full auth flow against a
// real backend lives in playwright.integration.config.ts.
export default defineConfig({
	testDir: 'e2e',
	testMatch: '**/*.e2e.{ts,js}',
	fullyParallel: true,
	forbidOnly: !!process.env.CI,
	retries: process.env.CI ? 2 : 0,
	reporter: process.env.CI ? [['github'], ['list']] : 'list',
	use: {
		baseURL: `http://localhost:${PORT}`,
		trace: 'on-first-retry'
	},
	projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
	webServer: {
		command: 'npm run build && npm run preview',
		env: { HOLDFAST_BACKEND_ORIGIN: 'http://127.0.0.1:9' },
		port: PORT,
		reuseExistingServer: !process.env.CI,
		timeout: 120_000
	}
});
