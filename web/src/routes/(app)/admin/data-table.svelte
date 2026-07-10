<script lang="ts" generics="TData, TValue">
	import {
		type ColumnDef,
		type SortingState,
		getCoreRowModel,
		getFilteredRowModel,
		getSortedRowModel
	} from '@tanstack/table-core';
	import { createSvelteTable, FlexRender } from '$lib/components/ui/data-table';
	import type { Column } from '@tanstack/table-core';
	import * as Table from '$lib/components/ui/table';
	import * as InputGroup from '$lib/components/ui/input-group';
	import { cn } from '$lib/utils';
	import SearchIcon from '@lucide/svelte/icons/search';

	let { data, columns }: { columns: ColumnDef<TData, TValue>[]; data: TData[] } = $props();

	let sorting = $state<SortingState>([]);
	let globalFilter = $state('');

	const table = createSvelteTable({
		get data() {
			return data;
		},
		get columns() {
			return columns;
		},
		state: {
			get sorting() {
				return sorting;
			},
			get globalFilter() {
				return globalFilter;
			}
		},
		onSortingChange: (updater) => {
			sorting = typeof updater === 'function' ? updater(sorting) : updater;
		},
		onGlobalFilterChange: (updater) => {
			globalFilter = typeof updater === 'function' ? updater(globalFilter) : updater;
		},
		// Search across the visible text columns (username + role) so the
		// "Filter users…" affordance matches what the placeholder promises.
		globalFilterFn: 'includesString',
		getCoreRowModel: getCoreRowModel(),
		getSortedRowModel: getSortedRowModel(),
		getFilteredRowModel: getFilteredRowModel()
	});

	const rowCount = $derived(table.getFilteredRowModel().rows.length);

	// Per-column layout comes from each column's `meta` (see columns.ts): username
	// absorbs slack, numeric/action columns right-align, actions stays hairline-thin.
	function headClass(column: Column<TData, unknown>): string | undefined {
		return cn(column.columnDef.meta?.headClass);
	}
	function cellClass(column: Column<TData, unknown>): string | undefined {
		return cn(column.columnDef.meta?.cellClass);
	}
</script>

<div class="flex w-full flex-col gap-4">
	<div class="flex items-center justify-between gap-2">
		<InputGroup.Root class="bg-card w-full max-w-xs rounded-[9px]">
			<InputGroup.Addon>
				<SearchIcon />
			</InputGroup.Addon>
			<InputGroup.Input
				placeholder="Filter users…"
				value={globalFilter}
				oninput={(e) => (globalFilter = e.currentTarget.value)}
				aria-label="Filter users by name or role"
			/>
		</InputGroup.Root>
		<p
			class="text-muted-foreground font-mono text-[11px] whitespace-nowrap"
			role="status"
			aria-live="polite"
		>
			{rowCount}
			{rowCount === 1 ? 'user' : 'users'}
		</p>
	</div>

	<div class="bg-card overflow-hidden rounded-[11px] border">
		<Table.Root>
			<Table.Header>
				{#each table.getHeaderGroups() as headerGroup (headerGroup.id)}
					<Table.Row class="hover:bg-transparent">
						{#each headerGroup.headers as header (header.id)}
							{@const sorted = header.column.getCanSort() ? header.column.getIsSorted() : false}
							<Table.Head
								colspan={header.colSpan}
								class={cn(
									'text-muted-foreground h-[38px] px-3 text-[11px] font-semibold tracking-[.06em] uppercase',
									headClass(header.column)
								)}
								aria-sort={header.column.getCanSort()
									? sorted === 'asc'
										? 'ascending'
										: sorted === 'desc'
											? 'descending'
											: 'none'
									: undefined}
							>
								{#if !header.isPlaceholder}
									<FlexRender
										content={header.column.columnDef.header}
										context={header.getContext()}
									/>
								{/if}
							</Table.Head>
						{/each}
					</Table.Row>
				{/each}
			</Table.Header>
			<Table.Body>
				{#each table.getRowModel().rows as row (row.id)}
					<Table.Row data-state={row.getIsSelected() && 'selected'} class="h-[44px]">
						{#each row.getVisibleCells() as cell (cell.id)}
							<Table.Cell class={cn('px-3', cellClass(cell.column))}>
								<FlexRender content={cell.column.columnDef.cell} context={cell.getContext()} />
							</Table.Cell>
						{/each}
					</Table.Row>
				{:else}
					<Table.Row>
						<Table.Cell colspan={columns.length} class="text-muted-foreground h-24 text-center">
							{#if globalFilter}
								No users match “{globalFilter}”.
							{:else}
								No users.
							{/if}
						</Table.Cell>
					</Table.Row>
				{/each}
			</Table.Body>
		</Table.Root>
	</div>
</div>
