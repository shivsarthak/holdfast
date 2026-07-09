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

// Admin user-management happy path. These run after bootstrap has created the
// Admin (above), against the same shared backend, in declaration order: an Admin
// signs in and creates a User through the UI, that User is proven to be locked
// out of the admin surface, and finally the Admin deletes them.
const MEMBER = 'member';
const MEMBER_PASSWORD = 'a-perfectly-fine-password';

async function signIn(page: import('@playwright/test').Page, username: string, password: string) {
	await page.goto('/login');
	await page.getByLabel('Username').fill(username);
	await page.getByLabel('Password').fill(password);
	await page.getByRole('button', { name: 'Sign in' }).click();
	await expect(page).toHaveURL(/\/$/);
}

test('admin creates a user through the UI', async ({ page }) => {
	await signIn(page, ADMIN, PASSWORD);

	await page.goto('/admin');
	await expect(page.getByRole('button', { name: 'Add user' })).toBeVisible();

	// The install starts with exactly the Admin, so the new User is not there yet.
	await expect(page.getByRole('row', { name: new RegExp(MEMBER) })).toHaveCount(0);

	await page.getByRole('button', { name: 'Add user' }).click();
	const dialog = page.getByRole('dialog');
	await dialog.getByLabel('Username').fill(MEMBER);
	await dialog.getByLabel('Password').fill(MEMBER_PASSWORD);
	await dialog.getByRole('button', { name: 'Create user' }).click();

	// The new User appears in the table and the row-count reflects two accounts.
	await expect(page.getByRole('row', { name: new RegExp(MEMBER) })).toBeVisible();
	await expect(page.getByText('2 users')).toBeVisible();
});

test('user management is hidden from non-admins', async ({ page }) => {
	// The User created above can sign in — proving the account really exists.
	await signIn(page, MEMBER, MEMBER_PASSWORD);

	// The shell never offers the admin nav item to a plain User.
	await expect(page.getByRole('link', { name: 'Users' })).toHaveCount(0);

	// And visiting the route directly bounces them back to their library.
	await page.goto('/admin');
	await expect(page).toHaveURL(/\/$/);
});

test('admin deletes a user from the list', async ({ page }) => {
	await signIn(page, ADMIN, PASSWORD);

	await page.goto('/admin');
	await expect(page.getByRole('row', { name: new RegExp(MEMBER) })).toBeVisible();

	// Open the row's action menu, choose delete, and confirm the alert dialog.
	await page.getByRole('button', { name: `Actions for ${MEMBER}` }).click();
	await page.getByRole('menuitem', { name: 'Delete user' }).click();
	await page.getByRole('button', { name: 'Remove user' }).click();

	// The User is gone and only the Admin remains.
	await expect(page.getByRole('row', { name: new RegExp(MEMBER) })).toHaveCount(0);
	await expect(page.getByText('1 user', { exact: true })).toBeVisible();

	// The confirm dialog closes cleanly — no orphaned overlay left blocking the UI.
	await expect(page.getByRole('alertdialog')).toHaveCount(0);
	await expect(page.getByText('Remove user')).toHaveCount(0);
});
