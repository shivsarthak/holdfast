// App-wide upload manager: a single reactive queue that drives resumable tus
// uploads and backs the floating transfer tray. It lives at module scope (one
// instance, `uploads`) so uploads started on the Files page keep running and
// stay visible in the tray while the user navigates between folders.
//
// The tus wire mechanics live in `$lib/api/uploads`; this file owns the state
// machine: queueing, bounded concurrency, pause/resume, retry with backoff, and
// notifying subscribers when a file finishes so the listing can refresh without
// a full reload.

import {
	CHUNK_SIZE,
	createUploadSession,
	fetchUploadOffset,
	sendChunk,
	UploadOffsetConflict
} from '$lib/api/uploads';

export type UploadStatus = 'queued' | 'uploading' | 'paused' | 'error' | 'done' | 'canceled';

/** The reactive, presentational view of one upload — everything the tray needs
 * and nothing it doesn't. The underlying `File` and abort controller are held
 * off to the side so the state stays a plain serialisable shape. */
export interface UploadItem {
	id: string;
	name: string;
	/** MIME type reported by the browser, for the file-kind icon. */
	contentType: string;
	/** Total size in bytes. */
	size: number;
	/** Bytes the server has confirmed. */
	uploaded: number;
	status: UploadStatus;
	/** Destination folder id. */
	folderId: string;
	/** Directory portion of a folder upload (e.g. "Photos/2024"), or '' for a
	 * plain file. The backend creates any missing subfolders under `folderId`
	 * and uploads land in the resulting leaf folder. */
	relativePath: string;
	/** Human-readable failure reason, set only in the `error` state. */
	error?: string;
}

/** Directory portion of `file.webkitRelativePath` (e.g. "Photos/2024" for
 * "Photos/2024/beach.jpg"), or '' when the file wasn't picked/dropped as part
 * of a folder. Both the `webkitdirectory` file input and the folder
 * drag-and-drop handler set this property on the `File` objects they hand
 * off — the input natively, the drop handler by defining it explicitly. */
function directoryPathOf(file: File): string {
	const relativePath = (file as File & { webkitRelativePath?: string }).webkitRelativePath;
	if (!relativePath) return '';
	const segments = relativePath.split('/');
	segments.pop();
	return segments.join('/');
}

/** Notified once per file the moment it completes, so the current folder can be
 * refreshed. `fileId` is the backend File id (the upload may have been
 * auto-renamed on collision, so callers re-list rather than trust a local name). */
export type CompleteHandler = (item: UploadItem, fileId: string) => void;

const MAX_CONCURRENT = 2;
const MAX_RETRIES = 4;

/** Terminal states never get restarted by the queue pump. */
function isActiveStatus(status: UploadStatus): boolean {
	return status === 'queued' || status === 'uploading';
}

function backoffDelay(attempt: number): number {
	// 0.5s, 1s, 2s, 4s — capped. Enough to ride out a brief network blip.
	return Math.min(500 * 2 ** (attempt - 1), 8000);
}

/** Resolve after `ms`, or reject early if `signal` aborts (so a pause during a
 * retry backoff takes effect immediately instead of waiting it out). */
function abortableDelay(ms: number, signal: AbortSignal): Promise<void> {
	return new Promise((resolve, reject) => {
		if (signal.aborted) return reject(signal.reason);
		const timer = setTimeout(() => {
			signal.removeEventListener('abort', onAbort);
			resolve();
		}, ms);
		const onAbort = () => {
			clearTimeout(timer);
			reject(signal.reason);
		};
		signal.addEventListener('abort', onAbort, { once: true });
	});
}

export class UploadManager {
	/** The reactive queue rendered by the tray, newest last. */
	items = $state<UploadItem[]>([]);

	// Off-band, deliberately NON-reactive per-upload bookkeeping keyed by item id.
	// Only `items` drives the UI; these hold File handles, abort controllers, and
	// in-flight tracking that the tray never renders, so plain Map/Set is correct.
	/* eslint-disable svelte/prefer-svelte-reactivity -- intentionally non-reactive; see above */
	#files = new Map<string, File>();
	#controllers = new Map<string, AbortController>();
	#uploadUrls = new Map<string, string>();
	#active = new Set<string>();
	#completeHandlers = new Set<CompleteHandler>();
	/* eslint-enable svelte/prefer-svelte-reactivity */

	/** Files currently uploading or waiting — drives the tray badge and beforeunload. */
	get activeCount(): number {
		return this.items.filter((item) => isActiveStatus(item.status)).length;
	}

	get hasItems(): boolean {
		return this.items.length > 0;
	}

	/** Aggregate progress (0–1) across every non-terminal upload, size-weighted. */
	get overallProgress(): number {
		const live = this.items.filter((item) => item.status !== 'canceled' && item.status !== 'error');
		const total = live.reduce((sum, item) => sum + item.size, 0);
		if (total === 0) return live.length > 0 ? 1 : 0;
		const done = live.reduce((sum, item) => sum + item.uploaded, 0);
		return done / total;
	}

	/** Queue `files` for upload into `folderId` and start pumping the queue. */
	enqueue(files: Iterable<File>, folderId: string): void {
		for (const file of files) {
			const id = crypto.randomUUID();
			this.#files.set(id, file);
			this.items.push({
				id,
				name: file.name,
				contentType: file.type || 'application/octet-stream',
				size: file.size,
				uploaded: 0,
				status: 'queued',
				folderId,
				relativePath: directoryPathOf(file)
			});
		}
		this.#pump();
	}

	pause(id: string): void {
		const item = this.#itemById(id);
		if (!item || (item.status !== 'uploading' && item.status !== 'queued')) return;
		this.#abort(id);
		item.status = 'paused';
	}

	resume(id: string): void {
		const item = this.#itemById(id);
		if (!item || (item.status !== 'paused' && item.status !== 'error')) return;
		item.error = undefined;
		item.status = 'queued';
		this.#pump();
	}

	cancel(id: string): void {
		const item = this.#itemById(id);
		if (!item) return;
		this.#abort(id);
		// Drop the item entirely — a canceled upload leaves no trace in the tray.
		// The server's temp session is abandoned; it holds no File row yet.
		this.#files.delete(id);
		this.#uploadUrls.delete(id);
		this.items = this.items.filter((entry) => entry.id !== id);
		this.#pump();
	}

	/** Retry a failed upload from wherever the server left off. */
	retry(id: string): void {
		this.resume(id);
	}

	/** Remove finished/failed/canceled rows, leaving only in-flight uploads. */
	clearFinished(): void {
		const stale = this.items.filter(
			(item) => !isActiveStatus(item.status) && item.status !== 'paused'
		);
		for (const item of stale) {
			this.#files.delete(item.id);
			this.#uploadUrls.delete(item.id);
		}
		this.items = this.items.filter(
			(item) => isActiveStatus(item.status) || item.status === 'paused'
		);
	}

	/** Subscribe to completions; returns an unsubscribe function. */
	onComplete(handler: CompleteHandler): () => void {
		this.#completeHandlers.add(handler);
		return () => this.#completeHandlers.delete(handler);
	}

	// --- internals -----------------------------------------------------------

	#itemById(id: string): UploadItem | undefined {
		return this.items.find((item) => item.id === id);
	}

	#abort(id: string): void {
		const controller = this.#controllers.get(id);
		if (controller) {
			controller.abort();
			this.#controllers.delete(id);
		}
		this.#active.delete(id);
	}

	/** Start queued uploads until the concurrency limit is reached. */
	#pump(): void {
		if (this.#active.size >= MAX_CONCURRENT) return;
		for (const item of this.items) {
			if (this.#active.size >= MAX_CONCURRENT) break;
			if (item.status === 'queued' && !this.#active.has(item.id)) {
				this.#start(item.id);
			}
		}
	}

	#start(id: string): void {
		const item = this.#itemById(id);
		const file = this.#files.get(id);
		if (!item || !file) return;

		const controller = new AbortController();
		this.#controllers.set(id, controller);
		this.#active.add(id);
		item.status = 'uploading';

		void this.#run(id, file, controller.signal).finally(() => {
			this.#active.delete(id);
			this.#controllers.delete(id);
			this.#pump();
		});
	}

	async #run(id: string, file: File, signal: AbortSignal): Promise<void> {
		let attempt = 0;
		while (true) {
			try {
				const item = this.#itemById(id);
				if (!item) return;

				let uploadUrl = this.#uploadUrls.get(id);
				if (!uploadUrl) {
					uploadUrl = await createUploadSession(item.folderId, file, item.relativePath, signal);
					this.#uploadUrls.set(id, uploadUrl);
				}

				// Always trust the server's offset when (re)starting a run — a paused
				// mid-chunk PATCH may have persisted partially, so this is the only
				// safe basis for resuming.
				let offset = await fetchUploadOffset(uploadUrl, signal);
				this.#setUploaded(id, offset);
				this.#setStatus(id, 'uploading');

				// do/while so a zero-byte file still sends one empty PATCH, which is
				// what completes it server-side.
				do {
					if (signal.aborted) return;
					const chunk = file.slice(offset, Math.min(offset + CHUNK_SIZE, file.size));
					const result = await sendChunk(uploadUrl, offset, chunk, signal);
					offset = result.offset;
					this.#setUploaded(id, offset);
					if (result.fileId) {
						this.#finish(id, result.fileId);
						return;
					}
				} while (offset < file.size);

				return;
			} catch (error) {
				if (signal.aborted) return; // paused or canceled — leave state as-is

				if (error instanceof UploadOffsetConflict) {
					// Server offset wins; the loop re-HEADs and continues. Doesn't
					// count against the retry budget — it's expected after an
					// interruption, not a failure.
					continue;
				}

				attempt += 1;
				if (attempt > MAX_RETRIES) {
					this.#fail(id, error);
					return;
				}
				try {
					await abortableDelay(backoffDelay(attempt), signal);
				} catch {
					return; // aborted during backoff
				}
			}
		}
	}

	#setUploaded(id: string, uploaded: number): void {
		const item = this.#itemById(id);
		if (item) item.uploaded = uploaded;
	}

	#setStatus(id: string, status: UploadStatus): void {
		const item = this.#itemById(id);
		if (item) item.status = status;
	}

	#finish(id: string, fileId: string): void {
		const item = this.#itemById(id);
		if (!item) return;
		item.uploaded = item.size;
		item.status = 'done';
		this.#files.delete(id);
		for (const handler of this.#completeHandlers) handler({ ...item }, fileId);
	}

	#fail(id: string, error: unknown): void {
		const item = this.#itemById(id);
		if (!item) return;
		item.status = 'error';
		item.error = error instanceof Error ? error.message : 'Upload failed.';
	}
}

export const uploads = new UploadManager();
