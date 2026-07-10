<script lang="ts">
	import * as Table from '$lib/components/ui/table';
	import { cn } from '$lib/utils';
	import { Button } from '$lib/components/ui/button';
	import { Checkbox } from '$lib/components/ui/checkbox';
	import ItemMenu from './item-menu.svelte';
	import ItemContextMenu from './item-context-menu.svelte';
	import type { Folder, ListedFile } from '$lib/api';
	import { fileKind } from './file-kind';
	import { formatBytes, formatDate, formatDateTime } from '$lib/format';
	import { draggingItems } from './dnd';
	import FolderIcon from '@lucide/svelte/icons/folder';
	import Link2Icon from '@lucide/svelte/icons/link-2';
	import ChevronUpIcon from '@lucide/svelte/icons/chevron-up';
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import ChevronsUpDownIcon from '@lucide/svelte/icons/chevrons-up-down';

	export type FileSortKey = 'name' | 'size' | 'modified';
	export type SortDir = 'asc' | 'desc';

	// Canonical list/table view of a folder's contents. Mirrors the admin users
	// table design: a rounded-border container, a muted sticky-feeling header with
	// sortable column buttons and `aria-sort`, folders grouped first. Rows are
	// rendered from the pre-sorted arrays; the header buttons drive the shared
	// sort state (bindable) that the parent uses to order both this and the grid.
	//
	// Clicking a folder row opens the folder; clicking a file row opens its
	// full-screen preview (`onOpenFile`) — details, download, and the other
	// operations live in the kebab, the context menu, and the panel.
	//
	// File operations, all opt-in: a leading checkbox column with header
	// select-all (revealed on hover or while a selection is active, like the
	// grid), a per-row actions kebab, rows as drag sources, and folder rows as
	// drop targets for moving items into them.
	let {
		folders,
		files,
		sortKey = $bindable('name'),
		sortDir = $bindable('asc'),
		onOpenFolder,
		onOpenFile,
		onDetailsFile,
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
		/** Open a file's full-screen preview — the row's primary click. */
		onOpenFile?: (file: ListedFile) => void;
		/** Open a file's details panel (context-menu secondary). */
		onDetailsFile?: (file: ListedFile) => void;
		/** Ids with an active Share Link — rows get the shared mark. */
		sharedFolders?: ReadonlySet<string>;
		sharedFiles?: ReadonlySet<string>;
		selectedFolders?: ReadonlySet<string>;
		selectedFiles?: ReadonlySet<string>;
		/** `shift` is true for shift-clicks, for range selection at the page. */
		onToggleFolder?: (id: string, selected: boolean, shift?: boolean) => void;
		onToggleFile?: (id: string, selected: boolean, shift?: boolean) => void;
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

	// Reveal utility for row checkboxes: hidden until the row is hovered/focused,
	// pinned while a selection is active, always shown on coarse pointers.
	const revealCls =
		'opacity-0 transition-opacity duration-150 group-hover:opacity-100 group-focus-within:opacity-100 pointer-coarse:opacity-100';

	// The click (which knows about Shift) fires just before onCheckedChange
	// (which doesn't), so a capture handler carries the modifier across.
	let shiftHeld = false;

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
	<!-- The Name column takes all slack (w-full) so its cells can truncate; fixed
	     widths on every other column keep the table inside the viewport instead
	     of scrolling sideways on phones. -->
	<Table.Head
		class={cn('h-[34px]', alignRight ? 'w-20 text-right sm:w-28' : 'w-full')}
		aria-sort={sortKey === key ? (sortDir === 'asc' ? 'ascending' : 'descending') : 'none'}
	>
		<Button
			variant="ghost"
			size="sm"
			class={cn(
				'text-muted-foreground hover:text-foreground h-7 text-[11px] font-semibold tracking-[.06em] uppercase',
				!alignRight && '-ms-2.5'
			)}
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

<div class="bg-card overflow-hidden rounded-[11px] border">
	<Table.Root>
		<Table.Header>
			<Table.Row class="hover:bg-transparent">
				{#if selectable}
					<Table.Head class="group h-[34px] w-10">
						<span class={cn('flex', revealCls, selectedCount > 0 && 'opacity-100')}>
							<Checkbox
								checked={allSelected}
								indeterminate={selectedCount > 0 && !allSelected}
								onCheckedChange={(checked) => onToggleAll?.(checked === true)}
								aria-label={allSelected ? 'Clear selection' : 'Select all items'}
							/>
						</span>
					</Table.Head>
				{/if}
				{@render sortHeader('name', 'Name')}
				<!-- Type and Modified are the first columns to drop on narrow viewports,
				     so Name, Size, and the actions kebab all stay on-screen on phones. -->
				<Table.Head
					class="text-muted-foreground h-[34px] w-32 text-[11px] font-semibold tracking-[.06em] uppercase max-sm:hidden"
				>
					Type
				</Table.Head>
				<Table.Head
					class="h-[34px] w-32 max-md:hidden"
					aria-sort={sortKey === 'modified'
						? sortDir === 'asc'
							? 'ascending'
							: 'descending'
						: 'none'}
				>
					<Button
						variant="ghost"
						size="sm"
						class="text-muted-foreground hover:text-foreground -ms-2.5 h-7 text-[11px] font-semibold tracking-[.06em] uppercase"
						onclick={() => toggleSort('modified')}
					>
						Modified
						{#if sortKey === 'modified' && sortDir === 'asc'}
							<ChevronUpIcon data-icon="inline-end" />
						{:else if sortKey === 'modified' && sortDir === 'desc'}
							<ChevronDownIcon data-icon="inline-end" />
						{:else}
							<ChevronsUpDownIcon data-icon="inline-end" />
						{/if}
					</Button>
				</Table.Head>
				{@render sortHeader('size', 'Size', true)}
				<Table.Head class="h-[34px] w-0 text-right"><span class="sr-only">Actions</span></Table.Head
				>
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each folders as folder (folder.id)}
				{@const selected = selectedFolders?.has(folder.id) ?? false}
				<ItemContextMenu
					item={{ type: 'folder', folder }}
					onOpen={() => onOpenFolder(folder.id)}
					onShare={onRequestShare ? () => onRequestShare({ type: 'folder', folder }) : undefined}
					onRename={onRequestRename ? () => onRequestRename({ type: 'folder', folder }) : undefined}
					onMove={onRequestMove ? () => onRequestMove({ type: 'folder', folder }) : undefined}
					onDelete={onRequestDelete ? () => onRequestDelete({ type: 'folder', folder }) : undefined}
				>
					{#snippet children(ctxProps)}
						<Table.Row
							{...ctxProps}
							draggable={onDragStartItem ? true : undefined}
							ondragstart={(event: DragEvent) =>
								onDragStartItem?.(event, { type: 'folder', folder })}
							ondragend={onDragEndItem}
							ondragenter={(event: DragEvent) => rowDragEnter(event, folder.id)}
							ondragover={(event: DragEvent) => rowDragOver(event, folder.id)}
							ondragleave={(event: DragEvent) => rowDragLeave(event, folder.id)}
							ondrop={(event: DragEvent) => rowDrop(event, folder.id)}
							class={cn(
								'group h-[41px]',
								dropFolderId === folder.id
									? 'bg-primary/10'
									: selected && 'bg-accent hover:bg-accent'
							)}
						>
							{#if selectable}
								<Table.Cell class="py-0">
									<span
										role="presentation"
										onclickcapture={(event: MouseEvent) => (shiftHeld = event.shiftKey)}
										class={cn('flex', revealCls, (selected || selectedCount > 0) && 'opacity-100')}
									>
										<Checkbox
											checked={selected}
											onCheckedChange={(checked) =>
												onToggleFolder?.(folder.id, checked === true, shiftHeld)}
											aria-label="Select {folder.name}"
										/>
									</span>
								</Table.Cell>
							{/if}
							<!-- max-w-0 + the header's w-full is what makes truncate real inside
							     an auto-layout table; without it long names stretch the table
							     into a horizontal scroll. -->
							<Table.Cell class="w-full max-w-0">
								<button
									type="button"
									draggable="false"
									onclick={() => onOpenFolder(folder.id)}
									class="focus-visible:ring-ring/50 flex w-full items-center gap-3 rounded-sm text-left focus-visible:ring-3 focus-visible:outline-none"
								>
									<span
										class={cn(
											'flex size-7 shrink-0 items-center justify-center',
											selected ? 'text-accent-foreground' : 'text-muted-foreground'
										)}
									>
										<FolderIcon class="size-4" />
									</span>
									<span class="hover:text-primary truncate font-medium transition-colors">
										{folder.name}
									</span>
									{#if sharedFolders?.has(folder.id)}
										<Link2Icon class="text-muted-foreground size-3.5 shrink-0" />
										<span class="sr-only">Shared</span>
									{/if}
								</button>
							</Table.Cell>
							<Table.Cell class="text-muted-foreground py-0 max-sm:hidden">Folder</Table.Cell>
							<Table.Cell class="text-muted-foreground py-0 max-md:hidden">—</Table.Cell>
							<Table.Cell class="text-muted-foreground py-0 text-right font-mono text-[11px]"
								>—</Table.Cell
							>
							<Table.Cell class="py-0 text-right">
								{#if hasMenu}
									<ItemMenu
										item={{ type: 'folder', folder }}
										onOpen={() => onOpenFolder(folder.id)}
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
					{/snippet}
				</ItemContextMenu>
			{/each}
			{#each files as file (file.id)}
				{@const kind = fileKind(file.content_type)}
				{@const Icon = kind.icon}
				{@const selected = selectedFiles?.has(file.id) ?? false}
				<ItemContextMenu
					item={{ type: 'file', file }}
					onOpen={onOpenFile ? () => onOpenFile(file) : undefined}
					onDetails={onDetailsFile ? () => onDetailsFile(file) : undefined}
					onShare={onRequestShare ? () => onRequestShare({ type: 'file', file }) : undefined}
					onRename={onRequestRename ? () => onRequestRename({ type: 'file', file }) : undefined}
					onMove={onRequestMove ? () => onRequestMove({ type: 'file', file }) : undefined}
					onCopy={onRequestCopy ? () => onRequestCopy(file) : undefined}
					onDuplicate={onRequestDuplicate ? () => onRequestDuplicate(file) : undefined}
					onDelete={onRequestDelete ? () => onRequestDelete({ type: 'file', file }) : undefined}
				>
					{#snippet children(ctxProps)}
						<Table.Row
							{...ctxProps}
							draggable={onDragStartItem ? true : undefined}
							ondragstart={(event: DragEvent) => onDragStartItem?.(event, { type: 'file', file })}
							ondragend={onDragEndItem}
							class={cn('group h-[41px]', selected && 'bg-accent hover:bg-accent')}
						>
							{#if selectable}
								<Table.Cell class="py-0">
									<span
										role="presentation"
										onclickcapture={(event: MouseEvent) => (shiftHeld = event.shiftKey)}
										class={cn('flex', revealCls, (selected || selectedCount > 0) && 'opacity-100')}
									>
										<Checkbox
											checked={selected}
											onCheckedChange={(checked) =>
												onToggleFile?.(file.id, checked === true, shiftHeld)}
											aria-label="Select {file.name}"
										/>
									</span>
								</Table.Cell>
							{/if}
							<Table.Cell class="w-full max-w-0 py-0">
								<button
									type="button"
									draggable="false"
									onclick={() => onOpenFile?.(file)}
									class="focus-visible:ring-ring/50 flex w-full items-center gap-3 rounded-sm text-left focus-visible:ring-3 focus-visible:outline-none"
								>
									<span
										class={cn(
											'flex size-7 shrink-0 items-center justify-center',
											selected ? 'text-accent-foreground' : 'text-muted-foreground'
										)}
									>
										<Icon class="size-4" />
									</span>
									<span class="hover:text-primary truncate font-medium transition-colors">
										{file.name}
									</span>
									{#if sharedFiles?.has(file.id)}
										<Link2Icon class="text-muted-foreground size-3.5 shrink-0" />
										<span class="sr-only">Shared</span>
									{/if}
								</button>
							</Table.Cell>
							<Table.Cell class="text-muted-foreground py-0 max-sm:hidden">{kind.label}</Table.Cell>
							<Table.Cell
								class="text-muted-foreground py-0 max-md:hidden"
								title={formatDateTime(file.updated_at)}
							>
								{formatDate(file.updated_at)}
							</Table.Cell>
							<Table.Cell class="text-muted-foreground py-0 text-right font-mono text-[11px]">
								{formatBytes(file.size_bytes)}
							</Table.Cell>
							<Table.Cell class="py-0 text-right">
								{#if hasMenu}
									<ItemMenu
										item={{ type: 'file', file }}
										onOpen={onOpenFile ? () => onOpenFile(file) : undefined}
										onDetails={onDetailsFile ? () => onDetailsFile(file) : undefined}
										onShare={onRequestShare
											? () => onRequestShare({ type: 'file', file })
											: undefined}
										onRename={() => onRequestRename?.({ type: 'file', file })}
										onMove={() => onRequestMove?.({ type: 'file', file })}
										onCopy={onRequestCopy ? () => onRequestCopy(file) : undefined}
										onDuplicate={onRequestDuplicate ? () => onRequestDuplicate(file) : undefined}
										onDelete={() => onRequestDelete?.({ type: 'file', file })}
									/>
								{/if}
							</Table.Cell>
						</Table.Row>
					{/snippet}
				</ItemContextMenu>
			{/each}
		</Table.Body>
	</Table.Root>
</div>
