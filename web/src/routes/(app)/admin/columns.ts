import type { ColumnDef, RowData } from '@tanstack/table-core';
import { renderComponent } from '$lib/components/ui/data-table';
import type { ManagedUser } from '$lib/api';
import DataTableSortButton from './data-table-sort-button.svelte';
import DataTableUsername from './data-table-username.svelte';
import DataTableRole from './data-table-role.svelte';
import DataTableTimestamp from './data-table-timestamp.svelte';
import DataTableBytes from './data-table-bytes.svelte';
import DataTableActions from './data-table-actions.svelte';

// Per-column alignment, applied to both the header cell and the body cells by
// the DataTable wrapper. Right-align numeric/action columns.
declare module '@tanstack/table-core' {
	// eslint-disable-next-line @typescript-eslint/no-unused-vars
	interface ColumnMeta<TData extends RowData, TValue> {
		headClass?: string;
		cellClass?: string;
	}
}

// Column model for the user-management table. Actions need a page-level handler
// (open the confirm dialog), so columns are produced by a factory that closes
// over `onRequestDelete` rather than being a static export.
export function createColumns(
	onRequestDelete: (user: ManagedUser) => void
): ColumnDef<ManagedUser>[] {
	return [
		{
			accessorKey: 'username',
			header: ({ column }) => renderComponent(DataTableSortButton, { column, label: 'Username' }),
			cell: ({ row }) => renderComponent(DataTableUsername, { user: row.original }),
			// Cap the username column so a short name doesn't sprawl it across the
			// whole table; long names truncate within this width.
			meta: { headClass: 'w-[36ch]', cellClass: 'w-[36ch] max-w-[36ch]' }
		},
		{
			accessorKey: 'role',
			header: ({ column }) => renderComponent(DataTableSortButton, { column, label: 'Role' }),
			cell: ({ row }) => renderComponent(DataTableRole, { role: row.original.role }),
			// Sort admins/users into stable groups when the column is toggled.
			sortingFn: (a, b) => a.original.role.localeCompare(b.original.role)
		},
		{
			accessorKey: 'last_login_at',
			enableGlobalFilter: false,
			header: ({ column }) => renderComponent(DataTableSortButton, { column, label: 'Last login' }),
			cell: ({ row }) =>
				renderComponent(DataTableTimestamp, { iso: row.original.last_login_at, relative: true }),
			// Nulls (never signed in) sort as the oldest.
			sortingFn: (a, b) =>
				(a.original.last_login_at ?? '').localeCompare(b.original.last_login_at ?? '')
		},
		{
			accessorKey: 'created_at',
			enableGlobalFilter: false,
			header: ({ column }) => renderComponent(DataTableSortButton, { column, label: 'Created' }),
			cell: ({ row }) => renderComponent(DataTableTimestamp, { iso: row.original.created_at })
		},
		{
			accessorKey: 'used_bytes',
			enableGlobalFilter: false,
			header: ({ column }) => renderComponent(DataTableSortButton, { column, label: 'Storage' }),
			cell: ({ row }) => renderComponent(DataTableBytes, { bytes: row.original.used_bytes }),
			meta: { headClass: 'text-right', cellClass: 'text-right' }
		},
		{
			id: 'actions',
			enableSorting: false,
			enableHiding: false,
			cell: ({ row }) => renderComponent(DataTableActions, { user: row.original, onRequestDelete }),
			meta: { headClass: 'w-0', cellClass: 'text-right' }
		}
	];
}
