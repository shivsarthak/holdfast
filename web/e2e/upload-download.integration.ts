import { expect, test, type Page } from '@playwright/test';

// Upload/download happy path (issue #17) against a real Go backend
// (playwright.integration.config.ts). It exercises the whole slice through the
// UI: drag-and-drop a multi-chunk file, pause mid-transfer and resume it (the
// interrupted upload continues from the server's offset), confirm it appears in
// the grid without a reload, then download it and verify the bytes round-trip.
//
// Runs against the shared backend the auth spec bootstraps; to stay runnable in
// isolation it bootstraps-or-signs-in itself.

const ADMIN = 'admin';
const PASSWORD = 'correct horse battery staple';

// 5 MiB so the 4 MiB client chunk size guarantees two PATCHes — the first
// commits, then we pause during the second and resume from a non-zero offset.
const FILE_SIZE = 5 * 1024 * 1024;

/** Deterministic content so the download can be verified byte-for-byte. */
function expectedBytes(): Buffer {
	const buf = Buffer.allocUnsafe(FILE_SIZE);
	for (let i = 0; i < FILE_SIZE; i++) buf[i] = i % 256;
	return buf;
}

async function ensureSignedIn(page: Page) {
	await page.goto('/');

	// The SPA redirects client-side, so wait for it to settle on one of the three
	// entry states before deciding what to do — checking page.url() synchronously
	// after goto() races the router.
	const setupHeading = page.getByText('Set up Holdfast');
	const signInButton = page.getByRole('button', { name: 'Sign in' });
	const appReady = page.getByTestId('page-actions').getByRole('button', { name: 'New folder' });
	await expect(setupHeading.or(signInButton).or(appReady).first()).toBeVisible();

	if (await setupHeading.isVisible()) {
		// Fresh install with no Admin yet — create one, which also signs us in.
		await page.getByLabel('Admin username').fill(ADMIN);
		await page.getByLabel('Password', { exact: true }).fill(PASSWORD);
		await page.getByLabel('Confirm password').fill(PASSWORD);
		await page.getByRole('button', { name: 'Create admin account' }).click();
	} else if (await signInButton.isVisible()) {
		await page.getByLabel('Username').fill(ADMIN);
		await page.getByLabel('Password').fill(PASSWORD);
		await signInButton.click();
	}

	// Land in the app shell before the test drives the file browser.
	await expect(page).toHaveURL(/\/$/);
	await expect(appReady).toBeVisible();
}

/** A file tile in the browser grid — a button whose accessible name is "Preview <name>". */
function fileTile(page: Page, name: string) {
	return page.getByRole('button', { name: `Preview ${name}` });
}

test('drag-drop upload with a pause + resume, then download', async ({ page }) => {
	await ensureSignedIn(page);

	const fileName = `upload-${Date.now()}.bin`;

	// Slow the chunk PATCHes so there's a real window to pause in: the first chunk
	// (offset 0) lands quickly, the second hangs long enough to interrupt.
	await page.route('**/api/uploads/*', async (route) => {
		const request = route.request();
		if (request.method() === 'PATCH') {
			const offset = request.headers()['upload-offset'];
			await new Promise((r) => setTimeout(r, offset === '0' ? 150 : 2000));
		}
		try {
			await route.continue();
		} catch {
			// The request may have been aborted by a pause — nothing left to do.
		}
	});

	// Build a File in the page and hand it to the drop region via a synthetic
	// DataTransfer — the browser-native way to script a real drag-and-drop.
	const dataTransfer = await page.evaluateHandle(
		({ name, size }) => {
			const bytes = new Uint8Array(size);
			for (let i = 0; i < size; i++) bytes[i] = i % 256;
			const dt = new DataTransfer();
			dt.items.add(new File([bytes], name, { type: 'application/octet-stream' }));
			return dt;
		},
		{ name: fileName, size: FILE_SIZE }
	);

	const dropZone = page.getByRole('region', { name: /Folder contents/ });

	// Dragging over the region raises the drop overlay…
	await dropZone.dispatchEvent('dragenter', { dataTransfer });
	await expect(page.getByText(/Drop to upload to/)).toBeVisible();

	// …and dropping starts the upload and dismisses the overlay.
	await dropZone.dispatchEvent('drop', { dataTransfer });
	await expect(page.getByText(/Drop to upload to/)).toBeHidden();

	// The transfer tray shows the file uploading with a live progress bar.
	const progress = page.getByRole('progressbar', { name: `Upload progress for ${fileName}` });
	await expect(progress).toBeVisible();

	// Wait until the first chunk has committed (progress moves off zero), so the
	// pause genuinely interrupts a partially-uploaded file.
	await expect
		.poll(async () => Number(await progress.getAttribute('aria-valuenow')))
		.toBeGreaterThan(0);

	// Pause, confirm the paused state, then resume.
	await page.getByRole('button', { name: `Pause upload of ${fileName}` }).click();
	await expect(page.getByText(/Paused ·/)).toBeVisible();

	await page.getByRole('button', { name: `Resume upload of ${fileName}` }).click();

	// The upload finishes; the tray settles on the uploaded summary.
	await expect(page.getByText(/1 file uploaded/)).toBeVisible({ timeout: 15_000 });

	// The file appeared in the grid without a full reload.
	await expect(fileTile(page, fileName)).toBeVisible();

	// Resolve its id from the listing and download it through the API the UI uses.
	const sessionRes = await page.request.get('/api/session');
	const { root_folder_id: rootId } = await sessionRes.json();
	const listing = await (await page.request.get(`/api/folders/${rootId}`)).json();
	const uploaded = listing.files.find((f: { name: string }) => f.name === fileName);
	expect(uploaded, 'uploaded file present in listing').toBeTruthy();

	const download = await page.request.get(`/api/files/${uploaded.id}/download`);
	expect(download.ok()).toBeTruthy();
	const body = await download.body();
	// Bytes round-trip exactly, across the paused chunk boundary.
	expect(body.length).toBe(FILE_SIZE);
	expect(body.equals(expectedBytes())).toBe(true);
});
