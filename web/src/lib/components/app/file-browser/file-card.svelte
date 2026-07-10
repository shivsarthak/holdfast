<script lang="ts">
	import { api, type ListedFile } from '$lib/api';
	import { cn } from '$lib/utils';
	import { Checkbox } from '$lib/components/ui/checkbox';
	import ItemMenu from './item-menu.svelte';
	import { fileKind } from './file-kind';
	import FileThumbnail from './file-thumbnail.svelte';
	import { formatBytes } from '$lib/format';
	import Share2Icon from '@lucide/svelte/icons/share-2';

	// Canonical grid representation of a File: a preview tile (thumbnail or the
	// backend's rendered type-placeholder) over a name + type · size caption.
	// Clicking downloads the file. `index` drives the staggered entrance.
	//
	// File-operations affordances are opt-in via callbacks: a selection
	// checkbox floats over the thumbnail's top-left, a kebab menu over its
	// top-right, and the tile can be dragged onto a folder to move it. All
	// reveal on hover/focus, stay pinned while relevant, and are always shown
	// on coarse pointers.
	let {
		file,
		shared = false,
		index = 0,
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
		/** True when the file has an active Share Link — shows the shared mark. */
		shared?: boolean;
		index?: number;
		selected?: boolean;
		selectionActive?: boolean;
		onSelectedChange?: (selected: boolean) => void;
		onShare?: () => void;
		onRename?: () => void;
		onMove?: () => void;
		onCopy?: () => void;
		onDuplicate?: () => void;
		onDelete?: () => void;
		onDragStartItem?: (event: DragEvent) => void;
		onDragEndItem?: () => void;
	} = $props();

	const kind = $derived(fileKind(file.content_type));
	const Icon = $derived(kind.icon);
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

	// Staggered entrance, capped so deep grids don't wait forever.
	const enterDelay = $derived(22 * Math.min(index, 12));
</script>

<div
	role="presentation"
	style="animation-delay: {enterDelay}ms;"
	draggable={onDragStartItem ? true : undefined}
	ondragstart={onDragStart}
	ondragend={onDragEnd}
	class={cn(
		'group relative flex flex-col overflow-hidden rounded-lg border transition-[color,background-color,border-color,box-shadow,transform,opacity] duration-150 ease-out',
		'animate-in fade-in slide-in-from-bottom-1.5 fill-mode-backwards [animation-duration:260ms] motion-reduce:animate-none',
		selected ? 'border-primary/50 bg-primary/5' : 'bg-card hover:border-primary/40',
		dragging ? 'opacity-50' : 'hover:-translate-y-px hover:shadow-sm'
	)}
>
	<a
		href={api.fileDownloadUrl(file.id)}
		download
		draggable="false"
		class="focus-visible:ring-ring/50 flex flex-col before:absolute before:inset-0 focus-visible:ring-3 focus-visible:ring-inset focus-visible:outline-none"
	>
		<div class="aspect-[4/3] overflow-hidden border-b">
			<FileThumbnail {file} />
		</div>
		<div class="flex items-start gap-2 p-2.5">
			<Icon class="text-muted-foreground mt-0.5 size-4 shrink-0" />
			<div class="min-w-0 flex-1">
				<p class="truncate text-sm font-medium" title={file.name}>{file.name}</p>
				<p class="text-muted-foreground flex items-center gap-1 text-xs">
					<span class="truncate">{kind.label} · {formatBytes(file.size_bytes)}</span>
					{#if shared}
						<span aria-hidden="true">·</span>
						<Share2Icon class="size-3 shrink-0" />
						<span class="sr-only">Shared</span>
					{/if}
				</p>
			</div>
		</div>
	</a>

	{#if onSelectedChange}
		<span
			class={cn(
				'absolute top-2 left-2 z-10',
				revealCls,
				(selected || selectionActive) && 'opacity-100'
			)}
		>
			<span
				class={cn(
					'bg-card flex size-6 items-center justify-center rounded-md border shadow-sm',
					selected && 'border-primary/50'
				)}
			>
				<Checkbox
					checked={selected}
					onCheckedChange={(checked) => onSelectedChange(checked === true)}
					aria-label="Select {file.name}"
				/>
			</span>
		</span>
	{/if}

	{#if hasMenu}
		<span
			class={cn('absolute top-2 right-2 z-10', revealCls, 'has-[[data-state=open]]:opacity-100')}
		>
			<ItemMenu
				item={{ type: 'file', file }}
				{onShare}
				onRename={onRename!}
				onMove={onMove!}
				{onCopy}
				{onDuplicate}
				onDelete={onDelete!}
				class="bg-card/90 border shadow-sm backdrop-blur-sm"
			/>
		</span>
	{/if}
</div>
