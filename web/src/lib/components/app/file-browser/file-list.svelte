<script lang="ts">
	import * as Table from '$lib/components/ui/table';
	import { Button } from '$lib/components/ui/button';
	import { api, type Folder, type ListedFile } from '$lib/api';
	import { fileKind } from './file-kind';
	import { formatBytes } from '$lib/format';
	import FolderIcon from '@lucide/svelte/icons/folder';
	import ChevronUpIcon from '@lucide/svelte/icons/chevron-up';
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import ChevronsUpDownIcon from '@lucide/svelte/icons/chevrons-up-down';
	import DownloadIcon from '@lucide/svelte/icons/download';

	export type FileSortKey = 'name' | 'size';
	export type SortDir = 'asc' | 'desc';

	// Canonical list/table view of a folder's contents. Mirrors the admin users
	// table design: a rounded-border container, a muted sticky-feeling header with
	// sortable column buttons and `aria-sort`, folders grouped first. Rows are
	// rendered from the pre-sorted arrays; the header buttons drive the shared
	// sort state (bindable) that the parent uses to order both this and the grid.
	let {
		folders,
		files,
		sortKey = $bindable('name'),
		sortDir = $bindable('asc'),
		onOpenFolder
	}: {
		folders: Folder[];
		files: ListedFile[];
		sortKey?: FileSortKey;
		sortDir?: SortDir;
		onOpenFolder: (id: string) => void;
	} = $props();

	function toggleSort(key: FileSortKey) {
		if (sortKey === key) sortDir = sortDir === 'asc' ? 'desc' : 'asc';
		else {
			sortKey = key;
			sortDir = 'asc';
		}
	}
</script>

{#snippet sortHeader(key: FileSortKey, label: string, alignRight = false)}
	<Table.Head
		class={alignRight ? 'w-28 text-right' : undefined}
		aria-sort={sortKey === key ? (sortDir === 'asc' ? 'ascending' : 'descending') : 'none'}
	>
		<Button
			variant="ghost"
			size="sm"
			class="text-muted-foreground hover:text-foreground h-8 text-xs font-medium {alignRight
				? ''
				: '-ms-2.5'}"
			onclick={() => toggleSort(key)}
		>
			{label}
			{#if sortKey === key && sortDir === 'asc'}
				<ChevronUpIcon data-icon="inline-end" />
			{:else if sortKey === key && sortDir === 'desc'}
				<ChevronDownIcon data-icon="inline-end" />
			{:else}
				<ChevronsUpDownIcon data-icon="inline-end" class="text-muted-foreground" />
			{/if}
		</Button>
	</Table.Head>
{/snippet}

<div class="overflow-hidden rounded-md border">
	<Table.Root>
		<Table.Header>
			<Table.Row class="bg-muted/50 hover:bg-muted/50">
				{@render sortHeader('name', 'Name')}
				<Table.Head class="w-32">Type</Table.Head>
				{@render sortHeader('size', 'Size', true)}
				<Table.Head class="w-0 text-right"><span class="sr-only">Actions</span></Table.Head>
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each folders as folder (folder.id)}
				<Table.Row>
					<Table.Cell>
						<button
							type="button"
							onclick={() => onOpenFolder(folder.id)}
							class="group focus-visible:ring-ring/60 flex items-center gap-3 text-left focus-visible:ring-2 focus-visible:outline-none"
						>
							<span
								class="bg-primary/10 text-primary flex size-7 shrink-0 items-center justify-center rounded-md"
							>
								<FolderIcon class="size-4" />
							</span>
							<span class="group-hover:text-primary truncate font-medium transition-colors">
								{folder.name}
							</span>
						</button>
					</Table.Cell>
					<Table.Cell class="text-muted-foreground">Folder</Table.Cell>
					<Table.Cell class="text-muted-foreground text-right">—</Table.Cell>
					<Table.Cell></Table.Cell>
				</Table.Row>
			{/each}
			{#each files as file (file.id)}
				{@const kind = fileKind(file.content_type)}
				{@const Icon = kind.icon}
				<Table.Row>
					<Table.Cell>
						<a
							href={api.fileDownloadUrl(file.id)}
							download
							class="group focus-visible:ring-ring/60 flex items-center gap-3 focus-visible:ring-2 focus-visible:outline-none"
						>
							<span class="text-muted-foreground flex size-7 shrink-0 items-center justify-center">
								<Icon class="size-4" />
							</span>
							<span class="group-hover:text-primary truncate font-medium transition-colors">
								{file.name}
							</span>
						</a>
					</Table.Cell>
					<Table.Cell class="text-muted-foreground">{kind.label}</Table.Cell>
					<Table.Cell class="text-muted-foreground text-right text-sm tabular-nums">
						{formatBytes(file.size_bytes)}
					</Table.Cell>
					<Table.Cell class="text-right">
						<Button
							variant="ghost"
							size="icon-sm"
							href={api.fileDownloadUrl(file.id)}
							download={file.name}
							class="text-muted-foreground hover:text-foreground"
							aria-label="Download {file.name}"
						>
							<DownloadIcon />
						</Button>
					</Table.Cell>
				</Table.Row>
			{/each}
		</Table.Body>
	</Table.Root>
</div>
