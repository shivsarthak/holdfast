<script lang="ts">
	import * as Sidebar from '$lib/components/ui/sidebar';
	import * as Breadcrumb from '$lib/components/ui/breadcrumb';
	import { Separator } from '$lib/components/ui/separator';
	import SearchCommand from '$lib/components/app/search-command.svelte';
	import { draggingItems } from '$lib/components/app/file-browser/dnd';
	import { cn } from '$lib/utils';
	import type { Snippet } from 'svelte';

	export interface Crumb {
		label: string;
		href?: string;
		/** Set (with `oncrumbdrop`) to let this crumb accept dragged browser items. */
		dropId?: string;
	}

	// Sticky top bar for authenticated pages: sidebar toggle, a breadcrumb trail,
	// and on the right the ⌘K search entry followed by an optional actions slot.
	// The final crumb is the current page (never a link); earlier crumbs link
	// back up the tree.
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

<header
	class="bg-background/80 sticky top-0 z-10 flex h-14 shrink-0 items-center gap-2 border-b px-4 backdrop-blur"
>
	<Sidebar.Trigger class="-ml-1" />
	<Separator orientation="vertical" class="mr-1 !h-4" />
	<!-- min-w-0 + nowrap + truncate keep the trail on one line: a long folder
	     name shortens with an ellipsis instead of wrapping the h-14 header or
	     pushing the actions off-screen on small viewports. -->
	<Breadcrumb.Root class="min-w-0">
		<Breadcrumb.List class="flex-nowrap">
			{#each crumbs as crumb, i (i)}
				<Breadcrumb.Item class="min-w-0">
					{#if i === crumbs.length - 1}
						<Breadcrumb.Page class="font-heading truncate font-semibold">
							{crumb.label}
						</Breadcrumb.Page>
					{:else if crumb.href}
						<span
							role="presentation"
							class={cn(
								'min-w-0 truncate',
								crumb.dropId && '-mx-1.5 -my-1 rounded-md px-1.5 py-1',
								crumb.dropId && dropCrumbId === crumb.dropId && 'bg-primary/10 text-primary'
							)}
							ondragover={crumb.dropId
								? (event: DragEvent) => crumbDragOver(event, crumb.dropId!)
								: undefined}
							ondragleave={crumb.dropId
								? (event: DragEvent) => crumbDragLeave(event, crumb.dropId!)
								: undefined}
							ondrop={crumb.dropId
								? (event: DragEvent) => crumbDrop(event, crumb.dropId!)
								: undefined}
						>
							<Breadcrumb.Link href={crumb.href}>{crumb.label}</Breadcrumb.Link>
						</span>
					{:else}
						<span class="text-muted-foreground min-w-0 truncate">{crumb.label}</span>
					{/if}
				</Breadcrumb.Item>
				{#if i < crumbs.length - 1}
					<Breadcrumb.Separator />
				{/if}
			{/each}
		</Breadcrumb.List>
	</Breadcrumb.Root>
	<div class="ml-auto flex shrink-0 items-center gap-2">
		<SearchCommand />
		{#if actions}
			{@render actions()}
		{/if}
	</div>
</header>
