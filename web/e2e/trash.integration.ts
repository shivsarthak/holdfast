import { expect, test, type Page } from '@playwright/test';

// Trash happy path (issue #19) against a real Go backend
// (playwright.integration.config.ts). Exercises the whole slice through the
// UI: delete from the browser via the item menu, verify the item shows up on
// the Trash page, restore it back to the browser, and empty the trash through
// the confirmation dialog.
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
	const appReady = page.locator('header').getByRole('button', { name: 'New folder' });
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
		await expect(page.getByRole('link', { name: new RegExp(name) })).toBeVisible({
			timeout: 15_000
		});
	}
}

/** Sidebar nav link, scoped to avoid colliding with breadcrumb links. */
function sidebarLink(page: Page, name: string) {
	return page.locator('a[data-sidebar="menu-button"]', { hasText: name });
}

/** Move a file to Trash from the browser via its item menu. */
async function trashFromBrowser(page: Page, name: string) {
	await page.getByRole('link', { name: new RegExp(name) }).hover();
	await page.getByRole('button', { name: `Actions for ${name}` }).click();
	await page.getByRole('menuitem', { name: 'Move to Trash' }).click();
	await expect(page.getByText(`Moved “${name}” to Trash.`)).toBeVisible();
	await expect(page.getByRole('link', { name: new RegExp(name) })).toBeHidden();
}

test('delete → trash → restore, then empty trash', async ({ page }) => {
	await ensureSignedIn(page);

	const stamp = Date.now();
	const keepFile = `restore-me-${stamp}.txt`;
	const purgeFile = `purge-me-${stamp}.txt`;

	// ── Setup: two files, both moved to Trash from the browser ─────────────
	await uploadFiles(page, [keepFile, purgeFile]);
	await trashFromBrowser(page, keepFile);
	await trashFromBrowser(page, purgeFile);

	// ── Trash lists the soft-deleted items ─────────────────────────────────
	await sidebarLink(page, 'Trash').click();
	await expect(page).toHaveURL(/\/trash$/);
	await expect(page.getByRole('cell', { name: new RegExp(keepFile) })).toBeVisible();
	await expect(page.getByRole('cell', { name: new RegExp(purgeFile) })).toBeVisible();

	// ── Restore returns one item to the file browser ───────────────────────
	await page
		.getByRole('row', { name: new RegExp(keepFile) })
		.getByRole('button', { name: 'Restore' })
		.click();
	await expect(page.getByText('File restored.')).toBeVisible();
	await expect(page.getByRole('cell', { name: new RegExp(keepFile) })).toBeHidden();

	await sidebarLink(page, 'Files').click();
	await expect(page).toHaveURL(/\/$/);
	await expect(page.getByRole('link', { name: new RegExp(keepFile) })).toBeVisible();

	// The restore persisted server-side.
	await page.reload();
	await expect(page.getByRole('link', { name: new RegExp(keepFile) })).toBeVisible();

	// ── Empty trash: confirmation dialog, then permanent delete ────────────
	await sidebarLink(page, 'Trash').click();
	await expect(page).toHaveURL(/\/trash$/);
	await expect(page.getByRole('cell', { name: new RegExp(purgeFile) })).toBeVisible();

	// Cancel first — the confirmation affordance really guards the action.
	// (Scoped to the header: the closed dialog's action button stays in the DOM.)
	const emptyTrashTrigger = page.locator('header').getByRole('button', { name: 'Empty trash' });
	await emptyTrashTrigger.click();
	await expect(page.getByRole('alertdialog', { name: 'Empty trash?' })).toBeVisible();
	await page.getByRole('button', { name: 'Cancel' }).click();
	await expect(page.getByRole('cell', { name: new RegExp(purgeFile) })).toBeVisible();

	// Confirm for real.
	await emptyTrashTrigger.click();
	await page
		.getByRole('alertdialog', { name: 'Empty trash?' })
		.getByRole('button', { name: 'Empty trash' })
		.click();
	await expect(page.getByText('Trash emptied.')).toBeVisible();
	await expect(page.getByText('Trash is empty')).toBeVisible();
	await expect(page.getByRole('cell', { name: new RegExp(purgeFile) })).toBeHidden();

	// Emptied items are gone for good — they never come back to the browser.
	await sidebarLink(page, 'Files').click();
	await expect(page).toHaveURL(/\/$/);
	await expect(page.getByRole('link', { name: new RegExp(purgeFile) })).toBeHidden();
	// The trash stays empty on a fresh visit and the action disables.
	await sidebarLink(page, 'Trash').click();
	await expect(page).toHaveURL(/\/trash$/);
	await expect(page.getByText('Trash is empty')).toBeVisible();
	await expect(page.locator('header').getByRole('button', { name: 'Empty trash' })).toBeDisabled();
});
