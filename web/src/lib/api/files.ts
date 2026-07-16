import { request } from './client';
import type { FolderContents, OperationItems, OwnedShareLink, ShareLink } from './types';

// Folder + file operations. The file tree is keyed by folder id; a user's root
// folder id comes from the session bootstrap / login response.

export function getFolder(id: string, fileCursor?: string): Promise<FolderContents> {
	const cursor = fileCursor ? `?file_cursor=${encodeURIComponent(fileCursor)}` : '';
	return request(`/api/folders/${encodeURIComponent(id)}${cursor}`);
}

/**
 * Follow next_file_cursor until a folder's files are complete, feeding each
 * further page to `onPage` as it arrives. Small folders arrive whole in the
 * first response, so this resolves immediately for them; large ones stream in
 * page by page. `onPage` merges the page in and returns false to stop early
 * (e.g. the caller navigated away mid-stream).
 */
export async function forEachRemainingFilePage<T extends { next_file_cursor?: string }>(
	first: T,
	fetchPage: (cursor: string) => Promise<T>,
	onPage: (page: T) => boolean
): Promise<void> {
	let page = first;
	while (page.next_file_cursor) {
		page = await fetchPage(page.next_file_cursor);
		if (!onPage(page)) return;
	}
}

export function createFolder(
	parentId: string,
	name: string
): Promise<{ folder: FolderContents['folder'] }> {
	return request(`/api/folders/${encodeURIComponent(parentId)}/folders`, {
		method: 'POST',
		body: { name }
	});
}

export function renameFolder(
	id: string,
	name: string
): Promise<{ folder: FolderContents['folder'] }> {
	return request(`/api/folders/${encodeURIComponent(id)}`, { method: 'PATCH', body: { name } });
}

export function deleteFolder(id: string): Promise<void> {
	return request(`/api/folders/${encodeURIComponent(id)}`, { method: 'DELETE' });
}

export function renameFile(
	id: string,
	name: string
): Promise<{ file: FolderContents['files'][number] }> {
	return request(`/api/files/${encodeURIComponent(id)}`, { method: 'PATCH', body: { name } });
}

export function deleteFile(id: string): Promise<void> {
	return request(`/api/files/${encodeURIComponent(id)}`, { method: 'DELETE' });
}

/** Move files/folders into a destination folder. Returns them as they landed. */
export function moveItems(
	destinationFolderId: string,
	items: { file_ids?: string[]; folder_ids?: string[] }
): Promise<OperationItems> {
	return request(`/api/folders/${encodeURIComponent(destinationFolderId)}/move`, {
		method: 'POST',
		body: items
	});
}

/** Copy files/folders into a destination folder. Returns the new copies. */
export function copyItems(
	destinationFolderId: string,
	items: { file_ids?: string[]; folder_ids?: string[] }
): Promise<OperationItems> {
	return request(`/api/folders/${encodeURIComponent(destinationFolderId)}/copy`, {
		method: 'POST',
		body: items
	});
}

// Direct URLs for the browser to load (previews/downloads stream binary and
// carry the session cookie, so they are used as <img src>/anchor hrefs).
export function filePreviewUrl(id: string): string {
	return `/api/files/${encodeURIComponent(id)}/preview`;
}

export function fileDownloadUrl(id: string): string {
	return `/api/files/${encodeURIComponent(id)}/download`;
}

/** Download URL served with an inline disposition, for the in-app viewer's
 * <img>/<video>/<iframe> frames (attachment would force a download there). */
export function fileInlineUrl(id: string): string {
	return `/api/files/${encodeURIComponent(id)}/download?disposition=inline`;
}

export function createFileShareLink(
	fileId: string,
	label = '',
	password = ''
): Promise<{ share_link: ShareLink }> {
	return request(`/api/files/${encodeURIComponent(fileId)}/share-links`, {
		method: 'POST',
		body: { label, password }
	});
}

export function createFolderShareLink(
	folderId: string,
	label = '',
	password = ''
): Promise<{ share_link: ShareLink }> {
	return request(`/api/folders/${encodeURIComponent(folderId)}/share-links`, {
		method: 'POST',
		body: { label, password }
	});
}

export function listFileShareLinks(fileId: string): Promise<{ share_links: ShareLink[] }> {
	return request(`/api/files/${encodeURIComponent(fileId)}/share-links`);
}

export function listFolderShareLinks(folderId: string): Promise<{ share_links: ShareLink[] }> {
	return request(`/api/folders/${encodeURIComponent(folderId)}/share-links`);
}

/** Every active Share Link the current user owns, newest first. */
export function listAllShareLinks(): Promise<{ share_links: OwnedShareLink[] }> {
	return request('/api/share-links');
}

export function revokeShareLink(id: string): Promise<void> {
	return request(`/api/share-links/${encodeURIComponent(id)}`, { method: 'DELETE' });
}

/** Set, change, or remove (empty string) a Share Link's password. */
export function setShareLinkPassword(id: string, password: string): Promise<void> {
	return request(`/api/share-links/${encodeURIComponent(id)}/password`, {
		method: 'PUT',
		body: { password }
	});
}
