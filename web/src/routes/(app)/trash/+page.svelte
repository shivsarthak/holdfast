<script lang="ts">
	import AppHeader from '$lib/components/app/app-header.svelte';
	import * as Table from '$lib/components/ui/table';
	import * as Empty from '$lib/components/ui/empty';
	import * as AlertDialog from '$lib/components/ui/alert-dialog';
	import { Button } from '$lib/components/ui/button';
	import { Skeleton } from '$lib/components/ui/skeleton';
	import { Spinner } from '$lib/components/ui/spinner';
	import { api, type FolderContents } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import Trash2Icon from '@lucide/svelte/icons/trash-2';
	import FileIcon from '@lucide/svelte/icons/file';
	import FolderIcon from '@lucide/svelte/icons/folder';
	import RotateCcwIcon from '@lucide/svelte/icons/rotate-ccw';

	let contents = $state<FolderContents | null>(null);
	let loadError = $state<string | null>(null);
	let emptyOpen = $state(false);
	let emptying = $state(false);

	const itemCount = $derived(contents ? contents.files.length + contents.folders.length : 0);
	const isEmpty = $derived(contents !== null && itemCount === 0);

	async function load() {
		try {
			contents = await api.listTrash();
			loadError = null;
		} catch (error) {
			loadError = error instanceof Error ? error.message : 'Could not load trash.';
		}
	}

	$effect(() => {
		load();
	});

	async function restoreFile(id: string) {
		try {
			await api.restoreFile(id);
			toast.success('File restored.');
			await load();
		} catch (error) {
			toast.error(error instanceof Error ? error.message : 'Could not restore file.');
		}
	}

	async function restoreFolder(id: string) {
		try {
			await api.restoreFolder(id);
			toast.success('Folder restored.');
			await load();
		} catch (error) {
			toast.error(error instanceof Error ? error.message : 'Could not restore folder.');
		}
	}

	async function emptyTrash() {
		emptying = true;
		try {
			await api.emptyTrash();
			emptyOpen = false;
			toast.success('Trash emptied.');
			await load();
		} catch (error) {
			toast.error(error instanceof Error ? error.message : 'Could not empty trash.');
		} finally {
			emptying = false;
		}
	}
</script>

<svelte:head><title>Trash · Cloud</title></svelte:head>

<AppHeader crumbs={[{ label: 'Files', href: '/' }, { label: 'Trash' }]}>
	{#snippet actions()}
		<AlertDialog.Root bind:open={emptyOpen}>
			<!-- disabled must live on the Trigger: its child props include a
			     `disabled` key that would clobber one set on the Button. -->
			<AlertDialog.Trigger disabled={isEmpty || !!loadError}>
				{#snippet child({ props })}
					<Button variant="outline" size="sm" {...props}>
						<Trash2Icon data-icon="inline-start" />
						Empty trash
					</Button>
				{/snippet}
			</AlertDialog.Trigger>
			<AlertDialog.Content>
				<AlertDialog.Header>
					<AlertDialog.Title>Empty trash?</AlertDialog.Title>
					<AlertDialog.Description>
						This permanently deletes {itemCount}
						{itemCount === 1 ? 'item' : 'items'} in the trash. This can't be undone.
					</AlertDialog.Description>
				</AlertDialog.Header>
				<AlertDialog.Footer>
					<AlertDialog.Cancel disabled={emptying}>Cancel</AlertDialog.Cancel>
					<!-- Stays open through the async call; emptyTrash closes it on success
					     (and leaves it open with a toast on failure). -->
					<AlertDialog.Action variant="destructive" disabled={emptying} onclick={emptyTrash}>
						{#if emptying}
							<Spinner data-icon="inline-start" />
						{/if}
						Empty trash
					</AlertDialog.Action>
				</AlertDialog.Footer>
			</AlertDialog.Content>
		</AlertDialog.Root>
	{/snippet}
</AppHeader>

<div class="flex flex-1 flex-col gap-6 p-4 md:p-6">
	{#if loadError}
		<Empty.Root>
			<Empty.Header>
				<Empty.Media variant="icon"><Trash2Icon /></Empty.Media>
				<Empty.Title>Couldn't load trash</Empty.Title>
				<Empty.Description>{loadError}</Empty.Description>
			</Empty.Header>
			<Empty.Content>
				<Button variant="outline" onclick={load}>Retry</Button>
			</Empty.Content>
		</Empty.Root>
	{:else if isEmpty}
		<Empty.Root>
			<Empty.Header>
				<Empty.Media variant="icon"><Trash2Icon /></Empty.Media>
				<Empty.Title>Trash is empty</Empty.Title>
				<Empty.Description>Deleted files and folders will appear here.</Empty.Description>
			</Empty.Header>
		</Empty.Root>
	{:else}
		<div class="border">
			<Table.Root>
				<Table.Header>
					<Table.Row>
						<Table.Head>Name</Table.Head>
						<Table.Head class="w-0 text-right">Actions</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#if contents === null}
						{#each Array(3), i (i)}
							<Table.Row>
								<Table.Cell><Skeleton class="h-4 w-48" /></Table.Cell>
								<Table.Cell></Table.Cell>
							</Table.Row>
						{/each}
					{:else}
						{#each contents.folders as folder (folder.id)}
							<Table.Row>
								<Table.Cell>
									<span class="flex items-center gap-3">
										<FolderIcon class="text-muted-foreground size-4 shrink-0" />
										<span class="truncate font-medium">{folder.name}</span>
									</span>
								</Table.Cell>
								<Table.Cell class="text-right">
									<Button variant="ghost" size="sm" onclick={() => restoreFolder(folder.id)}>
										<RotateCcwIcon data-icon="inline-start" />
										Restore
									</Button>
								</Table.Cell>
							</Table.Row>
						{/each}
						{#each contents.files as file (file.id)}
							<Table.Row>
								<Table.Cell>
									<span class="flex items-center gap-3">
										<FileIcon class="text-muted-foreground size-4 shrink-0" />
										<span class="truncate font-medium">{file.name}</span>
									</span>
								</Table.Cell>
								<Table.Cell class="text-right">
									<Button variant="ghost" size="sm" onclick={() => restoreFile(file.id)}>
										<RotateCcwIcon data-icon="inline-start" />
										Restore
									</Button>
								</Table.Cell>
							</Table.Row>
						{/each}
					{/if}
				</Table.Body>
			</Table.Root>
		</div>
	{/if}
</div>
