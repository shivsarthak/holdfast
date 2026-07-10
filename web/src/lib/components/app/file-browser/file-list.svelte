<script lang="ts">
	import * as Table from '$lib/components/ui/table';
	import { cn } from '$lib/utils';
	import { Button } from '$lib/components/ui/button';
	import { Checkbox } from '$lib/components/ui/checkbox';
	import ItemMenu from './item-menu.svelte';
	import { api, type Folder, type ListedFile } from '$lib/api';
	import { fileKind } from './file-kind';
	import { formatBytes } from '$lib/format';
	import { draggingItems } from './dnd';
	import FolderIcon from '@lucide/svelte/icons/folder';
	import Share2Icon from '@lucide/svelte/icons/share-2';
	import ChevronUpIcon from '@lucide/svelte/icons/chevron-up';
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import ChevronsUpDownIcon from '@lucide/svelte/icons/chevrons-up-down';

	export type FileSortKey = 'name' | 'size';
	export type SortDir = 'asc' | 'desc';

	// Canonical list/table view of a folder's contents. Mirrors the admin users
	// table design: a rounded-border container, a muted sticky-feeling header with
	// sortable column buttons and `aria-sort`, folders grouped first. Rows are
	// rendered from the pre-sorted arrays; the header buttons drive the shared
	// sort state (bindable) that the parent uses to order both this and the grid.
	//
	// File operations, all opt-in: a leading checkbox column with header
	// select-all, a per-row actions kebab, rows as drag sources, and folder rows
	// as drop targets for moving items into them.
	let {
		folders,
		files,
		sortKey = $bindable('name'),
		sortDir = $bindable('asc'),
		onOpenFolder,
		sharedFolders,
		sharedFiles,
		selectedFolders,
		selectedFiles,
		onToggleFolder,
		onToggleFile,
		onToggleAll,
		onRequestShare,
		onRequestRename,
		onRequestMove,
		onRequestCopy,
		onRequestDuplicate,
		onRequestDelete,
		onDragStartItem,
		onDragEndItem,
		draggedFolderIds,
		onDropOnFolder
	}: {
		folders: Folder[];
		files: ListedFile[];
		sortKey?: FileSortKey;
		sortDir?: SortDir;
		onOpenFolder: (id: string) => void;
		/** Ids with an active Share Link — rows get the shared mark. */
		sharedFolders?: ReadonlySet<string>;
		sharedFiles?: ReadonlySet<string>;
		selectedFolders?: ReadonlySet<string>;
		selectedFiles?: ReadonlySet<string>;
		onToggleFolder?: (id: string, selected: boolean) => void;
		onToggleFile?: (id: string, selected: boolean) => void;
		onToggleAll?: (selected: boolean) => void;
		onRequestShare?: (
			item: { type: 'file'; file: ListedFile } | { type: 'folder'; folder: Folder }
		) => void;
		onRequestRename?: (
			item: { type: 'file'; file: ListedFile } | { type: 'folder'; folder: Folder }
		) => void;
		onRequestMove?: (
			item: { type: 'file'; file: ListedFile } | { type: 'folder'; folder: Folder }
		) => void;
		onRequestCopy?: (file: ListedFile) => void;
		onRequestDuplicate?: (file: ListedFile) => void;
		onRequestDelete?: (
			item: { type: 'file'; file: ListedFile } | { type: 'folder'; folder: Folder }
		) => void;
		onDragStartItem?: (
			event: DragEvent,
			item: { type: 'file'; file: ListedFile } | { type: 'folder'; folder: Folder }
		) => void;
		onDragEndItem?: () => void;
		/** Folder ids currently being dragged — they can't receive the drop. */
		draggedFolderIds?: ReadonlySet<string>;
		onDropOnFolder?: (folderId: string) => void;
	} = $props();

	const selectable = $derived(!!(onToggleFolder && onToggleFile && onToggleAll));
	const hasMenu = $derived(!!(onRequestRename && onRequestMove && onRequestDelete));

	const itemCount = $derived(folders.length + files.length);
	const selectedCount = $derived((selectedFolders?.size ?? 0) + (selectedFiles?.size ?? 0));
	const allSelected = $derived(itemCount > 0 && selectedCount === itemCount);

	function toggleSort(key: FileSortKey) {
		if (sortKey === key) sortDir = sortDir === 'asc' ? 'desc' : 'asc';
		else {
			sortKey = key;
			sortDir = 'asc';
		}
	}

	// Which folder row a drag currently hovers, for the drop highlight.
	let dropFolderId = $state<string | null>(null);

	function rowDragEnter(event: DragEvent, folderId: string) {
		if (!onDropOnFolder || !draggingItems(event) || draggedFolderIds?.has(folderId)) return;
		event.preventDefault();
		dropFolderId = folderId;
	}

	function rowDragOver(event: DragEvent, folderId: string) {
		if (!onDropOnFolder || !draggingItems(event) || draggedFolderIds?.has(folderId)) return;
		event.preventDefault();
		if (event.dataTransfer) event.dataTransfer.dropEffect = 'move';
	}

	function rowDragLeave(event: DragEvent, folderId: string) {
		if (!draggingItems(event)) return;
		// Only clear if leaving the row we marked (enter on the next row fires first).
		if (dropFolderId === folderId) {
			const related = event.relatedTarget as Node | null;
			const row = event.currentTarget as Node;
			if (!related || !row.contains(related)) dropFolderId = null;
		}
	}

	function rowDrop(event: DragEvent, folderId: string) {
		if (!onDropOnFolder || !draggingItems(event) || draggedFolderIds?.has(folderId)) return;
		event.preventDefault();
		dropFolderId = null;
		onDropOnFolder(folderId);
	}
</script>

{#snippet sortHeader(key: FileSortKey, label: string, alignRight = false)}
	<Table.Head
		class={alignRight ? 'w-28 text-right' : undefined}
		aria-sort={sortKey === key ? (sortDir === 'asc' ? 'ascending' : 'descending') : 'none'}
	>
		<Button
			variant="ghost"
			size="sm"
			class={cn(!alignRight && '-ms-2.5')}
			onclick={() => toggleSort(key)}
		>
			{label}
			{#if sortKey === key && sortDir === 'asc'}
				<ChevronUpIcon data-icon="inline-end" />
			{:else if sortKey === key && sortDir === 'desc'}
				<ChevronDownIcon data-icon="inline-end" />
			{:else}
				<ChevronsUpDownIcon data-icon="inline-end" />
			{/if}
		</Button>
	</Table.Head>
{/snippet}

<div class="overflow-hidden rounded-md border">
	<Table.Root>
		<Table.Header>
			<Table.Row class="bg-muted/50 hover:bg-muted/50">
				{#if selectable}
					<Table.Head class="w-10">
						<Checkbox
							checked={allSelected}
							indeterminate={selectedCount > 0 && !allSelected}
							onCheckedChange={(checked) => onToggleAll?.(checked === true)}
							aria-label={allSelected ? 'Clear selection' : 'Select all items'}
						/>
					</Table.Head>
				{/if}
				{@render sortHeader('name', 'Name')}
				<Table.Head class="w-32">Type</Table.Head>
				{@render sortHeader('size', 'Size', true)}
				<Table.Head class="w-0 text-right"><span class="sr-only">Actions</span></Table.Head>
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each folders as folder (folder.id)}
				{@const selected = selectedFolders?.has(folder.id) ?? false}
				<Table.Row
					draggable={onDragStartItem ? true : undefined}
					ondragstart={(event: DragEvent) => onDragStartItem?.(event, { type: 'folder', folder })}
					ondragend={onDragEndItem}
					ondragenter={(event: DragEvent) => rowDragEnter(event, folder.id)}
					ondragover={(event: DragEvent) => rowDragOver(event, folder.id)}
					ondragleave={(event: DragEvent) => rowDragLeave(event, folder.id)}
					ondrop={(event: DragEvent) => rowDrop(event, folder.id)}
					class={cn(
						dropFolderId === folder.id
							? 'bg-primary/10'
							: selected && 'bg-primary/5 hover:bg-primary/5'
					)}
				>
					{#if selectable}
						<Table.Cell>
							<Checkbox
								checked={selected}
								onCheckedChange={(checked) => onToggleFolder?.(folder.id, checked === true)}
								aria-label="Select {folder.name}"
							/>
						</Table.Cell>
					{/if}
					<Table.Cell>
						<button
							type="button"
							draggable="false"
							onclick={() => onOpenFolder(folder.id)}
							class="group focus-visible:ring-ring/50 flex items-center gap-3 rounded-sm text-left focus-visible:ring-3 focus-visible:outline-none"
						>
							<span
								class="bg-primary/10 text-primary flex size-7 shrink-0 items-center justify-center rounded-md"
							>
								<FolderIcon class="size-4" />
							</span>
							<span class="group-hover:text-primary truncate font-medium transition-colors">
								{folder.name}
							</span>
							{#if sharedFolders?.has(folder.id)}
								<Share2Icon class="text-muted-foreground size-3.5 shrink-0" />
								<span class="sr-only">Shared</span>
							{/if}
						</button>
					</Table.Cell>
					<Table.Cell class="text-muted-foreground">Folder</Table.Cell>
					<Table.Cell class="text-muted-foreground text-right">—</Table.Cell>
					<Table.Cell class="text-right">
						{#if hasMenu}
							<ItemMenu
								item={{ type: 'folder', folder }}
								onShare={onRequestShare
									? () => onRequestShare({ type: 'folder', folder })
									: undefined}
								onRename={() => onRequestRename?.({ type: 'folder', folder })}
								onMove={() => onRequestMove?.({ type: 'folder', folder })}
								onDelete={() => onRequestDelete?.({ type: 'folder', folder })}
							/>
						{/if}
					</Table.Cell>
				</Table.Row>
			{/each}
			{#each files as file (file.id)}
				{@const kind = fileKind(file.content_type)}
				{@const Icon = kind.icon}
				{@const selected = selectedFiles?.has(file.id) ?? false}
				<Table.Row
					draggable={onDragStartItem ? true : undefined}
					ondragstart={(event: DragEvent) => onDragStartItem?.(event, { type: 'file', file })}
					ondragend={onDragEndItem}
					class={cn(selected && 'bg-primary/5 hover:bg-primary/5')}
				>
					{#if selectable}
						<Table.Cell>
							<Checkbox
								checked={selected}
								onCheckedChange={(checked) => onToggleFile?.(file.id, checked === true)}
								aria-label="Select {file.name}"
							/>
						</Table.Cell>
					{/if}
					<Table.Cell>
						<a
							href={api.fileDownloadUrl(file.id)}
							download
							draggable="false"
							class="group focus-visible:ring-ring/50 flex items-center gap-3 rounded-sm focus-visible:ring-3 focus-visible:outline-none"
						>
							<span class="text-muted-foreground flex size-7 shrink-0 items-center justify-center">
								<Icon class="size-4" />
							</span>
							<span class="group-hover:text-primary truncate font-medium transition-colors">
								{file.name}
							</span>
							{#if sharedFiles?.has(file.id)}
								<Share2Icon class="text-muted-foreground size-3.5 shrink-0" />
								<span class="sr-only">Shared</span>
							{/if}
						</a>
					</Table.Cell>
					<Table.Cell class="text-muted-foreground">{kind.label}</Table.Cell>
					<Table.Cell class="text-muted-foreground text-right text-sm tabular-nums">
						{formatBytes(file.size_bytes)}
					</Table.Cell>
					<Table.Cell class="text-right">
						{#if hasMenu}
							<ItemMenu
								item={{ type: 'file', file }}
								onShare={onRequestShare ? () => onRequestShare({ type: 'file', file }) : undefined}
								onRename={() => onRequestRename?.({ type: 'file', file })}
								onMove={() => onRequestMove?.({ type: 'file', file })}
								onCopy={onRequestCopy ? () => onRequestCopy(file) : undefined}
								onDuplicate={onRequestDuplicate ? () => onRequestDuplicate(file) : undefined}
								onDelete={() => onRequestDelete?.({ type: 'file', file })}
							/>
						{/if}
					</Table.Cell>
				</Table.Row>
			{/each}
		</Table.Body>
	</Table.Root>
</div>
