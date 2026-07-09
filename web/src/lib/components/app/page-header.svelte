<script lang="ts">
	import * as Sidebar from '$lib/components/ui/sidebar';
	import { Separator } from '$lib/components/ui/separator';
	import type { Snippet } from 'svelte';

	// Sticky top bar for authenticated pages: the sidebar toggle, a page title,
	// and an optional actions slot on the right.
	let { title, actions }: { title: string; actions?: Snippet } = $props();
</script>

<header
	class="bg-background/80 sticky top-0 z-10 flex h-14 shrink-0 items-center gap-2 border-b px-4 backdrop-blur"
>
	<Sidebar.Trigger class="-ml-1" />
	<Separator orientation="vertical" class="mr-1 !h-4" />
	<h1 class="font-heading text-base font-semibold">{title}</h1>
	{#if actions}
		<div class="ml-auto flex items-center gap-2">
			{@render actions()}
		</div>
	{/if}
</header>
