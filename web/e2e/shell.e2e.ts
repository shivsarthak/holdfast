import { expect, test } from '@playwright/test';

// These run against the statically built SPA with no backend, so /api/session
// yields no session and the app behaves as a signed-out visitor. They exercise
// the shell, routing, and auth surfaces — the foundation every later frontend
// slice builds on.

test('login page renders the sign-in form', async ({ page }) => {
	await page.goto('/login');
	await expect(page.getByText('Welcome back')).toBeVisible();
	await expect(page.getByLabel('Username')).toBeVisible();
	await expect(page.getByLabel('Password')).toBeVisible();
	await expect(page.getByRole('button', { name: 'Sign in' })).toBeVisible();
});

test('unauthenticated visitors are redirected to login', async ({ page }) => {
	await page.goto('/');
	await expect(page).toHaveURL(/\/login/);
	await expect(page.getByRole('button', { name: 'Sign in' })).toBeVisible();
});

test('first-run setup page renders the bootstrap form', async ({ page }) => {
	await page.goto('/setup');
	await expect(page.getByText('Set up Holdfast')).toBeVisible();
	await expect(page.getByLabel('Admin username')).toBeVisible();
	await expect(page.getByLabel('Confirm password')).toBeVisible();
	await expect(page.getByRole('button', { name: 'Create admin account' })).toBeVisible();
});

test('invalid credentials surface an error', async ({ page }) => {
	await page.goto('/login');
	await page.getByLabel('Username').fill('nobody');
	await page.getByLabel('Password').fill('wrong-password');
	await page.getByRole('button', { name: 'Sign in' }).click();
	// With no backend, /api/login is not JSON — the client reports a generic error
	// rather than crashing, proving error handling works end to end.
	await expect(page.getByText(/went wrong|Invalid username or password/)).toBeVisible();
});

test('styleguide renders the design system reference', async ({ page }) => {
	await page.goto('/styleguide');
	await expect(page.getByRole('heading', { name: 'Holdfast design system' })).toBeVisible();
	await expect(page.getByRole('button', { name: 'Toggle theme' })).toBeVisible();
});
