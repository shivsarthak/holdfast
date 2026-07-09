<script lang="ts">
	import type { Folder } from '$lib/api';
	import FolderIcon from '@lucide/svelte/icons/folder';
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';

	// Canonical grid representation of a Folder across the app: a tactile tile with
	// an accent icon chip, name, and a hover lift + reveal chevron. Renders as an
	// anchor when `href` is given, otherwise a button driven by `onclick`. `index`
	// drives the staggered entrance so a grid of these animates in sequence.
	let {
		folder,
		href,
		onclick,
		subtitle = 'Folder',
		index = 0
	}: {
		folder: Folder;
		href?: string;
		onclick?: () => void;
		subtitle?: string;
		index?: number;
	} = $props();

	const cls =
		'tile-in group bg-card hover:border-primary/40 hover:bg-accent/40 focus-visible:ring-ring/60 flex w-full items-center gap-3 border p-3 text-left transition-[color,background-color,border-color,box-shadow,transform] duration-150 ease-out hover:-translate-y-px hover:shadow-sm focus-visible:ring-2 focus-visible:outline-none';
</script>

{#snippet body()}
	<span
		class="bg-primary/10 text-primary group-hover:bg-primary/15 flex size-10 shrink-0 items-center justify-center rounded-md transition-colors"
	>
		<FolderIcon class="size-5" />
	</span>
	<span class="min-w-0 flex-1">
		<span class="block truncate text-sm font-medium" title={folder.name}>{folder.name}</span>
		<span class="text-muted-foreground block text-xs">{subtitle}</span>
	</span>
	<ChevronRightIcon
		class="size-4 shrink-0 text-transparent transition-colors group-hover:text-muted-foreground"
	/>
{/snippet}

{#if href}
	<a {href} style="--i: {index};" class={cls}>{@render body()}</a>
{:else}
	<button type="button" {onclick} style="--i: {index};" class={cls}>{@render body()}</button>
{/if}

<style>
	@keyframes tile-in {
		from {
			opacity: 0;
			transform: translateY(6px);
		}
		to {
			opacity: 1;
			transform: none;
		}
	}
	@media (prefers-reduced-motion: no-preference) {
		.tile-in {
			animation: tile-in 260ms cubic-bezier(0.22, 1, 0.36, 1) backwards;
			animation-delay: calc(22ms * min(var(--i, 0), 12));
		}
	}
</style>
