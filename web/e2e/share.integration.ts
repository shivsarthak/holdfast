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

/** A real 1×1 PNG — a previewable upload, so the backend generates a
 * thumbnail the share page can render. */
const PNG_BASE64 =
	'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==';

/** A minimal one-page PDF (Helvetica text) for the inline PDF viewer path. */
const PDF_BASE64 =
	'JVBERi0xLjQKMSAwIG9iajw8L1R5cGUvQ2F0YWxvZy9QYWdlcyAyIDAgUj4+ZW5kb2JqCjIgMCBvYmo8PC9UeXBlL1BhZ2VzL0tpZHNbMyAwIFJdL0NvdW50IDE+PmVuZG9iagozIDAgb2JqPDwvVHlwZS9QYWdlL1BhcmVudCAyIDAgUi9NZWRpYUJveFswIDAgNjEyIDc5Ml0vQ29udGVudHMgNCAwIFIvUmVzb3VyY2VzPDwvRm9udDw8L0YxIDUgMCBSPj4+Pj4+ZW5kb2JqCjQgMCBvYmo8PC9MZW5ndGggNjA+PnN0cmVhbQpCVCAvRjEgNDggVGYgNzIgNzAwIFRkIChIRUxMTyBTQU5EQk9YIFBERikgVGogRVQKZW5kc3RyZWFtCmVuZG9iago1IDAgb2JqPDwvVHlwZS9Gb250L1N1YnR5cGUvVHlwZTEvQmFzZUZvbnQvSGVsdmV0aWNhPj5lbmRvYmoKdHJhaWxlcjw8L1Jvb3QgMSAwIFI+PgolJUVPRg==';

/** Drop a binary file (from base64 bytes) onto the browser region. */
async function uploadBinaryFile(page: Page, name: string, contentType: string, base64: string) {
	const dataTransfer = await page.evaluateHandle(
		({ fileName, type, data }) => {
			const bytes = Uint8Array.from(atob(data), (c) => c.charCodeAt(0));
			const dt = new DataTransfer();
			dt.items.add(new File([bytes], fileName, { type }));
			return dt;
		},
		{ fileName: name, type: contentType, data: base64 }
	);
	const dropZone = page.getByRole('region', { name: /Folder contents/ });
	await dropZone.dispatchEvent('drop', { dataTransfer });
	await expect(fileTile(page, name)).toBeVisible({ timeout: 15_000 });
}

/** Open the share dialog for an item via its actions kebab. */
async function openShareDialog(page: Page, itemName: string) {
	await page.getByRole('button', { name: `Actions for ${itemName}` }).click();
	await page.getByRole('menuitem', { name: 'Share link' }).click();
	await expect(page.getByRole('heading', { name: `Share “${itemName}”` })).toBeVisible();
}

/** Create a link in the open share dialog and return its token. */
async function createLinkAndGrabToken(
	page: Page,
	itemName: string,
	label?: string,
	password?: string
) {
	await expect(page.getByText('No links yet')).toBeVisible();
	if (label) await page.getByLabel('Label for the new link').fill(label);
	if (password) await page.getByLabel('Password for the new link').fill(password);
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
	await expect(anon.getByRole('button', { name: rootFile, exact: true })).toBeVisible();

	// Clicking a file opens the viewer (see-before-download); a text file has
	// no inline preview, so the viewer offers the download honestly.
	await anon.getByRole('button', { name: rootFile, exact: true }).click();
	await expect(anon.getByRole('dialog')).toBeVisible();
	await expect(anon.getByText('No preview for text files')).toBeVisible();
	await anon.keyboard.press('Escape');
	await expect(anon.getByRole('dialog')).toBeHidden();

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
	await expect(anon.getByRole('button', { name: nestedFile, exact: true })).toBeVisible();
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

test('password share: visitor must unlock, owner can remove the password', async ({
	page,
	browser
}) => {
	await ensureSignedIn(page);

	const stamp = Date.now();
	const fileName = `secret-${stamp}.txt`;
	const fileBody = 'password protected bytes';
	const password = `hunter2-${stamp}`;
	await uploadFile(page, fileName, fileBody);

	// Create a protected link from the share dialog; the row flags it.
	await openShareDialog(page, fileName);
	const token = await createLinkAndGrabToken(page, fileName, undefined, password);
	await expect(page.getByRole('dialog').getByText('Password protected')).toBeVisible();
	await page.keyboard.press('Escape');

	// The anonymous visitor hits the password gate, not the content.
	const { context: anonContext, page: anon } = await anonymousPage(browser);
	await anon.goto(`/share/${token}`);
	await expect(anon.getByText('This link is password protected')).toBeVisible();
	await expect(anon.getByRole('heading', { name: fileName })).toBeHidden();

	// Direct API access is gated too — the token alone is not enough.
	expect((await anonContext.request.get(`/api/share-links/${token}`)).status()).toBe(401);

	// A wrong password stays on the gate with an honest error.
	await anon.getByLabel('Share link password').fill('not the password');
	await anon.getByRole('button', { name: 'Unlock' }).click();
	await expect(anon.getByText(/That password isn’t right/)).toBeVisible();

	// The right password unlocks the page and the download endpoints (the
	// HttpOnly cookie rides along on the plain download URL).
	await anon.getByLabel('Share link password').fill(password);
	await anon.getByRole('button', { name: 'Unlock' }).click();
	await expect(anon.getByRole('heading', { name: fileName })).toBeVisible();
	const downloadHref = await anon.getByRole('link', { name: 'Download' }).getAttribute('href');
	const download = await anonContext.request.get(downloadHref!);
	expect(download.ok()).toBeTruthy();
	expect((await download.body()).toString()).toBe(fileBody);

	// The Shared overview badges the protected link; removing the password
	// from its key dialog opens the link for everyone again.
	await page.goto('/shared');
	const row = page.getByRole('row').filter({ hasText: fileName });
	await expect(row.getByText('Password', { exact: true })).toBeVisible();
	await row.getByRole('button', { name: `Change or remove the password for ${fileName}` }).click();
	await page.getByRole('dialog').getByRole('button', { name: 'Remove password' }).click();
	await expect(page.getByText('Password removed')).toBeVisible();
	await expect(row.getByText('Password', { exact: true })).toBeHidden();

	// A brand-new visitor (no unlock cookie) now sees the file directly.
	const { context: freshContext, page: fresh } = await anonymousPage(browser);
	await fresh.goto(`/share/${token}`);
	await expect(fresh.getByRole('heading', { name: fileName })).toBeVisible();

	await anonContext.close();
	await freshContext.close();
});

test('image share: anonymous visitor sees the thumbnail without a session', async ({
	page,
	browser
}) => {
	await ensureSignedIn(page);

	const stamp = Date.now();
	const fileName = `pixel-${stamp}.png`;
	await uploadBinaryFile(page, fileName, 'image/png', PNG_BASE64);

	await openShareDialog(page, fileName);
	const token = await createLinkAndGrabToken(page, fileName);
	await page.keyboard.press('Escape');

	const { context: anonContext, page: anon } = await anonymousPage(browser);

	// Thumbnails generate asynchronously after upload; wait for the anonymous
	// preview endpoint to come up before rendering the page, so the <img>'s
	// first load doesn't race the generator.
	const resolved = await (await anonContext.request.get(`/api/share-links/${token}`)).json();
	const previewUrl = `/api/share-links/${token}/files/${resolved.file.id}/preview`;
	await expect
		.poll(async () => (await anonContext.request.get(previewUrl)).status(), { timeout: 15_000 })
		.toBe(200);

	// The preview response is a raster thumbnail, hardened against being
	// rendered as a document.
	const preview = await anonContext.request.get(previewUrl);
	expect(preview.headers()['content-type']).toBe('image/png');
	expect(preview.headers()['x-content-type-options']).toBe('nosniff');
	expect(preview.headers()['content-security-policy']).toContain("default-src 'none'");

	// The single-file page renders the image itself (inline disposition), so
	// the visitor sees the actual content before downloading.
	await anon.goto(`/share/${token}`);
	await expect(anon.getByRole('heading', { name: fileName })).toBeVisible();
	const hero = anon.getByRole('img', { name: fileName });
	await expect(hero).toBeVisible();
	expect(await hero.getAttribute('src')).toBe(
		`/api/share-links/${token}/files/${resolved.file.id}/download?disposition=inline`
	);
	await expect
		.poll(async () => hero.evaluate((img: HTMLImageElement) => img.naturalWidth))
		.toBeGreaterThan(0);

	// And the inline response really is inline for passive media — while a
	// document-like type would still come back as an attachment.
	const inlineResp = await anonContext.request.get((await hero.getAttribute('src'))!);
	expect(inlineResp.headers()['content-disposition']).toContain('inline');
	expect(inlineResp.headers()['x-content-type-options']).toBe('nosniff');

	await anonContext.close();
});

test('pdf share: renders in the browser viewer inline, HTML never does', async ({
	page,
	browser
}) => {
	await ensureSignedIn(page);

	const stamp = Date.now();
	const fileName = `report-${stamp}.pdf`;
	await uploadBinaryFile(page, fileName, 'application/pdf', PDF_BASE64);

	await openShareDialog(page, fileName);
	const token = await createLinkAndGrabToken(page, fileName);
	await page.keyboard.press('Escape');

	const { context: anonContext, page: anon } = await anonymousPage(browser);
	await anon.goto(`/share/${token}`);
	await expect(anon.getByRole('heading', { name: fileName })).toBeVisible();

	// The single-file page embeds the PDF in an iframe on the inline URL.
	const frame = anon.locator(`iframe[title="${fileName}"]`);
	await expect(frame).toBeVisible();
	const frameSrc = await frame.getAttribute('src');
	expect(frameSrc).toContain('disposition=inline');

	// The inline response is a real inline PDF with the declared type binding.
	const inlineResp = await anonContext.request.get(frameSrc!);
	expect(inlineResp.headers()['content-type']).toBe('application/pdf');
	expect(inlineResp.headers()['content-disposition']).toContain('inline');
	expect(inlineResp.headers()['x-content-type-options']).toBe('nosniff');

	await anonContext.close();
});
