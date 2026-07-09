<script lang="ts">
	import PageHeader from '$lib/components/app/page-header.svelte';
	import * as Empty from '$lib/components/ui/empty';
	import { Button } from '$lib/components/ui/button';
	import { Skeleton } from '$lib/components/ui/skeleton';
	import { api, type FolderContents } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import Trash2Icon from '@lucide/svelte/icons/trash-2';
	import FileIcon from '@lucide/svelte/icons/file';
	import FolderIcon from '@lucide/svelte/icons/folder';
	import RotateCcwIcon from '@lucide/svelte/icons/rotate-ccw';

	let contents = $state<FolderContents | null>(null);
	const isEmpty = $derived(
		contents !== null && contents.files.length === 0 && contents.folders.length === 0
	);

	async function load() {
		try {
			contents = await api.listTrash();
		} catch (error) {
			toast.error(error instanceof Error ? error.message : 'Could not load trash.');
		}
	}

	$effect(() => {
		load();
	});

	async function restoreFile(id: string) {
		await api.restoreFile(id);
		toast.success('File restored.');
		await load();
	}

	async function restoreFolder(id: string) {
		await api.restoreFolder(id);
		toast.success('Folder restored.');
		await load();
	}

	async function emptyTrash() {
		await api.emptyTrash();
		toast.success('Trash emptied.');
		await load();
	}
</script>

<svelte:head><title>Trash · Cloud</title></svelte:head>

<PageHeader title="Trash">
	{#snippet actions()}
		<Button variant="outline" size="sm" disabled={isEmpty} onclick={emptyTrash}>
			<Trash2Icon data-icon="inline-start" />
			Empty trash
		</Button>
	{/snippet}
</PageHeader>

<div class="flex flex-1 flex-col gap-2 p-4 md:p-6">
	{#if contents === null}
		<div class="flex flex-col gap-2">
			{#each Array(3), i (i)}
				<Skeleton class="h-12 w-full" />
			{/each}
		</div>
	{:else if isEmpty}
		<Empty.Root>
			<Empty.Header>
				<Empty.Media variant="icon"><Trash2Icon /></Empty.Media>
				<Empty.Title>Trash is empty</Empty.Title>
				<Empty.Description>Deleted files and folders will appear here.</Empty.Description>
			</Empty.Header>
		</Empty.Root>
	{:else}
		<ul class="divide-y rounded-lg border">
			{#each contents.folders as folder (folder.id)}
				<li class="flex items-center gap-3 px-4 py-3">
					<FolderIcon class="text-muted-foreground size-4" />
					<span class="flex-1 truncate">{folder.name}</span>
					<Button variant="ghost" size="sm" onclick={() => restoreFolder(folder.id)}>
						<RotateCcwIcon data-icon="inline-start" />
						Restore
					</Button>
				</li>
			{/each}
			{#each contents.files as file (file.id)}
				<li class="flex items-center gap-3 px-4 py-3">
					<FileIcon class="text-muted-foreground size-4" />
					<span class="flex-1 truncate">{file.name}</span>
					<Button variant="ghost" size="sm" onclick={() => restoreFile(file.id)}>
						<RotateCcwIcon data-icon="inline-start" />
						Restore
					</Button>
				</li>
			{/each}
		</ul>
	{/if}
</div>
