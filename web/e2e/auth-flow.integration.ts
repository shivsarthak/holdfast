import { expect, test } from '@playwright/test';

// Full-stack auth happy path against a real Go backend (see
// playwright.integration.config.ts). One serial spec so the single shared
// backend moves through its lifecycle: fresh install → bootstrap → app →
// logout → login → logout. The backend starts with an empty data dir, so the
// very first visit finds an open bootstrap.

const ADMIN = 'admin';
const PASSWORD = 'correct horse battery staple';

test('bootstrap → login → logout', async ({ page }) => {
	// A fresh install has no Admin: the root route sends the visitor to bootstrap.
	await page.goto('/');
	await expect(page).toHaveURL(/\/setup/);
	await expect(page.getByText('Set up Cloud')).toBeVisible();

	// Create the initial Admin.
	await page.getByLabel('Admin username').fill(ADMIN);
	await page.getByLabel('Password', { exact: true }).fill(PASSWORD);
	await page.getByLabel('Confirm password').fill(PASSWORD);
	await page.getByRole('button', { name: 'Create admin account' }).click();

	// Bootstrap signs the new Admin in and routes into the app shell.
	await expect(page).toHaveURL(/\/$/);
	await expect(page.getByText(`Welcome back, ${ADMIN}`)).toBeVisible();

	// Bootstrap has disappeared: with an Admin now present, /setup bounces to login.
	await page.goto('/setup');
	await expect(page).toHaveURL(/\/login/);

	// Sign back in and land in the app.
	await page.getByLabel('Username').fill(ADMIN);
	await page.getByLabel('Password').fill(PASSWORD);
	await page.getByRole('button', { name: 'Sign in' }).click();
	await expect(page).toHaveURL(/\/$/);
	await expect(page.getByText(`Welcome back, ${ADMIN}`)).toBeVisible();

	// Log out from the account menu — back to login, authenticated UI cleared.
	await page.getByRole('button', { name: 'Account menu' }).click();
	await page.getByRole('menuitem', { name: 'Sign out' }).click();
	await expect(page).toHaveURL(/\/login/);
	await expect(page.getByRole('button', { name: 'Sign in' })).toBeVisible();

	// The guard now holds: hitting an app route while signed out returns to login.
	await page.goto('/trash');
	await expect(page).toHaveURL(/\/login/);
});

test('invalid credentials show a clear error', async ({ page }) => {
	await page.goto('/login');
	await page.getByLabel('Username').fill(ADMIN);
	await page.getByLabel('Password').fill('wrong-password');
	await page.getByRole('button', { name: 'Sign in' }).click();
	await expect(page.getByText('Invalid username or password.')).toBeVisible();
	await expect(page).toHaveURL(/\/login/);
});
