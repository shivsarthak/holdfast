import { expect, test, type Page } from '@playwright/test';

// Search happy path (issue #21) against a real Go backend
// (playwright.integration.config.ts). Exercises the ⌘K search dialog through
// the UI: query for a folder and open it, query for a file and reveal its
// containing folder, and the designed empty-results state. The storage-usage
// readout the same issue calls for is asserted in the sidebar.
//
// Runs against the shared backend the auth spec bootstraps; to stay runnable
// in isolation it bootstraps-or-signs-in itself.

const ADMIN = 'admin';
const PASSWORD = 'correct horse battery staple';

async function ensureSignedIn(page: Page) {
	await page.goto('/');

	// The SPA redirects client-side, so wait for it to settle on one of the three
	// entry states before deciding what to do.
	const setupHeading = page.getByText('Set up Holdfast');
	const signInButton = page.getByRole('button', { name: 'Sign in' });
	const appReady = page.getByTestId('page-actions').getByRole('button', { name: 'New folder' });
	await expect(setupHeading.or(signInButton).or(appReady).first()).toBeVisible();

	if (await setupHeading.isVisible()) {
		await page.getByLabel('Admin username').fill(ADMIN);
		await page.getByLabel('Password', { exact: true }).fill(PASSWORD);
		await page.getByLabel('Confirm password').fill(PASSWORD);
		await page.getByRole('button', { name: 'Create admin account' }).click();
	} else if (await signInButton.isVisible()) {
		await page.getByLabel('Username').fill(ADMIN);
		await page.getByLabel('Password').fill(PASSWORD);
		await signInButton.click();
	}

	await expect(page).toHaveURL(/\/$/);
	await expect(appReady).toBeVisible();
}

/** Drop small in-page Files onto the browser's upload region and wait for them. */
async function uploadFiles(page: Page, names: string[]) {
	const dataTransfer = await page.evaluateHandle((fileNames) => {
		const dt = new DataTransfer();
		for (const name of fileNames) {
			dt.items.add(new File([`contents of ${name}`], name, { type: 'text/plain' }));
		}
		return dt;
	}, names);

	const dropZone = page.getByRole('region', { name: /Folder contents/ });
	await dropZone.dispatchEvent('dragenter', { dataTransfer });
	await dropZone.dispatchEvent('drop', { dataTransfer });

	for (const name of names) {
		await expect(fileTile(page, name)).toBeVisible({
			timeout: 15_000
		});
	}
}

async function openSearch(page: Page) {
	await page
		.locator('header')
		.getByRole('button', { name: /Search/ })
		.click();
	await expect(page.getByPlaceholder('Search files and folders…')).toBeVisible();
}

/** A file tile in the browser grid — a button whose accessible name is "Preview <name>". */
function fileTile(page: Page, name: string) {
	return page.getByRole('button', { name: `Preview ${name}` });
}

test('search finds folders and files and opens them', async ({ page }) => {
	await ensureSignedIn(page);

	// Unique-ish names so the spec stays re-runnable against a shared backend
	// (collision auto-rename would otherwise change what search must find).
	const stamp = Date.now().toString(36);
	const folderName = `Quarterly Reports ${stamp}`;
	const fileName = `q3-budget-${stamp}.txt`;

	// A folder with one file inside it, then back to the root, so both result
	// kinds have somewhere real to navigate to.
	await page.getByTestId('page-actions').getByRole('button', { name: 'New folder' }).click();
	await page.getByRole('textbox', { name: 'Name' }).fill(folderName);
	await page.getByRole('button', { name: 'Create folder' }).click();
	await expect(page.getByText(`Folder “${folderName}” created.`)).toBeVisible();

	await page.getByRole('button', { name: folderName, exact: true }).click();
	await expect(page).toHaveURL(/folder=/);
	await uploadFiles(page, [fileName]);
	await page
		.getByRole('navigation', { name: 'Breadcrumb' })
		.getByRole('link', { name: 'Home' })
		.click();
	await expect(page).toHaveURL(/\/$/);

	// ── Folder result opens the folder ───────────────────────────────────────
	await openSearch(page);
	await page.getByPlaceholder('Search files and folders…').fill(`Quarterly Reports ${stamp}`);
	await page.getByRole('option', { name: new RegExp(folderName) }).click();
	await expect(page).toHaveURL(/folder=/);
	await expect(
		page.getByRole('navigation', { name: 'Breadcrumb' }).getByText(folderName)
	).toBeVisible();

	// ── File result reveals its containing folder ────────────────────────────
	await page
		.getByRole('navigation', { name: 'Breadcrumb' })
		.getByRole('link', { name: 'Home' })
		.click();
	await expect(page).toHaveURL(/\/$/);
	await openSearch(page);
	await page.getByPlaceholder('Search files and folders…').fill(fileName);
	await page.getByRole('option', { name: new RegExp(fileName) }).click();
	await expect(page).toHaveURL(/folder=/);
	await expect(
		page.getByRole('navigation', { name: 'Breadcrumb' }).getByText(folderName)
	).toBeVisible();
	await expect(fileTile(page, fileName)).toBeVisible();
});

test('search shows a designed empty state for no matches', async ({ page }) => {
	await ensureSignedIn(page);

	await openSearch(page);
	await page.getByPlaceholder('Search files and folders…').fill('zzz-definitely-not-here');
	await expect(page.getByText(/No matches for/)).toBeVisible();

	// Escape backs out of the dialog without navigating.
	await page.keyboard.press('Escape');
	await expect(page.getByPlaceholder('Search files and folders…')).not.toBeVisible();
	await expect(page).toHaveURL(/\/$/);
});

test('keyboard shortcut opens search and storage usage is shown', async ({ page }) => {
	await ensureSignedIn(page);

	await page.keyboard.press('ControlOrMeta+k');
	await expect(page.getByPlaceholder('Search files and folders…')).toBeVisible();
	await page.keyboard.press('Escape');

	// Storage usage is informational only — the sidebar shows "<size> used",
	// a value with no quota messaging.
	await expect(page.getByText(/\d+(\.\d+)?\s(B|KB|MB|GB) used/).first()).toBeVisible();
});
