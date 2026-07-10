<script lang="ts">
	import { draggingItems } from '$lib/components/app/file-browser/dnd';
	import { cn } from '$lib/utils';
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';
	import type { Snippet } from 'svelte';

	export interface Crumb {
		label: string;
		href?: string;
		/** Set (with `oncrumbdrop`) to let this crumb accept dragged browser items. */
		dropId?: string;
	}

	// The content-area header row from the design: a 15px breadcrumb trail on the
	// left ("Home › Photos", ancestors muted, current bold) and the page's action
	// controls on the right. The global chrome (search, theme, account) lives in
	// the top bar; this row belongs to the page.
	//
	// Pages that support drag-to-move (the file browser) mark ancestor crumbs
	// with a `dropId` and handle `oncrumbdrop` — dragging items onto a crumb
	// moves them up the tree, the same gesture Finder and Drive teach.
	let {
		crumbs,
		actions,
		oncrumbdrop
	}: { crumbs: Crumb[]; actions?: Snippet; oncrumbdrop?: (dropId: string) => void } = $props();

	let dropCrumbId = $state<string | null>(null);

	function crumbDragOver(event: DragEvent, dropId: string) {
		if (!oncrumbdrop || !draggingItems(event)) return;
		event.preventDefault();
		if (event.dataTransfer) event.dataTransfer.dropEffect = 'move';
		dropCrumbId = dropId;
	}

	function crumbDragLeave(event: DragEvent, dropId: string) {
		if (!draggingItems(event)) return;
		if (dropCrumbId === dropId) dropCrumbId = null;
	}

	function crumbDrop(event: DragEvent, dropId: string) {
		if (!oncrumbdrop || !draggingItems(event)) return;
		event.preventDefault();
		dropCrumbId = null;
		oncrumbdrop(dropId);
	}
</script>

<div class="flex shrink-0 items-center justify-between gap-3 px-4 pt-5 md:px-6">
	<!-- min-w-0 + nowrap + truncate keep the trail on one line: a long folder
	     name shortens with an ellipsis instead of wrapping the row or pushing
	     the actions off-screen on small viewports. -->
	<nav aria-label="Breadcrumb" class="flex min-w-0 items-center gap-[7px] text-[15px]">
		{#each crumbs as crumb, i (i)}
			{#if i === crumbs.length - 1}
				<span aria-current="page" class="min-w-0 truncate font-bold">{crumb.label}</span>
			{:else if crumb.href}
				<span
					role="presentation"
					class={cn(
						'text-muted-foreground min-w-0 truncate',
						crumb.dropId && '-mx-1.5 -my-1 rounded-md px-1.5 py-1',
						crumb.dropId && dropCrumbId === crumb.dropId && 'bg-primary/10 text-primary'
					)}
					ondragover={crumb.dropId
						? (event: DragEvent) => crumbDragOver(event, crumb.dropId!)
						: undefined}
					ondragleave={crumb.dropId
						? (event: DragEvent) => crumbDragLeave(event, crumb.dropId!)
						: undefined}
					ondrop={crumb.dropId ? (event: DragEvent) => crumbDrop(event, crumb.dropId!) : undefined}
				>
					<a href={crumb.href} class="hover:text-foreground transition-colors">{crumb.label}</a>
				</span>
			{:else}
				<span class="text-muted-foreground min-w-0 truncate">{crumb.label}</span>
			{/if}
			{#if i < crumbs.length - 1}
				<ChevronRightIcon class="text-muted-foreground size-3 shrink-0" />
			{/if}
		{/each}
	</nav>
	{#if actions}
		<div class="flex shrink-0 items-center gap-2">
			{@render actions()}
		</div>
	{/if}
</div>
