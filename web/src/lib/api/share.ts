import { request } from './client';
import type { SharedFileResponse, SharedFolderResponse } from './types';

// Anonymous Share Link access. Possession of the token IS the grant — these
// endpoints need no session, so the public share page works signed out. The
// backend answers 404 for unknown/revoked links, 410 when the link is live
// but its target sits in the Trash, and 401 when the link is password
// protected and not yet unlocked; callers branch on ApiError.status.

export function resolveShareLink(
	token: string
): Promise<SharedFileResponse | SharedFolderResponse> {
	return request(`/api/share-links/${encodeURIComponent(token)}`);
}

/** Trade a password for the link's HttpOnly unlock cookie. Resolves on
 * success; throws ApiError 401 for a wrong password. The cookie rides along
 * on every later share request, including plain download/preview URLs. */
export function unlockShareLink(token: string, password: string): Promise<void> {
	return request(`/api/share-links/${encodeURIComponent(token)}/unlock`, {
		method: 'POST',
		body: { password }
	});
}

export function listSharedFolder(
	token: string,
	folderId: string,
	fileCursor?: string
): Promise<SharedFolderResponse> {
	const cursor = fileCursor ? `?file_cursor=${encodeURIComponent(fileCursor)}` : '';
	return request(
		`/api/share-links/${encodeURIComponent(token)}/folders/${encodeURIComponent(folderId)}${cursor}`
	);
}

/** Direct download URL for a file within a shared file or folder link. */
export function sharedFileDownloadUrl(token: string, fileId: string): string {
	return `/api/share-links/${encodeURIComponent(token)}/files/${encodeURIComponent(fileId)}/download`;
}

/** Inline-disposition download URL for the share page's media viewer. The
 * backend only honors inline for its safe allowlist (images, video, audio,
 * PDF — never SVG/HTML); everything else stays an attachment. */
export function sharedFileInlineUrl(token: string, fileId: string): string {
	return `${sharedFileDownloadUrl(token, fileId)}?disposition=inline`;
}

/** Thumbnail URL for a file within a shared link. Same token-scoped grant as
 * the download; serves only pre-generated previews (404 until one exists). */
export function sharedFilePreviewUrl(token: string, fileId: string): string {
	return `/api/share-links/${encodeURIComponent(token)}/files/${encodeURIComponent(fileId)}/preview`;
}
