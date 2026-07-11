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
	await expect(page.getByText('Set up Holdfast')).toBeVisible();

	// Create the initial Admin.
	await page.getByLabel('Admin username').fill(ADMIN);
	await page.getByLabel('Password', { exact: true }).fill(PASSWORD);
	await page.getByLabel('Confirm password').fill(PASSWORD);
	await page.getByRole('button', { name: 'Create admin account' }).click();

	// Bootstrap signs the new Admin in and routes into the app shell. The
	// page-header actions row (New folder etc.) only renders for signed-in users.
	await expect(page).toHaveURL(/\/$/);
	await expect(
		page.getByTestId('page-actions').getByRole('button', { name: 'New folder' })
	).toBeVisible();

	// Bootstrap has disappeared: with an Admin now present, /setup bounces to login.
	await page.goto('/setup');
	await expect(page).toHaveURL(/\/login/);

	// Sign back in and land in the app.
	await page.getByLabel('Username').fill(ADMIN);
	await page.getByLabel('Password').fill(PASSWORD);
	await page.getByRole('button', { name: 'Sign in' }).click();
	await expect(page).toHaveURL(/\/$/);
	await expect(
		page.getByTestId('page-actions').getByRole('button', { name: 'New folder' })
	).toBeVisible();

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

// File-browser happy path (issue #16): create a folder through the UI, browse
// into it and back out via the breadcrumb, and confirm an uploaded image renders
// a real thumbnail in the grid. Runs after bootstrap (above) against the shared
// backend; the Admin's own tree is used as the workspace.

// A minimal but valid 1×1 PNG — decodable in-process by the pure-Go previewer,
// so a thumbnail is generated without ffmpeg/poppler.
const PIXEL_PNG_BASE64 =
	'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==';

test('create a folder, then browse in and back out via breadcrumbs', async ({ page }) => {
	await signIn(page, ADMIN, PASSWORD);

	// The browser opens at the Admin's root with the create affordance ready.
	// An empty folder also shows a New-folder CTA in its empty state, so scope
	// to the page-header actions row to stay unambiguous.
	const newFolderButton = page
		.getByTestId('page-actions')
		.getByRole('button', { name: 'New folder' });
	await expect(newFolderButton).toBeEnabled();

	const folderName = `qa-folder-${Date.now()}`;
	await newFolderButton.click();
	const dialog = page.getByRole('dialog');
	await dialog.getByLabel('Name').fill(folderName);
	await dialog.getByRole('button', { name: 'Create folder' }).click();

	// The new folder appears in the listing (create-folder works). Exact, since
	// the tile also carries an "Actions for …" kebab that matches on substring.
	const folderTile = page.getByRole('button', { name: folderName, exact: true });
	await expect(folderTile).toBeVisible();

	// Browsing into it deep-links via ?folder= and shows an empty state.
	await folderTile.click();
	await expect(page).toHaveURL(/\?folder=/);
	await expect(page.getByText('This folder is empty')).toBeVisible();

	// The breadcrumb carries the current folder and a "Home" link back to the
	// root; the sidebar and topbar logo also link Home, so scope to the
	// breadcrumb landmark.
	const breadcrumb = page.getByRole('navigation', { name: 'Breadcrumb' });
	await expect(breadcrumb.getByText(folderName)).toBeVisible();
	await breadcrumb.getByRole('link', { name: 'Home' }).click();
	await expect(page).toHaveURL(/\/$/);
	await expect(page.getByRole('button', { name: folderName, exact: true })).toBeVisible();
});

test('renders a real thumbnail for an uploaded image', async ({ page }) => {
	await signIn(page, ADMIN, PASSWORD);

	// The dashboard needs the root folder id; the session now surfaces it.
	const sessionRes = await page.request.get('/api/session');
	expect(sessionRes.ok()).toBeTruthy();
	const { root_folder_id: rootId } = await sessionRes.json();
	expect(rootId).toBeTruthy();

	// Seed an image straight through the tus API (there is no upload UI in this
	// slice) so the grid has a previewable file to render.
	const png = Buffer.from(PIXEL_PNG_BASE64, 'base64');
	const fileName = `pixel-${Date.now()}.png`;
	const metadata =
		`filename ${Buffer.from(fileName).toString('base64')},` +
		`filetype ${Buffer.from('image/png').toString('base64')}`;

	const create = await page.request.post(`/api/folders/${rootId}/uploads`, {
		headers: {
			'Tus-Resumable': '1.0.0',
			'Upload-Length': String(png.length),
			'Upload-Metadata': metadata
		}
	});
	expect(create.status()).toBe(201);
	const location = create.headers()['location'];
	expect(location).toBeTruthy();

	const patch = await page.request.patch(location, {
		headers: {
			'Tus-Resumable': '1.0.0',
			'Upload-Offset': '0',
			'Content-Type': 'application/offset+octet-stream'
		},
		data: png
	});
	expect([200, 204]).toContain(patch.status());

	// Resolve the new file's id from the listing.
	const listing = await (await page.request.get(`/api/folders/${rootId}`)).json();
	const uploaded = listing.files.find((f: { name: string }) => f.name === fileName);
	expect(uploaded, 'uploaded file present in listing').toBeTruthy();

	// Previews are generated asynchronously and best-effort; wait for it to be ready.
	await expect
		.poll(async () => (await page.request.get(`/api/files/${uploaded.id}/preview`)).status(), {
			timeout: 15_000,
			intervals: [250, 500, 1000]
		})
		.toBe(200);

	// Reload the grid and assert the thumbnail image actually decoded (a real
	// preview, not the type-icon fallback).
	await page.goto('/');
	const thumb = page.getByTestId('file-thumbnail').first();
	await expect(thumb).toBeVisible();
	await expect
		.poll(
			() =>
				thumb.evaluate(
					(img) => (img as HTMLImageElement).complete && (img as HTMLImageElement).naturalWidth > 0
				),
			{ timeout: 10_000 }
		)
		.toBe(true);
});
