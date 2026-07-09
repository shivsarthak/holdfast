<script lang="ts">
	import * as Sidebar from '$lib/components/ui/sidebar';
	import * as Breadcrumb from '$lib/components/ui/breadcrumb';
	import { Separator } from '$lib/components/ui/separator';
	import type { Snippet } from 'svelte';

	export interface Crumb {
		label: string;
		href?: string;
	}

	// Sticky top bar for authenticated pages: sidebar toggle, a breadcrumb trail,
	// and an optional actions slot on the right. The final crumb is the current
	// page (never a link); earlier crumbs link back up the tree.
	let { crumbs, actions }: { crumbs: Crumb[]; actions?: Snippet } = $props();
</script>

<header
	class="bg-background/80 sticky top-0 z-10 flex h-14 shrink-0 items-center gap-2 border-b px-4 backdrop-blur"
>
	<Sidebar.Trigger class="-ml-1" />
	<Separator orientation="vertical" class="mr-1 !h-4" />
	<Breadcrumb.Root>
		<Breadcrumb.List>
			{#each crumbs as crumb, i (crumb.label)}
				<Breadcrumb.Item>
					{#if i === crumbs.length - 1}
						<Breadcrumb.Page class="font-heading font-semibold">{crumb.label}</Breadcrumb.Page>
					{:else if crumb.href}
						<Breadcrumb.Link href={crumb.href}>{crumb.label}</Breadcrumb.Link>
					{:else}
						<span class="text-muted-foreground">{crumb.label}</span>
					{/if}
				</Breadcrumb.Item>
				{#if i < crumbs.length - 1}
					<Breadcrumb.Separator />
				{/if}
			{/each}
		</Breadcrumb.List>
	</Breadcrumb.Root>
	{#if actions}
		<div class="ml-auto flex items-center gap-2">
			{@render actions()}
		</div>
	{/if}
</header>
