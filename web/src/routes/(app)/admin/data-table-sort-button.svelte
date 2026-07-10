<script lang="ts">
	import type { Column } from '@tanstack/table-core';
	import type { ManagedUser } from '$lib/api';
	import { Button } from '$lib/components/ui/button';
	import { cn } from '$lib/utils';
	import ChevronUpIcon from '@lucide/svelte/icons/chevron-up';
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import ChevronsUpDownIcon from '@lucide/svelte/icons/chevrons-up-down';

	// Sortable column header, styled exactly like the file list's sort headers
	// (ghost button blending into the uppercase muted header row). Reads the live
	// sort state off the column so the direction indicator stays in sync. The
	// negative start margin optically aligns the label with the cell text below;
	// right-aligned columns skip it, matching FileList.
	let {
		column,
		label,
		alignRight = false
	}: { column: Column<ManagedUser, unknown>; label: string; alignRight?: boolean } = $props();

	const sorted = $derived(column.getIsSorted());
</script>

<Button
	variant="ghost"
	size="sm"
	class={cn(
		'text-muted-foreground hover:text-foreground h-7 text-[11px] font-semibold tracking-[.06em] uppercase',
		sorted && 'text-foreground',
		alignRight ? '-me-2.5' : '-ms-2.5'
	)}
	onclick={() => column.toggleSorting(sorted === 'asc')}
>
	{label}
	{#if sorted === 'asc'}
		<ChevronUpIcon data-icon="inline-end" aria-hidden="true" />
	{:else if sorted === 'desc'}
		<ChevronDownIcon data-icon="inline-end" aria-hidden="true" />
	{:else}
		<ChevronsUpDownIcon data-icon="inline-end" class="opacity-60" aria-hidden="true" />
	{/if}
</Button>
