// tus 1.0.0 resumable-upload client for the Holdfast backend
// (see internal/server/uploads.go). These are deliberately low-level: the JSON
// `request` wrapper doesn't fit here because tus speaks in headers, raw binary
// bodies, and 2xx responses with no body — so each call is a hand-rolled fetch
// that carries the session cookie (`credentials: 'include'`) same-origin.
//
// The upload manager (`$lib/stores/uploads.svelte.ts`) drives these; nothing
// else should call them directly.

import { ApiError } from './client';

const TUS_VERSION = '1.0.0';

/** Chunk size for PATCH bodies: large enough to keep request overhead low, small
 * enough that a paused/interrupted upload loses at most one chunk and progress
 * advances visibly. Memory stays flat — only one chunk is sliced at a time. */
export const CHUNK_SIZE = 4 * 1024 * 1024;

/** Thrown when the server's offset disagrees with ours (HTTP 409). Carries the
 * authoritative server offset so the caller can re-sync and continue rather than
 * restart. */
export class UploadOffsetConflict extends Error {
	readonly serverOffset: number;
	constructor(serverOffset: number) {
		super('upload offset conflict');
		this.name = 'UploadOffsetConflict';
		this.serverOffset = serverOffset;
	}
}

/** The outcome of a single PATCH: the new confirmed offset, plus the created
 * File id once the final chunk lands (the backend sets `Holdfast-File-ID`). */
export interface ChunkResult {
	offset: number;
	/** Present only on the chunk that completes the upload. */
	fileId: string | null;
}

/** Base64 that survives non-Latin-1 file names/types (btoa alone throws on them). */
function encodeMetadataValue(value: string): string {
	const bytes = new TextEncoder().encode(value);
	let binary = '';
	for (const byte of bytes) binary += String.fromCharCode(byte);
	return btoa(binary);
}

function encodeMetadata(file: File, relativePath: string): string {
	const filetype = file.type || 'application/octet-stream';
	const parts = [
		`filename ${encodeMetadataValue(file.name)}`,
		`filetype ${encodeMetadataValue(filetype)}`
	];
	if (relativePath) parts.push(`relativePath ${encodeMetadataValue(relativePath)}`);
	return parts.join(',');
}

async function messageFor(response: Response): Promise<string> {
	try {
		const data = await response.clone().json();
		if (data && typeof data.error === 'string') return data.error;
	} catch {
		// Non-JSON error body — fall through to the status text.
	}
	return response.statusText || `request failed (${response.status})`;
}

/**
 * Create an upload session in `folderId` for `file`. `relativePath` is the
 * directory portion of a folder upload (e.g. "Photos/2024" for a file at
 * "Photos/2024/beach.jpg"), or an empty string for a plain file upload; the
 * backend creates any missing subfolders and targets the leaf folder.
 * Returns the same-origin path of the created resource (the `Location`
 * header, reduced to its pathname so it works behind the cookie regardless
 * of the backend's external base URL).
 */
export async function createUploadSession(
	folderId: string,
	file: File,
	relativePath: string,
	signal: AbortSignal
): Promise<string> {
	const response = await fetch(`/api/folders/${encodeURIComponent(folderId)}/uploads`, {
		method: 'POST',
		credentials: 'include',
		signal,
		headers: {
			'Tus-Resumable': TUS_VERSION,
			'Upload-Length': String(file.size),
			'Upload-Metadata': encodeMetadata(file, relativePath)
		}
	});
	if (!response.ok) throw new ApiError(response.status, await messageFor(response));

	const location = response.headers.get('Location');
	if (!location) throw new Error('upload session response is missing a Location header');
	// The backend may return an absolute URL (built from its external base URL);
	// reduce it to a same-origin path so the session cookie always applies.
	return new URL(location, window.location.origin).pathname;
}

/** Ask the server for the confirmed offset of an existing upload — the source of
 * truth when resuming, since a paused mid-chunk PATCH may have landed partially. */
export async function fetchUploadOffset(uploadUrl: string, signal: AbortSignal): Promise<number> {
	const response = await fetch(uploadUrl, {
		method: 'HEAD',
		credentials: 'include',
		signal,
		headers: { 'Tus-Resumable': TUS_VERSION }
	});
	if (!response.ok) throw new ApiError(response.status, await messageFor(response));
	return Number(response.headers.get('Upload-Offset') ?? '0');
}

/** Send one chunk starting at `offset`. On a 409 the server's offset wins and is
 * surfaced as {@link UploadOffsetConflict} so the caller re-syncs and retries. */
export async function sendChunk(
	uploadUrl: string,
	offset: number,
	chunk: Blob,
	signal: AbortSignal
): Promise<ChunkResult> {
	const response = await fetch(uploadUrl, {
		method: 'PATCH',
		credentials: 'include',
		signal,
		headers: {
			'Tus-Resumable': TUS_VERSION,
			'Upload-Offset': String(offset),
			'Content-Type': 'application/offset+octet-stream'
		},
		body: chunk
	});

	if (response.status === 409) {
		throw new UploadOffsetConflict(Number(response.headers.get('Upload-Offset') ?? offset));
	}
	if (!response.ok) throw new ApiError(response.status, await messageFor(response));

	return {
		offset: Number(response.headers.get('Upload-Offset') ?? offset),
		fileId: response.headers.get('Holdfast-File-ID')
	};
}
