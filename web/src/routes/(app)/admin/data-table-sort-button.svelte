<script lang="ts">
	import type { Column } from '@tanstack/table-core';
	import type { ManagedUser } from '$lib/api';
	import ArrowUpIcon from '@lucide/svelte/icons/arrow-up';
	import ArrowDownIcon from '@lucide/svelte/icons/arrow-down';
	import ChevronsUpDownIcon from '@lucide/svelte/icons/chevrons-up-down';

	// Sortable column header. Reads the live sort state off the column so the
	// direction indicator stays in sync as the user toggles it. Styled to blend
	// into the uppercase muted header row rather than look like a button.
	let { column, label }: { column: Column<ManagedUser, unknown>; label: string } = $props();

	const sorted = $derived(column.getIsSorted());
</script>

<button
	type="button"
	class="text-muted-foreground hover:text-foreground inline-flex items-center gap-1 text-[11px] font-semibold tracking-[.06em] uppercase transition-colors {sorted
		? 'text-foreground'
		: ''}"
	onclick={() => column.toggleSorting(sorted === 'asc')}
>
	{label}
	{#if sorted === 'asc'}
		<ArrowUpIcon class="size-3" aria-hidden="true" />
	{:else if sorted === 'desc'}
		<ArrowDownIcon class="size-3" aria-hidden="true" />
	{:else}
		<ChevronsUpDownIcon class="size-3 opacity-60" aria-hidden="true" />
	{/if}
</button>
