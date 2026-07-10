<script lang="ts">
	import type { ListedFile } from '$lib/api';
	import { cn } from '$lib/utils';
	import { Checkbox } from '$lib/components/ui/checkbox';
	import ItemMenu from './item-menu.svelte';
	import ItemContextMenu from './item-context-menu.svelte';
	import FileThumbnail from './file-thumbnail.svelte';
	import { formatBytes } from '$lib/format';
	import Link2Icon from '@lucide/svelte/icons/link-2';

	// Canonical grid representation of a File: a preview tile (thumbnail or the
	// design's kind placeholder) over a name + mono size caption. Clicking the
	// tile opens the file's full-screen preview (`onOpen`); the details panel is
	// reached via checkbox selection or the context menu (`onDetails`). `index`
	// drives the staggered entrance.
	//
	// File-operations affordances are opt-in via callbacks: a selection
	// checkbox floats over the thumbnail's top-left, a kebab menu over its
	// top-right, and the tile can be dragged onto a folder to move it. All
	// reveal on hover/focus, stay pinned while relevant, and are always shown
	// on coarse pointers.
	let {
		file,
		onOpen,
		onDetails,
		shared = false,
		index = 0,
		animate = true,
		selected = false,
		selectionActive = false,
		onSelectedChange,
		onShare,
		onRename,
		onMove,
		onCopy,
		onDuplicate,
		onDelete,
		onDragStartItem,
		onDragEndItem
	}: {
		file: ListedFile;
		/** Open the file's full-screen preview. The tile's primary click. */
		onOpen?: () => void;
		/** Open the file's details panel (context-menu secondary). */
		onDetails?: () => void;
		/** True when the file has an active Share Link — shows the shared mark. */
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
		onCopy?: () => void;
		onDuplicate?: () => void;
		onDelete?: () => void;
		onDragStartItem?: (event: DragEvent) => void;
		onDragEndItem?: () => void;
	} = $props();

	const hasMenu = $derived(!!(onRename && onMove && onDelete));

	let dragging = $state(false);

	function onDragStart(event: DragEvent) {
		if (!onDragStartItem) return;
		dragging = true;
		onDragStartItem(event);
	}

	function onDragEnd() {
		dragging = false;
		onDragEndItem?.();
	}

	const revealCls =
		'opacity-0 transition-opacity duration-150 group-hover:opacity-100 group-focus-within:opacity-100 pointer-coarse:opacity-100';

	// The click (which knows about Shift) fires just before onCheckedChange
	// (which doesn't), so a capture handler carries the modifier across.
	let shiftHeld = false;

	// Staggered entrance, capped so deep grids don't wait forever.
	const enterDelay = $derived(22 * Math.min(index, 12));
</script>

<ItemContextMenu
	item={{ type: 'file', file }}
	{onOpen}
	{onDetails}
	{onShare}
	{onRename}
	{onMove}
	{onCopy}
	{onDuplicate}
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
			class={cn(
				'group bg-card relative flex flex-col overflow-hidden rounded-[11px] border transition-[color,background-color,border-color,box-shadow,transform,opacity] duration-150 ease-out',
				animate &&
					'animate-in fade-in slide-in-from-bottom-1.5 fill-mode-backwards [animation-duration:260ms] motion-reduce:animate-none',
				selected ? 'border-primary ring-primary ring-[1.5px]' : 'hover:border-primary/40',
				dragging ? 'opacity-50' : 'hover:-translate-y-px hover:shadow-sm'
			)}
		>
			<button
				type="button"
				onclick={onOpen}
				aria-label="Preview {file.name}"
				class="focus-visible:ring-ring/50 flex flex-col text-left before:absolute before:inset-0 focus-visible:ring-3 focus-visible:ring-inset focus-visible:outline-none"
			>
				<div class="h-[92px] overflow-hidden">
					<FileThumbnail {file} />
				</div>
				<div class="flex min-w-0 flex-col gap-0.5 p-[9px_11px]">
					<p class="truncate text-[13px] font-medium" title={file.name}>{file.name}</p>
					<p class="text-muted-foreground flex items-center gap-1 font-mono text-[11.5px]">
						<span class="truncate">{formatBytes(file.size_bytes)}</span>
						{#if shared}
							<span aria-hidden="true">·</span>
							<Link2Icon class="size-3 shrink-0" />
							<span class="sr-only">Shared</span>
						{/if}
					</p>
				</div>
			</button>

			{#if onSelectedChange}
				<span
					class={cn(
						'absolute top-2 left-2 z-10',
						revealCls,
						(selected || selectionActive) && 'opacity-100'
					)}
				>
					<span
						role="presentation"
						onclickcapture={(event: MouseEvent) => (shiftHeld = event.shiftKey)}
						class={cn(
							'bg-card flex size-6 items-center justify-center rounded-md border shadow-sm',
							selected && 'border-primary/50'
						)}
					>
						<Checkbox
							checked={selected}
							onCheckedChange={(checked) => onSelectedChange(checked === true, shiftHeld)}
							aria-label="Select {file.name}"
						/>
					</span>
				</span>
			{/if}

			{#if hasMenu}
				<span
					class={cn(
						'absolute top-2 right-2 z-10',
						revealCls,
						'has-[[data-state=open]]:opacity-100'
					)}
				>
					<ItemMenu
						item={{ type: 'file', file }}
						{onOpen}
						{onDetails}
						{onShare}
						onRename={onRename!}
						onMove={onMove!}
						{onCopy}
						{onDuplicate}
						onDelete={onDelete!}
						class="bg-card border shadow-sm"
					/>
				</span>
			{/if}
		</div>
	{/snippet}
</ItemContextMenu>
