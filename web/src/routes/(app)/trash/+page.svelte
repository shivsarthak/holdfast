<script lang="ts">
	import * as Table from '$lib/components/ui/table';
	import * as Empty from '$lib/components/ui/empty';
	import * as AlertDialog from '$lib/components/ui/alert-dialog';
	import { Button } from '$lib/components/ui/button';
	import { Skeleton } from '$lib/components/ui/skeleton';
	import { Spinner } from '$lib/components/ui/spinner';
	import { api, type FolderContents } from '$lib/api';
	import { formatBytes } from '$lib/format';
	import { toast } from 'svelte-sonner';
	import Trash2Icon from '@lucide/svelte/icons/trash-2';
	import FileIcon from '@lucide/svelte/icons/file';
	import FolderIcon from '@lucide/svelte/icons/folder';
	import RotateCcwIcon from '@lucide/svelte/icons/rotate-ccw';

	let contents = $state<FolderContents | null>(null);
	let loadError = $state<string | null>(null);
	let emptyOpen = $state(false);
	let emptying = $state(false);
	// Id of the item whose restore is in flight — disables that row's button
	// and swaps its icon for a spinner so the click visibly took.
	let restoringId = $state<string | null>(null);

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
		restoringId = id;
		try {
			await api.restoreFile(id);
			toast.success('File restored.');
			await load();
		} catch (error) {
			toast.error(error instanceof Error ? error.message : 'Could not restore file.');
		} finally {
			restoringId = null;
		}
	}

	async function restoreFolder(id: string) {
		restoringId = id;
		try {
			await api.restoreFolder(id);
			toast.success('Folder restored.');
			await load();
		} catch (error) {
			toast.error(error instanceof Error ? error.message : 'Could not restore folder.');
		} finally {
			restoringId = null;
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

<svelte:head><title>Trash · Holdfast</title></svelte:head>

<div class="flex flex-1 flex-col gap-4 px-4 py-5 md:px-6">
	<!-- Page header row: title left, Empty-trash ghost-danger action right. -->
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="flex min-w-0 flex-col gap-0.5">
			<h1 class="text-[19px] font-semibold">Trash</h1>
			<p class="text-muted-foreground text-[13px]">
				Restore items, or empty the trash to delete them for good.
			</p>
		</div>
		<AlertDialog.Root bind:open={emptyOpen}>
			<!-- disabled must live on the Trigger: its child props include a
			     `disabled` key that would clobber one set on the Button.
			     Disabled while loading too — the confirm copy needs a real count. -->
			<AlertDialog.Trigger disabled={contents === null || isEmpty || !!loadError}>
				{#snippet child({ props })}
					<Button
						variant="ghost"
						size="sm"
						class="border-input bg-card text-destructive hover:text-destructive h-8 gap-2 rounded-lg border font-medium"
						data-testid="empty-trash"
						{...props}
					>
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
	</div>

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
				<Empty.Description>
					Files and folders you delete land here — restore them or clear them out for good.
				</Empty.Description>
			</Empty.Header>
		</Empty.Root>
	{:else}
		<div class="bg-card overflow-hidden rounded-[11px] border">
			<Table.Root>
				<Table.Header>
					<Table.Row class="hover:bg-transparent">
						<!-- Name absorbs slack (w-full) so its cells truncate instead of
						     stretching the table sideways; Size yields first on phones so
						     the name and Restore always stay on-screen. -->
						<Table.Head
							class="text-muted-foreground h-[34px] w-full text-[11px] font-semibold tracking-[.06em] uppercase"
						>
							Name
						</Table.Head>
						<Table.Head
							class="text-muted-foreground h-[34px] w-28 text-right text-[11px] font-semibold tracking-[.06em] uppercase max-sm:hidden"
						>
							Size
						</Table.Head>
						<Table.Head class="h-[34px] w-0 text-right">
							<span class="sr-only">Actions</span>
						</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#if contents === null}
						{#each Array(4), i (i)}
							<Table.Row class="h-[44px]">
								<Table.Cell>
									<span class="flex items-center gap-3">
										<Skeleton class="size-4 shrink-0" />
										<Skeleton class="h-4 w-48" />
									</span>
								</Table.Cell>
								<Table.Cell class="text-right max-sm:hidden">
									<Skeleton class="ml-auto h-3 w-12" />
								</Table.Cell>
								<Table.Cell class="py-1.5 text-right">
									<Skeleton class="ml-auto h-[29px] w-[88px] rounded-lg" />
								</Table.Cell>
							</Table.Row>
						{/each}
					{:else}
						{#each contents.folders as folder (folder.id)}
							<Table.Row class="h-[44px]">
								<Table.Cell class="w-full max-w-0">
									<span class="flex items-center gap-3">
										<FolderIcon class="text-muted-foreground size-4 shrink-0" />
										<span class="truncate font-medium">{folder.name}</span>
									</span>
								</Table.Cell>
								<Table.Cell
									class="text-muted-foreground text-right font-mono text-[11px] max-sm:hidden"
								>
									—
								</Table.Cell>
								<Table.Cell class="py-1.5 text-right">
									<Button
										variant="ghost"
										size="sm"
										class="border-input bg-card h-[29px] gap-2 rounded-lg border font-medium"
										aria-label={`Restore ${folder.name}`}
										disabled={restoringId === folder.id}
										onclick={() => restoreFolder(folder.id)}
									>
										{#if restoringId === folder.id}
											<Spinner data-icon="inline-start" />
										{:else}
											<RotateCcwIcon data-icon="inline-start" />
										{/if}
										<span class="max-sm:sr-only">Restore</span>
									</Button>
								</Table.Cell>
							</Table.Row>
						{/each}
						{#each contents.files as file (file.id)}
							<Table.Row class="h-[44px]">
								<Table.Cell class="w-full max-w-0">
									<span class="flex items-center gap-3">
										<FileIcon class="text-muted-foreground size-4 shrink-0" />
										<span class="truncate font-medium">{file.name}</span>
									</span>
								</Table.Cell>
								<Table.Cell
									class="text-muted-foreground text-right font-mono text-[11px] max-sm:hidden"
								>
									{formatBytes(file.size_bytes)}
								</Table.Cell>
								<Table.Cell class="py-1.5 text-right">
									<Button
										variant="ghost"
										size="sm"
										class="border-input bg-card h-[29px] gap-2 rounded-lg border font-medium"
										aria-label={`Restore ${file.name}`}
										disabled={restoringId === file.id}
										onclick={() => restoreFile(file.id)}
									>
										{#if restoringId === file.id}
											<Spinner data-icon="inline-start" />
										{:else}
											<RotateCcwIcon data-icon="inline-start" />
										{/if}
										<span class="max-sm:sr-only">Restore</span>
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
