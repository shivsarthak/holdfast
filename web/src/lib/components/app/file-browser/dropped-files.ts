// Recursively expands an OS drag-and-drop payload into a flat list of File
// objects, walking any dragged directories via the (non-standard but
// universally supported) webkitGetAsEntry API. Files pulled out of a
// directory get `webkitRelativePath` defined on them to match what a
// `webkitdirectory` <input> selection would produce, so the rest of the
// upload pipeline (see uploads.svelte.ts) doesn't need to know whether a
// file came from a picker or a folder drop.

function readAllEntries(reader: FileSystemDirectoryReader): Promise<FileSystemEntry[]> {
	return new Promise((resolve, reject) => {
		const all: FileSystemEntry[] = [];
		const readBatch = () => {
			reader.readEntries((batch) => {
				if (batch.length === 0) {
					resolve(all);
					return;
				}
				// readEntries only returns one batch per call (Chrome caps it around
				// 100 entries), so keep calling until it returns empty.
				all.push(...batch);
				readBatch();
			}, reject);
		};
		readBatch();
	});
}

function fileFromEntry(entry: FileSystemFileEntry): Promise<File> {
	return new Promise((resolve, reject) => entry.file(resolve, reject));
}

/** Set `webkitRelativePath` on a File pulled out of a dropped directory entry.
 * The property is browser-set and read-only on input-derived files, but
 * configurable on a File we constructed ourselves from a drag entry. */
function withRelativePath(file: File, relativePath: string): File {
	Object.defineProperty(file, 'webkitRelativePath', {
		value: relativePath,
		configurable: true,
		enumerable: true
	});
	return file;
}

async function walkEntry(entry: FileSystemEntry, out: File[]): Promise<void> {
	if (entry.isFile) {
		const file = await fileFromEntry(entry as FileSystemFileEntry);
		// fullPath is rooted at the drag origin with a leading slash, e.g.
		// "/Photos/2024/beach.jpg" — trim it to match webkitRelativePath's shape.
		out.push(withRelativePath(file, entry.fullPath.replace(/^\/+/, '')));
		return;
	}
	if (entry.isDirectory) {
		const reader = (entry as FileSystemDirectoryEntry).createReader();
		const children = await readAllEntries(reader);
		for (const child of children) {
			await walkEntry(child, out);
		}
	}
}

/** Expand a drop's items into a flat File list, recursing into any dragged
 * directories. Falls back to `dataTransfer.files` (no folder support) in
 * browsers without `webkitGetAsEntry`. Must be called synchronously from the
 * `drop` handler — `webkitGetAsEntry()` is only valid before the handler
 * yields, so entries are captured up front and only the recursive walk (over
 * those already-captured entries) is async. */
export async function expandDroppedFiles(dataTransfer: DataTransfer): Promise<File[]> {
	const items = Array.from(dataTransfer.items);
	const entries = items
		.map((item) => (item.kind === 'file' && item.webkitGetAsEntry ? item.webkitGetAsEntry() : null))
		.filter((entry): entry is FileSystemEntry => entry !== null);

	if (entries.length === 0) {
		return Array.from(dataTransfer.files);
	}

	const out: File[] = [];
	for (const entry of entries) {
		await walkEntry(entry, out);
	}
	return out;
}
