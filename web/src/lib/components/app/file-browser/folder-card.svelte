<script lang="ts">
	import type { Folder } from '$lib/api';
	import { cn } from '$lib/utils';
	import { Checkbox } from '$lib/components/ui/checkbox';
	import ItemMenu from './item-menu.svelte';
	import ItemContextMenu from './item-context-menu.svelte';
	import { goto } from '$app/navigation';
	import { draggingItems } from './dnd';
	import FolderIcon from '@lucide/svelte/icons/folder';
	import Link2Icon from '@lucide/svelte/icons/link-2';
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';

	// Canonical grid representation of a Folder across the app: a compact 44px
	// chip row with a muted folder icon and medium name. Renders the open control
	// as an anchor when `href` is given, otherwise a button driven by `onclick`.
	// `index` drives the staggered entrance so a row of these animates in
	// sequence.
	//
	// File-operations affordances are all opt-in via callbacks: the icon chip
	// doubles as the selection control (hover or an active selection swaps the
	// glyph for a checkbox), a kebab menu replaces the reveal chevron, and the
	// tile can act as a drag source and a drop target for moving items into it.
	let {
		folder,
		href,
		onclick,
		subtitle = 'Folder',
		shared = false,
		index = 0,
		animate = true,
		selected = false,
		selectionActive = false,
		onSelectedChange,
		onShare,
		onRename,
		onMove,
		onDelete,
		onDragStartItem,
		onDragEndItem,
		dropDisabled = false,
		onDropItems
	}: {
		folder: Folder;
		href?: string;
		onclick?: () => void;
		subtitle?: string;
		/** True when the folder has an active Share Link — shows the shared mark. */
		shared?: boolean;
		index?: number;
		/** Play the staggered entrance. The page passes false after the first
		 * load so repeat navigations render instantly. */
		animate?: boolean;
		selected?: boolean;
		selectionActive?: boolean;
		/** `shift` is true for shift-clicks, for range selection at the page. */
		onSelectedChange?: (selected: boolean, shift?: boolean) => void;
		onShare?: () => void;
		onRename?: () => void;
		onMove?: () => void;
		onDelete?: () => void;
		onDragStartItem?: (event: DragEvent) => void;
		onDragEndItem?: () => void;
		/** True while this folder is itself being dragged — it can't receive the drop. */
		dropDisabled?: boolean;
		onDropItems?: () => void;
	} = $props();

	const hasMenu = $derived(!!(onRename && onMove && onDelete));

	// "Open" in the right-click menu mirrors the chip's primary click.
	const openAction = $derived(onclick ?? (href ? () => goto(href) : undefined));

	let dragging = $state(false);
	// Depth counter tolerates dragenter/leave firing for descendants, mirroring
	// the page-level upload overlay.
	let dropDepth = $state(0);
	const dropActive = $derived(dropDepth > 0 && !dropDisabled && !dragging);

	function onDragStart(event: DragEvent) {
		if (!onDragStartItem) return;
		dragging = true;
		onDragStartItem(event);
	}

	function onDragEnd() {
		dragging = false;
		onDragEndItem?.();
	}

	function onDragEnter(event: DragEvent) {
		if (!onDropItems || !draggingItems(event)) return;
		event.preventDefault();
		event.stopPropagation();
		dropDepth += 1;
	}

	function onDragOver(event: DragEvent) {
		if (!onDropItems || !draggingItems(event)) return;
		event.preventDefault();
		event.stopPropagation();
		if (event.dataTransfer) event.dataTransfer.dropEffect = dropDisabled ? 'none' : 'move';
	}

	function onDragLeave(event: DragEvent) {
		if (!draggingItems(event)) return;
		dropDepth = Math.max(0, dropDepth - 1);
	}

	function onDrop(event: DragEvent) {
		if (!onDropItems || !draggingItems(event)) return;
		event.preventDefault();
		event.stopPropagation();
		dropDepth = 0;
		if (!dropDisabled) onDropItems();
	}

	const openCls =
		'before:absolute before:inset-0 focus-visible:ring-ring/50 min-w-0 flex-1 rounded-sm text-left focus-visible:ring-3 focus-visible:outline-none';

	// Reveal utilities for the selection checkbox and kebab: hidden until the
	// tile is hovered/focused, pinned while relevant (selected, selection mode,
	// open menu), and always available on coarse pointers where hover doesn't exist.
	const revealCls =
		'opacity-0 transition-opacity duration-150 group-hover:opacity-100 group-focus-within:opacity-100 pointer-coarse:opacity-100';

	// Staggered entrance, capped so deep grids don't wait forever.
	const enterDelay = $derived(22 * Math.min(index, 12));

	// The click (which knows about Shift) fires just before onCheckedChange
	// (which doesn't), so a capture handler carries the modifier across.
	let shiftHeld = false;
</script>

<ItemContextMenu
	item={{ type: 'folder', folder }}
	onOpen={openAction}
	{onShare}
	{onRename}
	{onMove}
	{onDelete}
>
	{#snippet children(ctxProps)}
		<div
			{...ctxProps}
			role="presentation"
			style={animate ? `animation-delay: ${enterDelay}ms;` : undefined}
			draggable={onDragStartItem ? true : undefined}
			ondragstart={onDragStart}
			ondragend={onDragEnd}
			ondragenter={onDragEnter}
			ondragover={onDragOver}
			ondragleave={onDragLeave}
			ondrop={onDrop}
			class={cn(
				'group relative flex h-11 min-w-[150px] items-center gap-2.5 rounded-[10px] border px-3.5 transition-[color,background-color,border-color,box-shadow,transform,opacity] duration-150 ease-out',
				animate &&
					'animate-in fade-in slide-in-from-bottom-1.5 fill-mode-backwards [animation-duration:260ms] motion-reduce:animate-none',
				dropActive
					? 'border-primary bg-primary/10'
					: selected
						? 'border-primary ring-primary bg-accent/40 ring-[1.5px]'
						: 'bg-card hover:border-primary/40 hover:bg-accent/40',
				dragging ? 'opacity-50' : 'hover:shadow-sm'
			)}
		>
			<span class="text-muted-foreground relative flex size-6 shrink-0 items-center justify-center">
				<FolderIcon class="size-[15px]" />
				{#if onSelectedChange}
					<span
						role="presentation"
						onclickcapture={(event: MouseEvent) => (shiftHeld = event.shiftKey)}
						class={cn(
							'bg-card absolute inset-0 z-10 flex items-center justify-center rounded-md border',
							revealCls,
							(selected || selectionActive) && 'opacity-100',
							selected && 'border-primary/50'
						)}
					>
						<Checkbox
							checked={selected}
							onCheckedChange={(checked) => onSelectedChange(checked === true, shiftHeld)}
							aria-label="Select {folder.name}"
						/>
					</span>
				{/if}
			</span>

			{#if href}
				<a {href} draggable="false" aria-label={folder.name} class={openCls}>
					<span class="flex items-center gap-1.5">
						<span class="block truncate text-[13px] font-medium" title={folder.name}>
							{folder.name}
						</span>
						<span class="sr-only">{subtitle}</span>
						{#if shared}
							<Link2Icon class="text-muted-foreground size-3 shrink-0" />
							<span class="sr-only">Shared</span>
						{/if}
					</span>
				</a>
			{:else}
				<button type="button" {onclick} aria-label={folder.name} class={openCls}>
					<span class="flex items-center gap-1.5">
						<span class="block truncate text-[13px] font-medium" title={folder.name}>
							{folder.name}
						</span>
						<span class="sr-only">{subtitle}</span>
						{#if shared}
							<Link2Icon class="text-muted-foreground size-3 shrink-0" />
							<span class="sr-only">Shared</span>
						{/if}
					</span>
				</button>
			{/if}

			{#if hasMenu}
				<span
					class={cn('relative z-10 shrink-0', revealCls, 'has-[[data-state=open]]:opacity-100')}
				>
					<ItemMenu
						item={{ type: 'folder', folder }}
						onOpen={openAction}
						{onShare}
						onRename={onRename!}
						onMove={onMove!}
						onDelete={onDelete!}
					/>
				</span>
			{:else}
				<ChevronRightIcon
					class="group-hover:text-muted-foreground size-4 shrink-0 text-transparent transition-colors"
				/>
			{/if}
		</div>
	{/snippet}
</ItemContextMenu>
