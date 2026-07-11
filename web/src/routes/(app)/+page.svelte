<script lang="ts">
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { browser } from '$app/environment';
	import { onMount } from 'svelte';
	import { MediaQuery, SvelteSet } from 'svelte/reactivity';
	import AppHeader from '$lib/components/app/app-header.svelte';
	import * as Empty from '$lib/components/ui/empty';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu';
	import { Button } from '$lib/components/ui/button';
	import { Skeleton } from '$lib/components/ui/skeleton';
	import { Separator } from '$lib/components/ui/separator';
	import ViewToggle, { type FileView } from '$lib/components/app/file-browser/view-toggle.svelte';
	import NewFolderDialog from '$lib/components/app/file-browser/new-folder-dialog.svelte';
	import UploadButton from '$lib/components/app/file-browser/upload-button.svelte';
	import FolderCard from '$lib/components/app/file-browser/folder-card.svelte';
	import FileCard from '$lib/components/app/file-browser/file-card.svelte';
	import FileList, {
		type FileSortKey,
		type SortDir
	} from '$lib/components/app/file-browser/file-list.svelte';
	import RenameDialog, {
		type RenameTarget
	} from '$lib/components/app/file-browser/rename-dialog.svelte';
	import FolderPickerDialog, {
		type PickerRequest
	} from '$lib/components/app/file-browser/folder-picker-dialog.svelte';
	import ShareDialog, {
		type ShareTarget
	} from '$lib/components/app/file-browser/share-dialog.svelte';
	import { ITEMS_DRAG_TYPE, type DragPayload } from '$lib/components/app/file-browser/dnd';
	import { expandDroppedFiles } from '$lib/components/app/file-browser/dropped-files';
	import FileThumbnail from '$lib/components/app/file-browser/file-thumbnail.svelte';
	import FilePreview from '$lib/components/app/file-browser/file-preview.svelte';
	import { fileKind } from '$lib/components/app/file-browser/file-kind';
	import { formatBytes, formatDate, formatDateTime } from '$lib/format';
	import { ROOT_LABEL, folderLabel } from '$lib/labels';
	import {
		api,
		type Folder,
		type FolderContents,
		type ListedFile,
		type OperationItems
	} from '$lib/api';
	import { session } from '$lib/stores/session.svelte';
	import { uploads } from '$lib/stores/uploads.svelte';
	import { toast } from 'svelte-sonner';
	import FolderIcon from '@lucide/svelte/icons/folder';
	import FolderOpenIcon from '@lucide/svelte/icons/folder-open';
	import FolderInputIcon from '@lucide/svelte/icons/folder-input';
	import PencilIcon from '@lucide/svelte/icons/pencil';
	import CopyIcon from '@lucide/svelte/icons/copy';
	import Trash2Icon from '@lucide/svelte/icons/trash-2';
	import XIcon from '@lucide/svelte/icons/x';
	import ArrowUpDownIcon from '@lucide/svelte/icons/arrow-up-down';
	import UploadCloudIcon from '@lucide/svelte/icons/upload-cloud';
	import EyeIcon from '@lucide/svelte/icons/eye';
	import Link2Icon from '@lucide/svelte/icons/link-2';
	import DownloadIcon from '@lucide/svelte/icons/download';

	type Crumb = { label: string; href?: string; dropId?: string };
	type BrowserItem = { type: 'file'; file: ListedFile } | { type: 'folder'; folder: Folder };

	// The folder in view is driven by the ?folder= query param so the location is
	// deep-linkable and survives a refresh; with no param we show the user's root.
	const currentFolderId = $derived(page.url.searchParams.get('folder') ?? session.rootFolderId);

	let contents = $state<FolderContents | null>(null);
	let loadError = $state<string | null>(null);
	let loadedId = $state<string | null>(null);

	// View preference persists across sessions; grid is the default.
	let view = $state<FileView>(
		browser && localStorage.getItem('holdfast:view') === 'list' ? 'list' : 'grid'
	);
	$effect(() => {
		if (browser) localStorage.setItem('holdfast:view', view);
	});

	let sortKey = $state<FileSortKey>('name');
	let sortDir = $state<SortDir>('asc');

	// The staggered tile entrance plays once, on the first folder shown this
	// visit. Replaying it on every navigation would tax the most repeated
	// action; the flag flips after the animation window so in-flight tiles
	// finish undisturbed.
	let entrancePlayed = $state(false);
	$effect(() => {
		if (!contents || entrancePlayed) return;
		const timer = setTimeout(() => (entrancePlayed = true), 700);
		return () => clearTimeout(timer);
	});

	// Guards every async listing update: navigating (or refreshing) bumps the
	// sequence, and stale fetches — including file pages still streaming in for
	// a folder we've left — see the mismatch and drop their result.
	let loadSequence = 0;

	// Folders larger than one server page stream their files in across
	// requests; each page grows the same listing in place.
	function mergeFilePage(current: FolderContents, filePage: FolderContents): FolderContents {
		return {
			...current,
			files: [...current.files, ...filePage.files],
			shared_file_ids: [...current.shared_file_ids, ...filePage.shared_file_ids],
			next_file_cursor: filePage.next_file_cursor
		};
	}

	async function load(id: string) {
		loadError = null;
		const seq = ++loadSequence;
		try {
			const first = await api.getFolder(id);
			if (seq !== loadSequence) return;
			// The first page paints immediately — for folders up to one server
			// page (the overwhelmingly common case) it is the whole folder and
			// nothing more happens. Larger folders keep loading in the
			// background, appending files as pages arrive.
			contents = first;
			loadedId = id;
			await api.forEachRemainingFilePage(
				first,
				(cursor) => api.getFolder(id, cursor),
				(filePage) => {
					if (seq !== loadSequence || !contents) return false;
					contents = mergeFilePage(contents, filePage);
					return true;
				}
			);
		} catch (error) {
			if (seq !== loadSequence) return;
			contents = null;
			loadError = error instanceof Error ? error.message : 'Could not load this folder.';
		}
	}

	// Reload whenever the target folder changes (navigation, or the root id
	// resolving once the session settles). Reset to the loading state first so
	// the skeleton — not the previous folder — shows during the fetch. Selection
	// belongs to a folder, so navigating away discards it.
	$effect(() => {
		const id = currentFolderId;
		if (!id || id === loadedId) return;
		contents = null;
		clearSelection();
		renderLimit = RENDER_CHUNK;
		load(id);
	});

	function open(folderId: string) {
		goto(`/?folder=${encodeURIComponent(folderId)}`);
	}

	function retry() {
		if (currentFolderId) load(currentFolderId);
	}

	// Re-fetch the folder in place (no skeleton flash) so a completed upload or
	// file operation shows its real, possibly auto-renamed, server state without
	// a full reload. A refresh failure keeps the current view rather than
	// blanking it.
	async function refresh() {
		const id = currentFolderId;
		if (!id) return;
		const seq = ++loadSequence;
		try {
			// Assemble the complete listing off-screen, then swap once — a
			// paged folder must not visibly shrink to its first page mid-refresh.
			let full = await api.getFolder(id);
			await api.forEachRemainingFilePage(
				full,
				(cursor) => api.getFolder(id, cursor),
				(filePage) => {
					full = mergeFilePage(full, filePage);
					return seq === loadSequence;
				}
			);
			if (seq !== loadSequence) return;
			contents = full;
		} catch {
			if (seq !== loadSequence) return;
			// Keep showing what we have rather than blanking the view, but say
			// so — a silently stale listing would misreport what just happened.
			toast.error('Couldn’t refresh this folder. Showing the last loaded state.');
		}
	}

	// Coalesce a burst of completions (a multi-file drop) into one re-fetch.
	let refreshTimer: ReturnType<typeof setTimeout> | null = null;
	function scheduleRefresh() {
		if (refreshTimer) return;
		refreshTimer = setTimeout(() => {
			refreshTimer = null;
			refresh();
		}, 200);
	}

	onMount(() =>
		uploads.onComplete((item) => {
			if (item.folderId === currentFolderId) scheduleRefresh();
		})
	);

	// ── Selection ────────────────────────────────────────────────────────────
	// Multi-select is checkbox-driven: clicking names still opens/downloads, so
	// the common path stays untouched. While anything is selected the header
	// actions swap to a bulk-operations bar, and Escape backs out.

	const selectedFiles = new SvelteSet<string>();
	const selectedFolders = new SvelteSet<string>();
	const selectionCount = $derived(selectedFiles.size + selectedFolders.size);

	// Below md the details panel is a fixed overlay that covers most of the
	// list — including the checkboxes being ticked — so there it opens only on
	// an explicit "Show details", never as a side effect of selecting. On
	// desktop the panel is a side column and single-select keeps opening it.
	const isMobile = new MediaQuery('(max-width: 767px)');
	let detailsRequested = $state(false);

	function clearSelection() {
		selectedFiles.clear();
		selectedFolders.clear();
		detailsRequested = false;
	}

	// Shift-click selects the range between the last plainly-toggled item (the
	// anchor) and the clicked one, in display order — folders first, then files,
	// matching how the grid and list lay them out.
	let selectionAnchor = $state<{ type: 'file' | 'folder'; id: string } | null>(null);

	const displayOrder = $derived.by(() => [
		...sortedFolders.map((f) => ({ type: 'folder' as const, id: f.id })),
		...sortedFiles.map((f) => ({ type: 'file' as const, id: f.id }))
	]);

	function selectRange(to: { type: 'file' | 'folder'; id: string }) {
		const fromIdx = selectionAnchor
			? displayOrder.findIndex(
					(i) => i.type === selectionAnchor!.type && i.id === selectionAnchor!.id
				)
			: -1;
		const toIdx = displayOrder.findIndex((i) => i.type === to.type && i.id === to.id);
		if (fromIdx === -1 || toIdx === -1) return false;
		for (const item of displayOrder.slice(Math.min(fromIdx, toIdx), Math.max(fromIdx, toIdx) + 1)) {
			if (item.type === 'file') selectedFiles.add(item.id);
			else selectedFolders.add(item.id);
		}
		return true;
	}

	function toggleFile(id: string, selected: boolean, shift = false) {
		detailsRequested = false;
		if (selected && shift && selectRange({ type: 'file', id })) return;
		if (selected) selectedFiles.add(id);
		else selectedFiles.delete(id);
		selectionAnchor = { type: 'file', id };
	}

	function toggleFolder(id: string, selected: boolean, shift = false) {
		detailsRequested = false;
		if (selected && shift && selectRange({ type: 'folder', id })) return;
		if (selected) selectedFolders.add(id);
		else selectedFolders.delete(id);
		selectionAnchor = { type: 'folder', id };
	}

	/** Show a file's details panel: select just it (menu/context-menu action). */
	function showDetails(id: string) {
		selectedFolders.clear();
		selectedFiles.clear();
		selectedFiles.add(id);
		detailsRequested = true;
	}

	// ── Preview ──────────────────────────────────────────────────────────────
	// Clicking a file opens it full-screen (the file browser's primary gesture);
	// the viewer walks the folder's files in the current sort order.

	let previewFile = $state<ListedFile | null>(null);

	function openPreview(file: ListedFile) {
		previewFile = file;
	}

	function toggleAll(selected: boolean) {
		detailsRequested = false;
		if (!selected || !contents) {
			clearSelection();
			return;
		}
		for (const folder of contents.folders) selectedFolders.add(folder.id);
		for (const file of contents.files) selectedFiles.add(file.id);
	}

	/** The selected ids resolved to their listed objects (for names in toasts). */
	function selectionItems(): { files: ListedFile[]; folders: Folder[] } {
		return {
			files: (contents?.files ?? []).filter((f) => selectedFiles.has(f.id)),
			folders: (contents?.folders ?? []).filter((f) => selectedFolders.has(f.id))
		};
	}

	function onKeydown(event: KeyboardEvent) {
		// Any open overlay — dialog, menu, the preview — owns the keyboard.
		// Focus is trapped inside overlays, so the event target tells us.
		const target = event.target instanceof HTMLElement ? event.target : null;
		const inOverlay =
			previewFile ||
			renameTarget ||
			pickerRequest ||
			shareTarget ||
			target?.closest('[role="dialog"], [role="menu"], [role="alertdialog"]');

		if ((event.metaKey || event.ctrlKey) && event.key === 'a') {
			// ⌘A selects the folder's contents — unless typing in a field.
			if (inOverlay || target?.closest('input, textarea, [contenteditable="true"]')) return;
			event.preventDefault();
			toggleAll(true);
			return;
		}

		if (event.key !== 'Escape') return;
		if (inOverlay || selectionCount === 0) return;
		clearSelection();
	}

	// ── Share ────────────────────────────────────────────────────────────────

	let shareTarget = $state<ShareTarget | null>(null);

	// ── Rename ───────────────────────────────────────────────────────────────

	let renameTarget = $state<RenameTarget | null>(null);

	function onRenamed(target: RenameTarget, newName: string) {
		// Patch the listing in place — renames are metadata-only and instant.
		if (!contents) return;
		if (target.type === 'file') {
			contents = {
				...contents,
				files: contents.files.map((f) => (f.id === target.file.id ? { ...f, name: newName } : f))
			};
		} else {
			contents = {
				...contents,
				folders: contents.folders.map((f) =>
					f.id === target.folder.id ? { ...f, name: newName } : f
				)
			};
		}
	}

	// ── Move & copy (picker) ─────────────────────────────────────────────────

	let pickerRequest = $state<PickerRequest | null>(null);

	function requestMove(item: BrowserItem) {
		if (!currentFolderId) return;
		pickerRequest = {
			op: 'move',
			files: item.type === 'file' ? [item.file] : [],
			folders: item.type === 'folder' ? [item.folder] : [],
			sourceFolderId: currentFolderId
		};
	}

	function requestCopy(file: ListedFile) {
		if (!currentFolderId) return;
		pickerRequest = { op: 'copy', files: [file], folders: [], sourceFolderId: currentFolderId };
	}

	function moveSelection() {
		if (!currentFolderId) return;
		const { files, folders } = selectionItems();
		pickerRequest = { op: 'move', files, folders, sourceFolderId: currentFolderId };
	}

	function copySelection() {
		if (!currentFolderId) return;
		// The bulk Copy button is disabled while folders are selected.
		pickerRequest = {
			op: 'copy',
			files: selectionItems().files,
			folders: [],
			sourceFolderId: currentFolderId
		};
	}

	// The backend auto-renames on collision and echoes back the landed items;
	// diffing request vs. result is what lets the toast say so out loud instead
	// of leaving the user to wonder why "report.pdf" is now "report (1).pdf".
	function renameNote(
		requested: { files: ListedFile[]; folders: Folder[] },
		result: OperationItems
	): string | null {
		const renamed: string[] = [];
		result.files.forEach((landed, i) => {
			const req = requested.files[i];
			if (req && landed.name !== req.name)
				renamed.push(`“${req.name}” arrived as “${landed.name}”`);
		});
		result.folders.forEach((landed, i) => {
			const req = requested.folders[i];
			if (req && landed.name !== req.name)
				renamed.push(`“${req.name}” arrived as “${landed.name}”`);
		});
		if (renamed.length === 0) return null;
		if (renamed.length === 1) return `${renamed[0]} — a matching name was already there.`;
		return `${renamed.length} items were renamed to avoid clashing with existing names.`;
	}

	function operationToast(
		op: 'move' | 'copy',
		requested: { files: ListedFile[]; folders: Folder[] },
		destName: string,
		result: OperationItems
	) {
		const count = requested.files.length + requested.folders.length;
		const first = requested.files[0] ?? requested.folders[0];
		const what = count === 1 && first ? `“${first.name}”` : `${count} items`;
		const note = renameNote(requested, result);
		toast.success(`${op === 'move' ? 'Moved' : 'Copied'} ${what} to “${destName}”.`, {
			description: note ?? undefined
		});
	}

	function onPickerDone(request: PickerRequest, destination: Folder, result: OperationItems) {
		operationToast(request.op, request, folderLabel(destination), result);
		clearSelection();
		refresh();
	}

	// In-flight guard: rapid clicks on Duplicate would otherwise fan out into
	// unbounded parallel copies of the same file.
	const duplicating = new SvelteSet<string>();

	async function duplicate(file: ListedFile) {
		if (!currentFolderId || duplicating.has(file.id)) return;
		duplicating.add(file.id);
		try {
			const result = await api.copyItems(currentFolderId, { file_ids: [file.id] });
			const copy = result.files[0];
			toast.success(
				copy && copy.name !== file.name
					? `Duplicated as “${copy.name}”.`
					: `Duplicated “${file.name}”.`
			);
			refresh();
		} catch (error) {
			toast.error(error instanceof Error ? error.message : 'Could not duplicate this file.');
		} finally {
			duplicating.delete(file.id);
		}
	}

	// ── Trash (with undo) ────────────────────────────────────────────────────
	// Deleting only moves items to the Trash, so there's no blocking confirm —
	// the toast's Undo restores in one click, and the Trash page remains the
	// safety net. AlertDialog stays reserved for genuinely permanent actions.

	async function trashItems(files: ListedFile[], folders: Folder[]) {
		const results = await Promise.allSettled([
			...files.map((f) => api.deleteFile(f.id)),
			...folders.map((f) => api.deleteFolder(f.id))
		]);
		const fileResults = results.slice(0, files.length);
		const folderResults = results.slice(files.length);
		const trashedFiles = files.filter((_, i) => fileResults[i].status === 'fulfilled');
		const trashedFolders = folders.filter((_, i) => folderResults[i].status === 'fulfilled');
		const failed = results.length - trashedFiles.length - trashedFolders.length;

		const trashedCount = trashedFiles.length + trashedFolders.length;
		if (trashedCount > 0) {
			const first = trashedFiles[0] ?? trashedFolders[0];
			const what = trashedCount === 1 && first ? `“${first.name}”` : `${trashedCount} items`;
			toast.success(`Moved ${what} to Trash.`, {
				action: { label: 'Undo', onClick: () => restoreItems(trashedFiles, trashedFolders) },
				// Higher stakes earn a longer undo window; the Trash page remains
				// the safety net after the toast is gone.
				duration: trashedCount > 1 ? 10_000 : undefined
			});
		}
		if (failed > 0) {
			toast.error(`Couldn't move ${failed} ${failed === 1 ? 'item' : 'items'} to Trash.`);
		}
		clearSelection();
		refresh();
	}

	async function restoreItems(files: ListedFile[], folders: Folder[]) {
		const results = await Promise.allSettled([
			...files.map((f) => api.restoreFile(f.id)),
			...folders.map((f) => api.restoreFolder(f.id))
		]);
		const failed = results.filter((r) => r.status === 'rejected').length;
		if (failed === 0) toast.success('Restored.');
		else toast.error(`Couldn't restore ${failed} ${failed === 1 ? 'item' : 'items'}.`);
		refresh();
	}

	function requestDelete(item: BrowserItem) {
		if (item.type === 'file') trashItems([item.file], []);
		else trashItems([], [item.folder]);
	}

	function deleteSelection() {
		const { files, folders } = selectionItems();
		trashItems(files, folders);
	}

	// ── Drag to move ─────────────────────────────────────────────────────────
	// Dragging an item that's part of the current selection moves the whole
	// selection; dragging an unselected item moves just that one. Folder tiles,
	// folder rows, and ancestor breadcrumbs all accept the drop. The custom
	// MIME type keeps this fully separate from OS-file drag-upload.

	let dragPayload = $state<DragPayload | null>(null);
	const draggedFolderIds = $derived(new Set(dragPayload?.folder_ids ?? []));

	function onDragStartItem(event: DragEvent, item: BrowserItem) {
		const inSelection =
			item.type === 'file' ? selectedFiles.has(item.file.id) : selectedFolders.has(item.folder.id);
		const payload: DragPayload =
			inSelection && selectionCount > 0
				? { file_ids: [...selectedFiles], folder_ids: [...selectedFolders] }
				: item.type === 'file'
					? { file_ids: [item.file.id], folder_ids: [] }
					: { file_ids: [], folder_ids: [item.folder.id] };
		event.dataTransfer?.setData(ITEMS_DRAG_TYPE, JSON.stringify(payload));
		if (event.dataTransfer) event.dataTransfer.effectAllowed = 'move';
		dragPayload = payload;
	}

	function onDragEndItem() {
		dragPayload = null;
	}

	async function dropItems(destinationId: string) {
		const payload = dragPayload;
		dragPayload = null;
		if (!payload || !contents) return;
		// Dropping where the items already live, or a folder onto itself, is a no-op.
		if (destinationId === contents.folder.id) return;
		if (payload.folder_ids.includes(destinationId)) return;

		const requested = {
			files: contents.files.filter((f) => payload.file_ids.includes(f.id)),
			folders: contents.folders.filter((f) => payload.folder_ids.includes(f.id))
		};
		const destination =
			contents.folders.find((f) => f.id === destinationId) ??
			contents.ancestors.find((f) => f.id === destinationId);
		try {
			const result = await api.moveItems(destinationId, payload);
			operationToast('move', requested, destination ? folderLabel(destination) : 'folder', result);
			clearSelection();
			refresh();
		} catch (error) {
			toast.error(error instanceof Error ? error.message : 'Could not move these items.');
		}
	}

	// ── Uploads (drag from OS) ───────────────────────────────────────────────

	function onFolderCreated(folder: Folder) {
		// Optimistically show the new folder without a round-trip.
		if (contents) contents = { ...contents, folders: [...contents.folders, folder] };
	}

	// Drag-and-drop upload over the whole content region. A depth counter tolerates
	// dragenter/leave firing for descendant elements, so the overlay doesn't flicker.
	let dragDepth = $state(0);
	const isDragging = $derived(dragDepth > 0);
	const dropLabel = $derived(contents ? folderLabel(contents.folder) : ROOT_LABEL);

	function draggingFiles(event: DragEvent): boolean {
		return !!event.dataTransfer && Array.from(event.dataTransfer.types).includes('Files');
	}

	function onDragEnter(event: DragEvent) {
		if (!currentFolderId || !draggingFiles(event)) return;
		event.preventDefault();
		dragDepth += 1;
	}

	function onDragOver(event: DragEvent) {
		if (!currentFolderId || !draggingFiles(event)) return;
		event.preventDefault();
		if (event.dataTransfer) event.dataTransfer.dropEffect = 'copy';
	}

	function onDragLeave(event: DragEvent) {
		if (!draggingFiles(event)) return;
		dragDepth = Math.max(0, dragDepth - 1);
	}

	async function onDrop(event: DragEvent) {
		if (!currentFolderId || !draggingFiles(event)) return;
		event.preventDefault();
		dragDepth = 0;
		const dataTransfer = event.dataTransfer;
		const folderId = currentFolderId;
		if (!dataTransfer) return;
		// Captures webkitGetAsEntry() results synchronously before recursing, so
		// dropped folders (not just files) are walked and uploaded with their
		// structure preserved.
		const files = await expandDroppedFiles(dataTransfer);
		if (files.length > 0) uploads.enqueue(files, folderId);
	}

	function hrefFor(folder: Folder): string {
		return folder.parent_id === null ? '/' : `/?folder=${encodeURIComponent(folder.id)}`;
	}

	const crumbs = $derived.by<Crumb[]>(() => {
		if (!contents) return [{ label: ROOT_LABEL }];
		// Ancestors are drop targets: dragging items onto a crumb moves them up.
		const trail = contents.ancestors.map((f) => ({
			label: folderLabel(f),
			href: hrefFor(f),
			dropId: f.id
		}));
		return [...trail, { label: folderLabel(contents.folder) }];
	});

	// Folders always group first and sort by name; a descending name sort from the
	// list header reverses them too, so folders track the active direction.
	const sortedFolders = $derived.by(() => {
		const folders = [...(contents?.folders ?? [])].sort((a, b) => a.name.localeCompare(b.name));
		if (sortKey === 'name' && sortDir === 'desc') folders.reverse();
		return folders;
	});
	const sortedFiles = $derived.by(() => {
		const files = [...(contents?.files ?? [])];
		files.sort((a, b) => {
			// updated_at is ISO-8601, so plain string comparison orders by time.
			const cmp =
				sortKey === 'size'
					? a.size_bytes - b.size_bytes
					: sortKey === 'modified'
						? a.updated_at.localeCompare(b.updated_at)
						: a.name.localeCompare(b.name);
			return sortDir === 'asc' ? cmp : -cmp;
		});
		return files;
	});

	const itemCount = $derived(sortedFolders.length + sortedFiles.length);
	const isEmpty = $derived(contents !== null && itemCount === 0);

	// ── Windowed rendering ───────────────────────────────────────────────────
	// The full listing lives in memory (so select-all, sort, and the preview
	// walker see every file), but mounting thousands of tiles at once is what
	// actually drags the browser. Only a window is rendered; a sentinel below
	// the list extends it well before the user reaches the bottom, so scrolling
	// feels like one continuous folder.

	// ~50 grid rows on a phone, several viewports everywhere — small enough
	// that a low-end device mounts a chunk imperceptibly (~tens of ms), large
	// enough that the sentinel's early trigger keeps scrolling seamless.
	const RENDER_CHUNK = 200;
	let renderLimit = $state(RENDER_CHUNK);
	const visibleFiles = $derived(sortedFiles.slice(0, renderLimit));
	const hasUnrenderedFiles = $derived(sortedFiles.length > renderLimit);

	let renderSentinel = $state<HTMLElement | null>(null);
	$effect(() => {
		// Reading renderLimit re-runs this after every extension: observe()
		// always reports the initial state, so a sentinel that is STILL inside
		// the margin keeps extending — a crossing-only observer would stall.
		void renderLimit;
		const sentinel = renderSentinel;
		if (!sentinel) return;
		const observer = new IntersectionObserver(
			(entries) => {
				if (entries.some((entry) => entry.isIntersecting)) renderLimit += RENDER_CHUNK;
			},
			// Extend two viewports early — the next chunk mounts before the
			// current one runs out, so fast scrolling never hits a visible edge.
			{ rootMargin: '200% 0px' }
		);
		observer.observe(sentinel);
		return () => observer.disconnect();
	});

	// Ids with an active Share Link, for the shared mark on tiles and rows.
	const sharedFolderIds = $derived(new Set(contents?.shared_folder_ids ?? []));
	const sharedFileIds = $derived(new Set(contents?.shared_file_ids ?? []));

	// ── Details panel ────────────────────────────────────────────────────────
	// Exactly one selected item resolves to its listed object for the right-hand
	// details column (xl and up). Zero or many selected hides the panel — the
	// bulk actions bar covers multi-select.

	const detailsItem = $derived.by<BrowserItem | null>(() => {
		if (selectionCount !== 1 || !contents) return null;
		if (selectedFiles.size === 1) {
			const id = [...selectedFiles][0];
			const file = contents.files.find((f) => f.id === id);
			return file ? { type: 'file', file } : null;
		}
		const id = [...selectedFolders][0];
		const folder = contents.folders.find((f) => f.id === id);
		return folder ? { type: 'folder', folder } : null;
	});

	// The item's location as breadcrumb labels — the crumbs already spell it out.
	const detailsPath = $derived(crumbs.map((c) => c.label).join(' / '));

	// Desktop: single-select opens the side panel. Mobile: only an explicit
	// "Show details" does — the overlay would otherwise bury the very list the
	// user is still selecting from.
	const showDetailsPanel = $derived(!!detailsItem && (!isMobile.current || detailsRequested));

	// Two or more selected keeps the panel open as a selection summary instead:
	// counts, combined size, and the named items. Actions stay on the bulk bar —
	// the summary is informational, so the two surfaces complement rather than
	// duplicate each other.
	const multiSelection = $derived.by(() => {
		if (selectionCount < 2 || !contents) return null;
		const folders = contents.folders.filter((f) => selectedFolders.has(f.id));
		const files = contents.files.filter((f) => selectedFiles.has(f.id));
		return { folders, files, totalBytes: files.reduce((sum, f) => sum + f.size_bytes, 0) };
	});
</script>

<svelte:head><title>Files · Holdfast</title></svelte:head>

<svelte:window onkeydown={onKeydown} />

<!-- Always-mounted live region: the details panel appears without moving
     focus (stealing it would yank keyboard users mid-flow), so this announces
     it to screen readers instead. -->
<div class="sr-only" role="status">
	{#if detailsItem}
		Details panel open for {detailsItem.type === 'file'
			? detailsItem.file.name
			: detailsItem.folder.name}
	{/if}
</div>

<div class="flex min-h-0 flex-1 items-stretch">
	<div class="flex min-w-0 flex-1 flex-col overflow-y-auto">
		<AppHeader {crumbs} oncrumbdrop={dropItems}>
			{#snippet actions()}
				<!-- The sidebar owns Upload on desktop; below md the sidebar is gone and
				     touch can't drag files in, so the header carries it instead. -->
				<UploadButton folderId={currentFolderId} class="h-8 rounded-lg px-3 md:hidden" />
				{#if view === 'grid'}
					<DropdownMenu.Root>
						<DropdownMenu.Trigger>
							{#snippet child({ props })}
								<Button
									variant="outline"
									size="sm"
									class="border-input bg-card h-8 gap-2 rounded-lg font-medium shadow-none"
									disabled={!contents || isEmpty}
									{...props}
								>
									<ArrowUpDownIcon data-icon="inline-start" class="size-[15px]" />
									<span class="sr-only sm:not-sr-only">Sort</span>
								</Button>
							{/snippet}
						</DropdownMenu.Trigger>
						<DropdownMenu.Content align="end" class="w-44">
							<DropdownMenu.Group>
								<DropdownMenu.Label>Sort files by</DropdownMenu.Label>
								<DropdownMenu.RadioGroup bind:value={sortKey}>
									<DropdownMenu.RadioItem value="name">Name</DropdownMenu.RadioItem>
									<DropdownMenu.RadioItem value="size">Size</DropdownMenu.RadioItem>
									<DropdownMenu.RadioItem value="modified">Modified</DropdownMenu.RadioItem>
								</DropdownMenu.RadioGroup>
							</DropdownMenu.Group>
							<DropdownMenu.Separator />
							<DropdownMenu.Group>
								<DropdownMenu.RadioGroup bind:value={sortDir}>
									<DropdownMenu.RadioItem value="asc">Ascending</DropdownMenu.RadioItem>
									<DropdownMenu.RadioItem value="desc">Descending</DropdownMenu.RadioItem>
								</DropdownMenu.RadioGroup>
							</DropdownMenu.Group>
						</DropdownMenu.Content>
					</DropdownMenu.Root>
				{/if}

				<NewFolderDialog parentId={currentFolderId} oncreated={onFolderCreated} />

				<ViewToggle bind:value={view} />
			{/snippet}
		</AppHeader>

		<div
			class="relative flex min-w-0 flex-1 flex-col gap-4 px-4 py-5 md:px-6"
			role="region"
			aria-label="Folder contents — drop files here to upload"
			ondragenter={onDragEnter}
			ondragover={onDragOver}
			ondragleave={onDragLeave}
			ondrop={onDrop}
		>
			{#if loadError}
				<Empty.Root>
					<Empty.Header>
						<Empty.Media variant="icon"><FolderIcon /></Empty.Media>
						<Empty.Title>Couldn't load this folder</Empty.Title>
						<Empty.Description>{loadError}</Empty.Description>
					</Empty.Header>
					<Empty.Content>
						<Button
							variant="outline"
							size="sm"
							class="border-input bg-card h-8 rounded-lg font-medium shadow-none"
							onclick={retry}
						>
							Retry
						</Button>
					</Empty.Content>
				</Empty.Root>
			{:else if contents === null}
				<!-- Loading: skeletons shaped like the active view. -->
				{#if view === 'grid'}
					<div class="flex flex-col gap-3">
						<Skeleton class="h-3 w-16" />
						<div class="flex flex-wrap gap-2.5">
							{#each Array(4), i (i)}
								<Skeleton class="h-11 w-[170px] rounded-[10px]" />
							{/each}
						</div>
					</div>
					<div class="flex flex-col gap-3">
						<Skeleton class="h-3 w-12" />
						<div class="grid grid-cols-2 gap-3.5 md:grid-cols-3 xl:grid-cols-4">
							{#each Array(8), i (i)}
								<div class="bg-card flex flex-col overflow-hidden rounded-[11px] border">
									<Skeleton class="h-[92px] w-full rounded-none" />
									<div class="flex flex-col gap-1.5 p-[9px_11px]">
										<Skeleton class="h-4 w-3/4" />
										<Skeleton class="h-3 w-1/2" />
									</div>
								</div>
							{/each}
						</div>
					</div>
				{:else}
					<div class="bg-card overflow-hidden rounded-[11px] border">
						<div class="flex h-[34px] items-center gap-3 border-b px-4">
							<Skeleton class="h-3 w-24" />
							<Skeleton class="ms-auto h-3 w-14" />
							<Skeleton class="h-3 w-12" />
						</div>
						{#each Array(8), i (i)}
							<div class="flex h-[41px] items-center gap-3 border-b px-4 last:border-b-0">
								<Skeleton class="size-4" />
								<Skeleton class="h-4 w-52" />
								<Skeleton class="ms-auto h-4 w-16" />
								<Skeleton class="h-4 w-12" />
							</div>
						{/each}
					</div>
				{/if}
			{:else if isEmpty}
				<Empty.Root>
					<Empty.Header>
						<Empty.Media variant="icon"><FolderOpenIcon /></Empty.Media>
						<Empty.Title>This folder is empty</Empty.Title>
						<Empty.Description>
							Drag files here to upload, or create a folder to start organizing.
						</Empty.Description>
					</Empty.Header>
					<Empty.Content>
						<!-- Empty-state CTAs teach the next step, so the labels never collapse
						     to icons, and both buttons share the primary action's height. -->
						<div class="flex flex-wrap items-center justify-center gap-2">
							<UploadButton folderId={currentFolderId} label="always" />
							<NewFolderDialog
								parentId={currentFolderId}
								oncreated={onFolderCreated}
								label="always"
								class="h-9 rounded-[9px] px-3.5"
							/>
						</div>
					</Empty.Content>
				</Empty.Root>
			{:else if view === 'grid'}
				<div class="flex flex-col gap-7">
					{#if sortedFolders.length > 0}
						<section class="flex flex-col gap-3">
							<h2
								class="text-muted-foreground text-[11px] font-semibold tracking-[.07em] uppercase"
							>
								Folders
							</h2>
							<div class="flex flex-wrap gap-2.5">
								{#each sortedFolders as folder, i (folder.id)}
									<FolderCard
										{folder}
										shared={sharedFolderIds.has(folder.id)}
										index={i}
										animate={!entrancePlayed}
										onclick={() => open(folder.id)}
										selected={selectedFolders.has(folder.id)}
										selectionActive={selectionCount > 0}
										onSelectedChange={(selected) => toggleFolder(folder.id, selected)}
										onShare={() => (shareTarget = { type: 'folder', folder })}
										onRename={() => (renameTarget = { type: 'folder', folder })}
										onMove={() => requestMove({ type: 'folder', folder })}
										onDelete={() => requestDelete({ type: 'folder', folder })}
										onDragStartItem={(event) => onDragStartItem(event, { type: 'folder', folder })}
										{onDragEndItem}
										dropDisabled={draggedFolderIds.has(folder.id)}
										onDropItems={() => dropItems(folder.id)}
									/>
								{/each}
							</div>
						</section>
					{/if}

					{#if sortedFiles.length > 0}
						<section class="flex flex-col gap-3">
							<h2
								class="text-muted-foreground text-[11px] font-semibold tracking-[.07em] uppercase"
							>
								Files
							</h2>
							<!-- content-visibility lets the browser skip rendering off-screen
							     tiles, which keeps very large folders scrollable without a
							     virtualization dependency; the intrinsic size reserves each
							     tile's footprint so the scrollbar stays honest. -->
							<div
								class="grid grid-cols-2 gap-3.5 *:[content-visibility:auto] *:[contain-intrinsic-size:auto_140px] md:grid-cols-3 xl:grid-cols-4"
							>
								{#each visibleFiles as file, i (file.id)}
									<FileCard
										{file}
										onOpen={() => openPreview(file)}
										onDetails={() => showDetails(file.id)}
										shared={sharedFileIds.has(file.id)}
										index={i}
										animate={!entrancePlayed}
										selected={selectedFiles.has(file.id)}
										selectionActive={selectionCount > 0}
										onSelectedChange={(selected) => toggleFile(file.id, selected)}
										onShare={() => (shareTarget = { type: 'file', file })}
										onRename={() => (renameTarget = { type: 'file', file })}
										onMove={() => requestMove({ type: 'file', file })}
										onCopy={() => requestCopy(file)}
										onDuplicate={() => duplicate(file)}
										onDelete={() => requestDelete({ type: 'file', file })}
										onDragStartItem={(event) => onDragStartItem(event, { type: 'file', file })}
										{onDragEndItem}
									/>
								{/each}
							</div>
						</section>
					{/if}
				</div>
			{:else}
				<div class="flex flex-col gap-4">
					<FileList
						folders={sortedFolders}
						files={visibleFiles}
						sharedFolders={sharedFolderIds}
						sharedFiles={sharedFileIds}
						bind:sortKey
						bind:sortDir
						onOpenFolder={open}
						onOpenFile={openPreview}
						onDetailsFile={(file) => showDetails(file.id)}
						{selectedFolders}
						{selectedFiles}
						onToggleFolder={toggleFolder}
						onToggleFile={toggleFile}
						onToggleAll={toggleAll}
						onRequestShare={(item) => (shareTarget = item)}
						onRequestRename={(item) => (renameTarget = item)}
						onRequestMove={requestMove}
						onRequestCopy={requestCopy}
						onRequestDuplicate={duplicate}
						onRequestDelete={requestDelete}
						{onDragStartItem}
						{onDragEndItem}
						{draggedFolderIds}
						onDropOnFolder={dropItems}
					/>
				</div>
			{/if}

			<!-- Extends the rendered window when scrolled near; zero footprint. -->
			{#if hasUnrenderedFiles}
				<div bind:this={renderSentinel} class="h-px" aria-hidden="true"></div>
			{/if}

			<!-- Drop overlay: covers the content region while files are dragged over it.
	     pointer-events-none so the drop lands on the region below, not the overlay. -->
			{#if isDragging}
				<div
					class="border-primary/60 bg-primary/5 pointer-events-none absolute inset-2 z-20 flex flex-col items-center justify-center gap-3 rounded-[11px] border-2 border-dashed backdrop-blur-[1px] md:inset-4"
					aria-hidden="true"
				>
					<div
						class="bg-primary/10 text-primary flex size-12 items-center justify-center rounded-full"
					>
						<UploadCloudIcon class="size-6" />
					</div>
					<p class="text-sm font-medium">
						Drop to upload to <span class="text-primary">{dropLabel}</span>
					</p>
				</div>
			{/if}
		</div>
	</div>

	<!-- Details panel: the design's right-hand column, shown while exactly one
	     item is selected. It spans the full height of the view — the header row
	     with Sort / New folder / view toggle lives in the left column, so it
	     narrows to make space along with the grid. The panel appears and leaves
	     in a single frame, Finder-style: animating its width eased the layout
	     over 250ms, and controls kept moving under the cursor mid-animation —
	     a verified source of misclicks. The inner content fades in instead
	     (opacity only, no layout motion). The page stays clickable —
	     selecting another item updates the panel in place; Escape or the ✕ clears
	     the selection to close. Every action reuses the page's existing handlers —
	     the panel is just a second surface for them. On mobile it overlays as a
	     fixed sheet instead of crushing the content column.

	     With two or more selected the panel stays open as a selection summary —
	     counts, combined size, and the named items — while the bulk bar carries
	     the actions. The summary hides on mobile: there the panel is a fixed
	     overlay, which would sit over the very checkboxes being ticked. -->
	{#if showDetailsPanel || multiSelection}
		{@const item = showDetailsPanel ? detailsItem : null}
		<!-- Panel actions are the shared Button primitive (outline for the list,
		     accent for the primary), sized for the panel's action-list rhythm. -->
		{@const actionCls =
			'h-[35px] w-full justify-start gap-2 rounded-lg px-3 text-[13px] shadow-none'}
		<aside
			class="bg-card relative shrink-0 overflow-hidden border-l {multiSelection
				? 'max-md:hidden'
				: 'max-md:fixed max-md:top-[54px] max-md:right-0 max-md:bottom-0 max-md:z-30 max-md:max-w-[85vw] max-md:shadow-lg'}"
			aria-label={item
				? `Details for ${item.type === 'file' ? item.file.name : item.folder.name}`
				: `${selectionCount} items selected`}
		>
			<div
				class="animate-in fade-in flex h-full w-[280px] flex-col gap-[14px] overflow-y-auto p-[18px] duration-150 motion-reduce:animate-none"
			>
				<!-- Panel header: keeps the close control on the card surface, above the
				     thumbnail, so it never has to fight the artwork for contrast. -->
				<div class="flex items-center justify-between">
					<span class="text-muted-foreground text-[11px] font-semibold tracking-[.07em] uppercase">
						Details
					</span>
					<button
						type="button"
						aria-label="Close details"
						title="Close details (Esc)"
						onclick={clearSelection}
						class="text-muted-foreground hover:text-foreground border-input bg-card hover:bg-secondary focus-visible:ring-ring/50 flex size-7 shrink-0 items-center justify-center rounded-lg border transition-colors focus-visible:ring-2 focus-visible:outline-none"
					>
						<XIcon class="size-[15px]" />
					</button>
				</div>
				{#if multiSelection}
					<div class="flex flex-col gap-1.5">
						<p class="text-[15px] font-bold tabular-nums">{selectionCount} selected</p>
						<div class="text-muted-foreground flex flex-col gap-0.5 font-mono text-[11.5px]">
							{#if multiSelection.folders.length > 0}
								<p>
									{multiSelection.folders.length}
									{multiSelection.folders.length === 1 ? 'folder' : 'folders'}
								</p>
							{/if}
							{#if multiSelection.files.length > 0}
								<p>
									{multiSelection.files.length}
									{multiSelection.files.length === 1 ? 'file' : 'files'}
									· {formatBytes(multiSelection.totalBytes)}
								</p>
							{/if}
						</div>
					</div>
					<ul class="flex flex-col gap-2 border-t pt-[14px]" aria-label="Selected items">
						{#each multiSelection.folders as folder (folder.id)}
							<li class="flex items-center gap-2 text-[13px]">
								<FolderIcon class="text-muted-foreground size-[15px] shrink-0" />
								<span class="truncate" title={folder.name}>{folder.name}</span>
							</li>
						{/each}
						{#each multiSelection.files as file (file.id)}
							{@const kind = fileKind(file.content_type)}
							<li class="flex items-center gap-2 text-[13px]">
								<kind.icon class="text-muted-foreground size-[15px] shrink-0" />
								<span class="min-w-0 flex-1 truncate" title={file.name}>{file.name}</span>
								<span class="text-muted-foreground shrink-0 font-mono text-[11px]">
									{formatBytes(file.size_bytes)}
								</span>
							</li>
						{/each}
					</ul>
				{:else if item?.type === 'file'}
					{@const kind = fileKind(item.file.content_type)}
					<button
						type="button"
						aria-label="Preview {item.file.name}"
						onclick={() => item.type === 'file' && openPreview(item.file)}
						class="focus-visible:ring-ring/50 hover:border-primary/40 h-[120px] shrink-0 cursor-zoom-in overflow-hidden rounded-[10px] border transition-colors focus-visible:ring-2 focus-visible:outline-none"
					>
						{#key item.file.id}
							<FileThumbnail file={item.file} />
						{/key}
					</button>
					<div class="flex flex-col gap-1.5">
						<p class="text-[15px] font-bold break-words" title={item.file.name}>{item.file.name}</p>
						<div class="text-muted-foreground flex flex-col gap-0.5 font-mono text-[11.5px]">
							<p>{formatBytes(item.file.size_bytes)} · {kind.label}</p>
							<p class="break-words">{detailsPath}</p>
							<p title={formatDateTime(item.file.updated_at)}>
								Modified {formatDate(item.file.updated_at)}
							</p>
							<p title={formatDateTime(item.file.created_at)}>
								Added {formatDate(item.file.created_at)}
							</p>
						</div>
					</div>
					<div class="flex flex-col gap-1.5 border-t pt-[14px]">
						<Button
							variant="secondary"
							class="{actionCls} bg-accent text-accent-foreground hover:bg-accent/80 font-semibold"
							onclick={() => item.type === 'file' && openPreview(item.file)}
						>
							<EyeIcon class="size-[15px]" />
							Preview
						</Button>
						<Button
							variant="outline"
							class="{actionCls} border-input bg-card hover:bg-secondary font-medium"
							onclick={() => (shareTarget = { type: 'file', file: item.file })}
						>
							<Link2Icon class="size-[15px]" />
							Share link
						</Button>
						<Button
							variant="outline"
							href={api.fileDownloadUrl(item.file.id)}
							download
							class="{actionCls} border-input bg-card hover:bg-secondary font-medium"
						>
							<DownloadIcon class="size-[15px]" />
							Download
						</Button>
						<Button
							variant="outline"
							class="{actionCls} border-input bg-card hover:bg-secondary font-medium"
							onclick={() => (renameTarget = { type: 'file', file: item.file })}
						>
							<PencilIcon class="size-[15px]" />
							Rename
						</Button>
						<Button
							variant="outline"
							class="{actionCls} border-input bg-card hover:bg-secondary font-medium"
							onclick={() => requestMove(item)}
						>
							<FolderInputIcon class="size-[15px]" />
							Move to…
						</Button>
						<Button
							variant="outline"
							class="{actionCls} border-input bg-card hover:bg-secondary font-medium"
							onclick={() => requestDelete(item)}
						>
							<Trash2Icon class="size-[15px]" />
							Move to Trash
						</Button>
					</div>
				{:else if item?.type === 'folder'}
					<div
						class="bg-secondary flex h-[120px] shrink-0 items-center justify-center overflow-hidden rounded-[10px] border"
					>
						<FolderIcon class="text-muted-foreground size-[26px]" />
					</div>
					<div class="flex flex-col gap-1.5">
						<p class="text-[15px] font-bold break-words" title={item.folder.name}>
							{item.folder.name}
						</p>
						<div class="text-muted-foreground flex flex-col gap-0.5 font-mono text-[11.5px]">
							<p>Folder</p>
							<p class="break-words">{detailsPath}</p>
						</div>
					</div>
					<div class="flex flex-col gap-1.5 border-t pt-[14px]">
						<Button
							variant="secondary"
							class="{actionCls} bg-accent text-accent-foreground hover:bg-accent/80 font-semibold"
							onclick={() => (shareTarget = { type: 'folder', folder: item.folder })}
						>
							<Link2Icon class="size-[15px]" />
							Share link
						</Button>
						<Button
							variant="outline"
							class="{actionCls} border-input bg-card hover:bg-secondary font-medium"
							onclick={() => (renameTarget = { type: 'folder', folder: item.folder })}
						>
							<PencilIcon class="size-[15px]" />
							Rename
						</Button>
						<Button
							variant="outline"
							class="{actionCls} border-input bg-card hover:bg-secondary font-medium"
							onclick={() => requestMove(item)}
						>
							<FolderInputIcon class="size-[15px]" />
							Move to…
						</Button>
						<Button
							variant="outline"
							class="{actionCls} border-input bg-card hover:bg-secondary font-medium"
							onclick={() => requestDelete(item)}
						>
							<Trash2Icon class="size-[15px]" />
							Move to Trash
						</Button>
					</div>
				{/if}
			</div>
		</aside>
	{/if}
</div>

<!-- Bulk-action bar: floats bottom-center while two or more items are selected.
     It owns the bulk actions; the details panel shows only the selection
     summary alongside it, so the two surfaces never compete for the same job.
     On mobile it also serves a single selection (where the details panel stays
     closed unless explicitly requested), so ticking a checkbox always yields
     visible actions. Escape (existing handler) or ✕ clears the selection. -->
{#if selectionCount > 1 || (isMobile.current && selectionCount === 1 && !detailsRequested)}
	<div
		data-testid="bulk-actions"
		class="bg-card animate-in fade-in slide-in-from-bottom-2 fixed bottom-20 left-1/2 z-30 flex -translate-x-1/2 items-center gap-2 rounded-[13px] border p-1.5 pl-3.5 shadow-lg duration-150 motion-reduce:animate-none md:bottom-6"
	>
		<p
			class="text-[13px] font-medium whitespace-nowrap tabular-nums"
			role="status"
			aria-live="polite"
		>
			{selectionCount} selected
		</p>
		<Separator orientation="vertical" class="mx-1 !h-4" />
		<Button
			variant="outline"
			size="sm"
			class="border-input bg-card h-8 gap-2 rounded-lg font-medium shadow-none"
			onclick={moveSelection}
		>
			<FolderInputIcon data-icon="inline-start" class="size-[15px]" />
			<span class="sr-only sm:not-sr-only">Move</span>
		</Button>
		<!-- Copy is file-only, same as the item menus: it disappears (rather than
		     disables) while a folder is selected, so the bar and the menus speak
		     one vocabulary and there's no unreachable disabled control. -->
		{#if selectedFolders.size === 0}
			<Button
				variant="outline"
				size="sm"
				class="border-input bg-card h-8 gap-2 rounded-lg font-medium shadow-none"
				onclick={copySelection}
			>
				<CopyIcon data-icon="inline-start" class="size-[15px]" />
				<span class="sr-only sm:not-sr-only">Copy</span>
			</Button>
		{/if}
		<Button
			variant="outline"
			size="sm"
			class="border-input bg-card h-8 gap-2 rounded-lg font-medium shadow-none"
			onclick={deleteSelection}
		>
			<Trash2Icon data-icon="inline-start" class="size-[15px]" />
			<span class="sr-only sm:not-sr-only">Trash</span>
		</Button>
		<Button
			variant="ghost"
			size="icon-sm"
			aria-label="Clear selection"
			title="Clear selection (Esc)"
			onclick={clearSelection}
		>
			<XIcon />
		</Button>
	</div>
{/if}

<FilePreview
	bind:file={previewFile}
	files={sortedFiles}
	onShare={(file) => (shareTarget = { type: 'file', file })}
/>
<ShareDialog bind:target={shareTarget} onchanged={refresh} />
<RenameDialog bind:target={renameTarget} onrenamed={onRenamed} />
<FolderPickerDialog bind:request={pickerRequest} ondone={onPickerDone} />
