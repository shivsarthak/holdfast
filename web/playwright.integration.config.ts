import { defineConfig, devices } from '@playwright/test';

// Full-stack auth E2E: the SPA runs against a REAL Go backend so bootstrap →
// login → logout exercise cookies, sessions, and route guards end to end. Two
// web servers are started: the Go binary (fresh temp data dir, so bootstrap is
// open) and `vite preview` proxying /api to it. Requires `go` on PATH.
//
// Run separately from the fast, backend-less suite: `pnpm test:e2e:integration`.

const BACKEND_PORT = 8091;
const PREVIEW_PORT = 4183;
const DATA_DIR = 'web/.e2e-data'; // relative to the repo root (backend cwd)

export default defineConfig({
	testDir: 'e2e',
	testMatch: '**/*.integration.{ts,js}',
	fullyParallel: false,
	workers: 1,
	forbidOnly: !!process.env.CI,
	retries: process.env.CI ? 1 : 0,
	reporter: process.env.CI ? [['github'], ['list']] : 'list',
	use: {
		baseURL: `http://localhost:${PREVIEW_PORT}`,
		trace: 'on-first-retry'
	},
	projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
	webServer: [
		{
			// Wipe the data dir first so every run starts on a fresh install with an
			// open bootstrap and exactly one Admin to create.
			command: `rm -rf ${DATA_DIR} && go run ./cmd/holdfast`,
			cwd: '..',
			env: { HOLDFAST_PORT: String(BACKEND_PORT), HOLDFAST_DATA_DIR: DATA_DIR },
			url: `http://localhost:${BACKEND_PORT}/healthz`,
			reuseExistingServer: false,
			timeout: 120_000
		},
		{
			command: `npm run build && npm run preview -- --port ${PREVIEW_PORT}`,
			env: { HOLDFAST_BACKEND_ORIGIN: `http://localhost:${BACKEND_PORT}` },
			port: PREVIEW_PORT,
			reuseExistingServer: false,
			timeout: 120_000
		}
	]
});
