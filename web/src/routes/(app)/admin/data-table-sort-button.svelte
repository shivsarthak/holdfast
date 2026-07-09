<script lang="ts">
	import type { Column } from '@tanstack/table-core';
	import type { ManagedUser } from '$lib/api';
	import { Button } from '$lib/components/ui/button';
	import ChevronUpIcon from '@lucide/svelte/icons/chevron-up';
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import ChevronsUpDownIcon from '@lucide/svelte/icons/chevrons-up-down';

	// Sortable column header. Reads the live sort state off the column so the
	// direction indicator stays in sync as the user toggles it.
	let { column, label }: { column: Column<ManagedUser, unknown>; label: string } = $props();

	const sorted = $derived(column.getIsSorted());
</script>

<Button
	variant="ghost"
	size="sm"
	class="text-muted-foreground hover:text-foreground -ms-2.5 h-8 text-xs font-medium data-[state=open]:bg-accent"
	onclick={() => column.toggleSorting(sorted === 'asc')}
>
	{label}
	{#if sorted === 'asc'}
		<ChevronUpIcon data-icon="inline-end" />
	{:else if sorted === 'desc'}
		<ChevronDownIcon data-icon="inline-end" />
	{:else}
		<ChevronsUpDownIcon data-icon="inline-end" class="text-muted-foreground" />
	{/if}
</Button>
