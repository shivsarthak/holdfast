import { waitFor } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';

// The upload manager owns the resumable state machine. We mock the tus wire calls
// and drive real File objects through it, asserting the queue advances, completes,
// and — critically — resumes from the server's offset after an interruption.

const { createUploadSession, fetchUploadOffset, sendChunk, UploadOffsetConflict } = vi.hoisted(
	() => {
		class UploadOffsetConflict extends Error {
			serverOffset: number;
			constructor(serverOffset: number) {
				super('conflict');
				this.serverOffset = serverOffset;
			}
		}
		return {
			createUploadSession: vi.fn(),
			fetchUploadOffset: vi.fn(),
			sendChunk: vi.fn(),
			UploadOffsetConflict
		};
	}
);

vi.mock('$lib/api/uploads', () => ({
	// Tiny chunk so a 10-byte file exercises multiple PATCHes and resume.
	CHUNK_SIZE: 4,
	createUploadSession,
	fetchUploadOffset,
	sendChunk,
	UploadOffsetConflict
}));

import { UploadManager } from './uploads.svelte';

function fileOf(size: number, name = 'data.bin'): File {
	return new File([new Uint8Array(size)], name, { type: 'application/octet-stream' });
}

beforeEach(() => {
	vi.clearAllMocks();
	createUploadSession.mockResolvedValue('/api/uploads/abc');
});

describe('UploadManager', () => {
	it('queues, uploads chunk-by-chunk, and completes', async () => {
		fetchUploadOffset.mockResolvedValue(0);
		// 10 bytes at CHUNK_SIZE 4 → offsets 4, 8, then 10 with the file id.
		sendChunk
			.mockResolvedValueOnce({ offset: 4, fileId: null })
			.mockResolvedValueOnce({ offset: 8, fileId: null })
			.mockResolvedValueOnce({ offset: 10, fileId: 'file-1' });

		const manager = new UploadManager();
		const completed = vi.fn();
		manager.onComplete(completed);

		manager.enqueue([fileOf(10)], 'folder-1');

		await waitFor(() => expect(manager.items[0].status).toBe('done'));

		const item = manager.items[0];
		expect(item.uploaded).toBe(10);
		expect(sendChunk).toHaveBeenCalledTimes(3);
		expect(completed).toHaveBeenCalledWith(expect.objectContaining({ id: item.id }), 'file-1');
	});

	it('completes a zero-byte file with a single empty PATCH', async () => {
		fetchUploadOffset.mockResolvedValue(0);
		sendChunk.mockResolvedValueOnce({ offset: 0, fileId: 'file-empty' });

		const manager = new UploadManager();
		manager.enqueue([fileOf(0, 'empty.txt')], 'folder-1');

		await waitFor(() => expect(manager.items[0].status).toBe('done'));
		expect(sendChunk).toHaveBeenCalledTimes(1);
	});

	it('pauses an in-flight upload and resumes from the server offset', async () => {
		// First run: HEAD says 0; the first PATCH hangs until the pause aborts it.
		// Second run (resume): HEAD reports 4 (the server kept a partial chunk), and
		// the upload finishes from there.
		fetchUploadOffset.mockResolvedValueOnce(0).mockResolvedValueOnce(4);

		const sentOffsets: number[] = [];
		let released = false;
		sendChunk.mockImplementation(
			(_url: string, offset: number, _chunk: Blob, signal: AbortSignal) => {
				sentOffsets.push(offset);
				if (offset === 0 && !released) {
					// First chunk hangs until the pause aborts it.
					released = true;
					return new Promise((_resolve, reject) => {
						signal.addEventListener('abort', () =>
							reject(new DOMException('aborted', 'AbortError'))
						);
					});
				}
				return Promise.resolve({ offset: 10, fileId: 'file-2' });
			}
		);

		const manager = new UploadManager();
		manager.enqueue([fileOf(10)], 'folder-1');
		const id = manager.items[0].id;

		await waitFor(() => expect(sendChunk).toHaveBeenCalledTimes(1));

		manager.pause(id);
		await waitFor(() => expect(manager.items[0].status).toBe('paused'));

		manager.resume(id);
		await waitFor(() => expect(manager.items[0].status).toBe('done'));

		expect(fetchUploadOffset).toHaveBeenCalledTimes(2);
		// The resumed PATCH started at the server's offset (4), not from scratch.
		expect(sentOffsets).toContain(4);
		expect(manager.items[0].uploaded).toBe(10);
	});

	it('cancels an upload, removing it from the queue', async () => {
		fetchUploadOffset.mockResolvedValue(0);
		sendChunk.mockImplementation((_u, _o, _c, signal: AbortSignal) => {
			return new Promise((_resolve, reject) => {
				signal.addEventListener('abort', () => reject(new DOMException('aborted', 'AbortError')));
			});
		});

		const manager = new UploadManager();
		manager.enqueue([fileOf(10)], 'folder-1');
		const id = manager.items[0].id;

		await waitFor(() => expect(manager.items[0].status).toBe('uploading'));
		manager.cancel(id);

		expect(manager.items).toHaveLength(0);
	});
});
