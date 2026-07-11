import { expect, test, type Browser, type Page } from '@playwright/test';

// Share Link happy path (issue #20) against a real Go backend: the owner
// creates a link from the share dialog, an anonymous visitor (a fresh browser
// context with no session cookie) opens the public share page, browses a shared
// folder and downloads files, then the owner revokes the link and the visitor
// lands on the unavailable state. A second test covers a file link whose
// target is trashed (the 410 "content removed" state, distinct from revoked).
//
// Runs against the shared backend the auth spec bootstraps; to stay runnable in
// isolation it bootstraps-or-signs-in itself.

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

async function createFolder(page: Page, name: string) {
	// An empty folder also shows a New-folder CTA in its empty state, so scope
	// to the header button. Folder tiles render as buttons on the dashboard.
	await page.getByTestId('page-actions').getByRole('button', { name: 'New folder' }).click();
	const dialog = page.getByRole('dialog');
	await dialog.getByLabel('Name').fill(name);
	await dialog.getByRole('button', { name: 'Create folder' }).click();
	await expect(page.getByRole('button', { name, exact: true })).toBeVisible();
}

/** Drop a small in-page File onto the browser region and wait for it to land. */
async function uploadFile(page: Page, name: string, contents: string) {
	const dataTransfer = await page.evaluateHandle(
		({ fileName, body }) => {
			const dt = new DataTransfer();
			dt.items.add(new File([body], fileName, { type: 'text/plain' }));
			return dt;
		},
		{ fileName: name, body: contents }
	);
	const dropZone = page.getByRole('region', { name: /Folder contents/ });
	await dropZone.dispatchEvent('drop', { dataTransfer });
	await expect(fileTile(page, name)).toBeVisible({
		timeout: 15_000
	});
}

/** Open the share dialog for an item via its actions kebab. */
async function openShareDialog(page: Page, itemName: string) {
	await page.getByRole('button', { name: `Actions for ${itemName}` }).click();
	await page.getByRole('menuitem', { name: 'Share link' }).click();
	await expect(page.getByRole('heading', { name: `Share “${itemName}”` })).toBeVisible();
}

/** Create a link in the open share dialog and return its token. */
async function createLinkAndGrabToken(page: Page, itemName: string, label?: string) {
	await expect(page.getByText('No links yet')).toBeVisible();
	if (label) await page.getByLabel('Label for the new link').fill(label);
	await page.getByRole('button', { name: 'Create link' }).click();
	const urlField = page.getByLabel(`Share link for ${itemName}`);
	await expect(urlField).toBeVisible();
	const url = await urlField.inputValue();
	const token = url.split('/share/')[1];
	expect(token, `share URL ${url} carries a /share/{token} path`).toBeTruthy();
	return token;
}

/** A fresh browser context = an anonymous visitor with no session cookie. */
async function anonymousPage(browser: Browser) {
	const context = await browser.newContext();
	return { context, page: await context.newPage() };
}

/** A file tile in the browser grid — a button whose accessible name is "Preview <name>". */
function fileTile(page: Page, name: string) {
	return page.getByRole('button', { name: `Preview ${name}` });
}

test('folder share: create → browse anonymously → download → revoke → unavailable', async ({
	page,
	browser
}) => {
	await ensureSignedIn(page);

	const stamp = Date.now();
	const folderName = `Shared docs ${stamp}`;
	const rootFile = `readme-${stamp}.txt`;
	const rootBody = 'root file bytes';
	const nestedFolder = `Inner ${stamp}`;
	const nestedFile = `nested-${stamp}.txt`;
	const nestedBody = 'nested file bytes';

	// Build the tree: folder / (file + subfolder / file).
	await createFolder(page, folderName);
	await page.getByRole('button', { name: folderName, exact: true }).click();
	await uploadFile(page, rootFile, rootBody);
	await createFolder(page, nestedFolder);
	await page.getByRole('button', { name: nestedFolder, exact: true }).click();
	await uploadFile(page, nestedFile, nestedBody);

	// Share the folder from the dashboard root.
	await page.goto('/');
	await openShareDialog(page, folderName);
	const token = await createLinkAndGrabToken(page, folderName);
	await expect(page.getByText(/Created /)).toBeVisible();
	await page.keyboard.press('Escape');

	// An anonymous visitor opens the share page — no login, fresh context.
	const { context: anonContext, page: anon } = await anonymousPage(browser);
	await anon.goto(`/share/${token}`);
	await expect(anon.getByText('Shared with a link')).toBeVisible();
	await expect(anon.getByText(folderName)).toBeVisible();
	await expect(anon.getByRole('link', { name: rootFile, exact: true })).toBeVisible();

	// Per-file download straight from the anonymous endpoint, cookie-free.
	const listing = await (await anonContext.request.get(`/api/share-links/${token}`)).json();
	const sharedRootFile = listing.files.find((f: { name: string }) => f.name === rootFile);
	expect(sharedRootFile, 'shared root file present in anonymous listing').toBeTruthy();
	const rootDownload = await anonContext.request.get(
		`/api/share-links/${token}/files/${sharedRootFile.id}/download`
	);
	expect(rootDownload.ok()).toBeTruthy();
	expect((await rootDownload.body()).toString()).toBe(rootBody);

	// Browse into the subfolder and confirm the nested file downloads too.
	await anon.getByRole('link', { name: nestedFolder }).click();
	await expect(anon.getByRole('link', { name: nestedFile, exact: true })).toBeVisible();
	const subListing = await (await anonContext.request.get(`/api/share-links/${token}`)).json();
	const inner = subListing.folders.find((f: { name: string }) => f.name === nestedFolder);
	const innerContents = await (
		await anonContext.request.get(`/api/share-links/${token}/folders/${inner.id}`)
	).json();
	const sharedNested = innerContents.files.find((f: { name: string }) => f.name === nestedFile);
	const nestedDownload = await anonContext.request.get(
		`/api/share-links/${token}/files/${sharedNested.id}/download`
	);
	expect((await nestedDownload.body()).toString()).toBe(nestedBody);

	// The owner sees the existing link listed, and revokes it.
	await openShareDialog(page, folderName);
	const urlField = page.getByLabel(`Share link for ${folderName}`);
	await expect(urlField).toBeVisible();
	expect(await urlField.inputValue()).toContain(token);
	await page.getByRole('button', { name: 'Revoke link' }).click();
	await page.getByRole('alertdialog').getByRole('button', { name: 'Revoke link' }).click();
	await expect(page.getByText('No links yet')).toBeVisible();
	await page.keyboard.press('Escape');

	// The revoked link now shows the unavailable state to the visitor.
	await anon.reload();
	await expect(anon.getByText("This link isn't available")).toBeVisible();
	await expect(anon.getByText(/revoked/)).toBeVisible();

	await anonContext.close();
});

test('file share: download panel anonymously, trashed target shows unavailable', async ({
	page,
	browser
}) => {
	await ensureSignedIn(page);

	const stamp = Date.now();
	const fileName = `contract-${stamp}.txt`;
	const fileBody = 'file share bytes';
	await uploadFile(page, fileName, fileBody);

	await openShareDialog(page, fileName);
	const token = await createLinkAndGrabToken(page, fileName);
	await page.keyboard.press('Escape');

	// Anonymous visitor gets the single-file download panel.
	const { context: anonContext, page: anon } = await anonymousPage(browser);
	await anon.goto(`/share/${token}`);
	await expect(anon.getByRole('heading', { name: fileName })).toBeVisible();
	const downloadLink = anon.getByRole('link', { name: 'Download' });
	await expect(downloadLink).toBeVisible();
	const downloadHref = await downloadLink.getAttribute('href');
	const download = await anonContext.request.get(downloadHref!);
	expect(download.ok()).toBeTruthy();
	expect((await download.body()).toString()).toBe(fileBody);

	// Trashing the target flips the link to the 410 "content removed" state —
	// distinct from revoked, and reversible if the owner restores the file.
	await page.getByRole('button', { name: `Actions for ${fileName}` }).click();
	await page.getByRole('menuitem', { name: 'Move to Trash' }).click();
	await expect(page.getByText(/Moved .* to Trash/)).toBeVisible();

	await anon.reload();
	await expect(anon.getByText('This content is no longer available')).toBeVisible();

	await anonContext.close();
});

test('shared page lists every active link, flags trashed targets, and revokes', async ({
	page
}) => {
	await ensureSignedIn(page);

	const stamp = Date.now();
	const fileName = `audit-${stamp}.txt`;
	const label = `Client review ${stamp}`;
	await uploadFile(page, fileName, 'audit bytes');
	await openShareDialog(page, fileName);
	const token = await createLinkAndGrabToken(page, fileName, label);
	// The label shows on the link's row in the dialog.
	await expect(page.getByRole('dialog').getByText(label)).toBeVisible();
	await page.keyboard.press('Escape');

	// The file browser badges the shared file without a reload.
	const fileCard = fileTile(page, fileName);
	await expect(fileCard.getByText('Shared')).toBeVisible();

	// The Shared page is reachable from the sidebar and lists the new link.
	await page.getByRole('link', { name: 'Shared links', exact: true }).click();
	await expect(page).toHaveURL(/\/shared$/);
	const row = page.getByRole('row').filter({ hasText: fileName });
	await expect(row).toBeVisible();
	await expect(row.getByText(label)).toBeVisible();
	await expect(page.getByText(/\d+ active/)).toBeVisible();

	// The open-share-page action points at the public URL for this link.
	const openHref = await row
		.getByRole('link', { name: `Open share page for ${fileName}` })
		.getAttribute('href');
	expect(openHref).toContain(`/share/${token}`);

	// Trashing the target flags the row without dropping the link.
	await page.goto('/');
	await page.getByRole('button', { name: `Actions for ${fileName}` }).click();
	await page.getByRole('menuitem', { name: 'Move to Trash' }).click();
	await expect(page.getByText(/Moved .* to Trash/)).toBeVisible();
	await page.goto('/shared');
	await expect(row.getByText('In Trash')).toBeVisible();

	// Revoking from the overview removes the row for good.
	await row.getByRole('button', { name: `Revoke link to ${fileName}` }).click();
	await page.getByRole('alertdialog').getByRole('button', { name: 'Revoke link' }).click();
	await expect(row).toBeHidden();
});
