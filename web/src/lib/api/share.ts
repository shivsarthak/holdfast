import { request } from './client';
import type { SharedFileResponse, SharedFolderResponse } from './types';

// Anonymous Share Link access. Possession of the token IS the grant — these
// endpoints need no session, so the public share page works signed out. The
// backend answers 404 for unknown/revoked links and 410 when the link is live
// but its target sits in the Trash; callers branch on ApiError.status.

export function resolveShareLink(
	token: string
): Promise<SharedFileResponse | SharedFolderResponse> {
	return request(`/api/share-links/${encodeURIComponent(token)}`);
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
