import { expect, test, type Page } from '@playwright/test';

// File-operations happy path (issue #18) against a real Go backend
// (playwright.integration.config.ts). Exercises the whole slice through the
// UI: rename via the item menu's dialog, move via the folder-picker dialog,
// copy via Duplicate (which also proves auto-rename-on-collision is surfaced
// to the user), and a multi-select bulk action from the selection bar.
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

test('rename, move, copy, and a bulk multi-select action', async ({ page }) => {
	await ensureSignedIn(page);

	const stamp = Date.now();
	const fileA = `alpha-${stamp}.txt`;
	const fileB = `beta-${stamp}.txt`;
	const renamedA = `renamed-${stamp}.txt`;
	const archive = `Archive ${stamp}`;

	// ── Setup: a destination folder and two files ──────────────────────────
	await page.locator('header').getByRole('button', { name: 'New folder' }).click();
	await page.getByRole('textbox', { name: 'Name' }).fill(archive);
	await page.getByRole('button', { name: 'Create folder' }).click();
	await expect(page.getByText(`Folder “${archive}” created.`)).toBeVisible();

	await uploadFiles(page, [fileA, fileB]);

	// ── Rename (dialog, persisted) ─────────────────────────────────────────
	await page.getByRole('link', { name: new RegExp(fileA) }).hover();
	await page.getByRole('button', { name: `Actions for ${fileA}` }).click();
	await page.getByRole('menuitem', { name: 'Rename' }).click();
	await page.getByRole('textbox', { name: 'Name' }).fill(renamedA);
	await page.getByRole('button', { name: 'Rename' }).click();
	await expect(page.getByText(`Renamed to “${renamedA}”.`)).toBeVisible();
	await expect(page.getByRole('link', { name: new RegExp(renamedA) })).toBeVisible();

	// The rename survives a full reload (it persisted server-side).
	await page.reload();
	await expect(page.getByRole('link', { name: new RegExp(renamedA) })).toBeVisible();
	await expect(page.getByRole('link', { name: new RegExp(fileA) })).toBeHidden();

	// ── Copy: Duplicate, with the auto-renamed collision surfaced ──────────
	const duplicated = `beta-${stamp} (1).txt`;
	await page
		.getByRole('link', { name: new RegExp(fileB) })
		.first()
		.hover();
	await page.getByRole('button', { name: `Actions for ${fileB}` }).click();
	await page.getByRole('menuitem', { name: 'Duplicate' }).click();
	// The copy collides with the original's name, so the server renames it and
	// the toast says exactly what the duplicate is now called.
	await expect(page.getByText(`Duplicated as “${duplicated}”.`)).toBeVisible();
	await expect(page.getByRole('link', { name: new RegExp(`beta-${stamp} \\(1\\)`) })).toBeVisible();

	// ── Move: single file into the folder via the picker dialog ────────────
	await page.getByRole('link', { name: new RegExp(renamedA) }).hover();
	await page.getByRole('button', { name: `Actions for ${renamedA}` }).click();
	await page.getByRole('menuitem', { name: 'Move to…' }).click();
	// Drill into the destination, then commit.
	await page.getByRole('dialog').getByRole('button', { name: archive }).click();
	await page.getByRole('button', { name: 'Move here' }).click();
	await expect(page.getByText(`Moved “${renamedA}” to “${archive}”.`)).toBeVisible();
	await expect(page.getByRole('link', { name: new RegExp(renamedA) })).toBeHidden();

	// The file really is in the destination folder.
	await page.getByRole('button', { name: archive, exact: true }).click();
	await expect(page.getByRole('link', { name: new RegExp(renamedA) })).toBeVisible();
	await page.goBack();

	// ── Multi-select: bulk move both beta files into the folder ────────────
	await page.getByRole('checkbox', { name: `Select ${fileB}` }).click();
	await page.getByRole('checkbox', { name: `Select ${duplicated}` }).click();
	await expect(page.getByText('2 selected')).toBeVisible();

	await page.locator('header').getByRole('button', { name: 'Move' }).click();
	await page.getByRole('dialog').getByRole('button', { name: archive }).click();
	await page.getByRole('button', { name: 'Move here' }).click();
	await expect(page.getByText(`Moved 2 items to “${archive}”.`)).toBeVisible();

	// Selection mode ended and the files left this folder.
	await expect(page.getByText('2 selected')).toBeHidden();
	await expect(page.getByRole('link', { name: new RegExp(fileB) })).toBeHidden();

	// ── Multi-select: bulk delete (to Trash) from inside the folder ────────
	await page.getByRole('button', { name: archive, exact: true }).click();
	await expect(page.getByRole('link', { name: new RegExp(fileB) })).toBeVisible();

	await page.getByRole('checkbox', { name: `Select ${fileB}` }).click();
	await page.getByRole('checkbox', { name: `Select ${duplicated}` }).click();
	await expect(page.getByText('2 selected')).toBeVisible();
	await page.locator('header').getByRole('button', { name: 'Trash' }).click();
	await expect(page.getByText('Moved 2 items to Trash.')).toBeVisible();
	await expect(page.getByRole('link', { name: new RegExp(fileB) })).toBeHidden();

	// Undo restores them — delete is calm, not scary.
	await page.getByRole('button', { name: 'Undo' }).click();
	await expect(page.getByRole('link', { name: new RegExp(fileB) })).toBeVisible();
	await expect(page.getByRole('link', { name: new RegExp(`beta-${stamp} \\(1\\)`) })).toBeVisible();
});
