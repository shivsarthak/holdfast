<script lang="ts">
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { browser } from '$app/environment';
	import { onMount } from 'svelte';
	import AppHeader from '$lib/components/app/app-header.svelte';
	import * as Empty from '$lib/components/ui/empty';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu';
	import { Button } from '$lib/components/ui/button';
	import { Skeleton } from '$lib/components/ui/skeleton';
	import ViewToggle, { type FileView } from '$lib/components/app/file-browser/view-toggle.svelte';
	import NewFolderDialog from '$lib/components/app/file-browser/new-folder-dialog.svelte';
	import UploadButton from '$lib/components/app/file-browser/upload-button.svelte';
	import FolderCard from '$lib/components/app/file-browser/folder-card.svelte';
	import FileCard from '$lib/components/app/file-browser/file-card.svelte';
	import FileList, {
		type FileSortKey,
		type SortDir
	} from '$lib/components/app/file-browser/file-list.svelte';
	import { api, type Folder, type FolderContents } from '$lib/api';
	import { session } from '$lib/stores/session.svelte';
	import { uploads } from '$lib/stores/uploads.svelte';
	import FolderIcon from '@lucide/svelte/icons/folder';
	import FolderOpenIcon from '@lucide/svelte/icons/folder-open';
	import ArrowUpDownIcon from '@lucide/svelte/icons/arrow-up-down';
	import UploadCloudIcon from '@lucide/svelte/icons/upload-cloud';

	type Crumb = { label: string; href?: string };

	// The folder in view is driven by the ?folder= query param so the location is
	// deep-linkable and survives a refresh; with no param we show the user's root.
	const currentFolderId = $derived(page.url.searchParams.get('folder') ?? session.rootFolderId);

	let contents = $state<FolderContents | null>(null);
	let loadError = $state<string | null>(null);
	let loadedId = $state<string | null>(null);

	// View preference persists across sessions; grid is the default.
	let view = $state<FileView>(
		browser && localStorage.getItem('cloud:view') === 'list' ? 'list' : 'grid'
	);
	$effect(() => {
		if (browser) localStorage.setItem('cloud:view', view);
	});

	let sortKey = $state<FileSortKey>('name');
	let sortDir = $state<SortDir>('asc');

	async function load(id: string) {
		loadError = null;
		try {
			contents = await api.getFolder(id);
			loadedId = id;
		} catch (error) {
			contents = null;
			loadError = error instanceof Error ? error.message : 'Could not load this folder.';
		}
	}

	// Reload whenever the target folder changes (navigation, or the root id
	// resolving once the session settles). Reset to the loading state first so
	// the skeleton — not the previous folder — shows during the fetch.
	$effect(() => {
		const id = currentFolderId;
		if (!id || id === loadedId) return;
		contents = null;
		load(id);
	});

	function open(folderId: string) {
		goto(`/?folder=${encodeURIComponent(folderId)}`);
	}

	function retry() {
		if (currentFolderId) load(currentFolderId);
	}

	// Re-fetch the folder in place (no skeleton flash) so a completed upload
	// appears — with its real, possibly auto-renamed, server name — without a full
	// reload. A refresh failure keeps the current view rather than blanking it.
	async function refresh() {
		if (!currentFolderId) return;
		try {
			contents = await api.getFolder(currentFolderId);
		} catch {
			// Keep showing what we have; the next navigation or retry will recover.
		}
	}

	// Coalesce a burst of completions (a multi-file drop) into one re-fetch.
	let refreshTimer: ReturnType<typeof setTimeout> | null = null;
	function scheduleRefresh() {
		if (refreshTimer) return;
		refreshTimer = setTimeout(() => {
			refreshTimer = null;
			refresh();
		}, 200);
	}

	onMount(() =>
		uploads.onComplete((item) => {
			if (item.folderId === currentFolderId) scheduleRefresh();
		})
	);

	// Drag-and-drop upload over the whole content region. A depth counter tolerates
	// dragenter/leave firing for descendant elements, so the overlay doesn't flicker.
	let dragDepth = $state(0);
	const isDragging = $derived(dragDepth > 0);
	const dropLabel = $derived(
		contents && contents.folder.name !== '' ? contents.folder.name : 'Files'
	);

	function draggingFiles(event: DragEvent): boolean {
		return !!event.dataTransfer && Array.from(event.dataTransfer.types).includes('Files');
	}

	function onDragEnter(event: DragEvent) {
		if (!currentFolderId || !draggingFiles(event)) return;
		event.preventDefault();
		dragDepth += 1;
	}

	function onDragOver(event: DragEvent) {
		if (!currentFolderId || !draggingFiles(event)) return;
		event.preventDefault();
		if (event.dataTransfer) event.dataTransfer.dropEffect = 'copy';
	}

	function onDragLeave(event: DragEvent) {
		if (!draggingFiles(event)) return;
		dragDepth = Math.max(0, dragDepth - 1);
	}

	function onDrop(event: DragEvent) {
		if (!currentFolderId || !draggingFiles(event)) return;
		event.preventDefault();
		dragDepth = 0;
		const files = event.dataTransfer?.files;
		if (files && files.length > 0) uploads.enqueue(Array.from(files), currentFolderId);
	}

	function onFolderCreated(folder: Folder) {
		// Optimistically show the new folder without a round-trip.
		if (contents) contents = { ...contents, folders: [...contents.folders, folder] };
	}

	function hrefFor(folder: Folder): string {
		return folder.parent_id === null ? '/' : `/?folder=${encodeURIComponent(folder.id)}`;
	}

	const crumbs = $derived.by<Crumb[]>(() => {
		if (!contents) return [{ label: 'Files' }];
		const label = (f: Folder) => (f.name === '' ? 'Files' : f.name);
		const trail = contents.ancestors.map((f) => ({ label: label(f), href: hrefFor(f) }));
		return [...trail, { label: label(contents.folder) }];
	});

	// Folders always group first and sort by name; a descending name sort from the
	// list header reverses them too, so folders track the active direction.
	const sortedFolders = $derived.by(() => {
		const folders = [...(contents?.folders ?? [])].sort((a, b) => a.name.localeCompare(b.name));
		if (sortKey === 'name' && sortDir === 'desc') folders.reverse();
		return folders;
	});
	const sortedFiles = $derived.by(() => {
		const files = [...(contents?.files ?? [])];
		files.sort((a, b) => {
			const cmp = sortKey === 'size' ? a.size_bytes - b.size_bytes : a.name.localeCompare(b.name);
			return sortDir === 'asc' ? cmp : -cmp;
		});
		return files;
	});

	const itemCount = $derived(sortedFolders.length + sortedFiles.length);
	const isEmpty = $derived(contents !== null && itemCount === 0);
</script>

<svelte:head><title>Files · Cloud</title></svelte:head>

<AppHeader {crumbs}>
	{#snippet actions()}
		{#if view === 'grid'}
			<DropdownMenu.Root>
				<DropdownMenu.Trigger>
					{#snippet child({ props })}
						<Button variant="outline" size="sm" disabled={!contents || isEmpty} {...props}>
							<ArrowUpDownIcon data-icon="inline-start" />
							<span class="sr-only sm:not-sr-only">Sort</span>
						</Button>
					{/snippet}
				</DropdownMenu.Trigger>
				<DropdownMenu.Content align="end" class="w-44">
					<DropdownMenu.Label>Sort files by</DropdownMenu.Label>
					<DropdownMenu.RadioGroup bind:value={sortKey}>
						<DropdownMenu.RadioItem value="name">Name</DropdownMenu.RadioItem>
						<DropdownMenu.RadioItem value="size">Size</DropdownMenu.RadioItem>
					</DropdownMenu.RadioGroup>
					<DropdownMenu.Separator />
					<DropdownMenu.RadioGroup bind:value={sortDir}>
						<DropdownMenu.RadioItem value="asc">Ascending</DropdownMenu.RadioItem>
						<DropdownMenu.RadioItem value="desc">Descending</DropdownMenu.RadioItem>
					</DropdownMenu.RadioGroup>
				</DropdownMenu.Content>
			</DropdownMenu.Root>
		{/if}

		<ViewToggle bind:value={view} />

		<UploadButton folderId={currentFolderId} />

		<NewFolderDialog parentId={currentFolderId} oncreated={onFolderCreated} />
	{/snippet}
</AppHeader>

<div
	class="relative flex flex-1 flex-col gap-6 p-4 md:p-6"
	role="region"
	aria-label="Folder contents — drop files here to upload"
	ondragenter={onDragEnter}
	ondragover={onDragOver}
	ondragleave={onDragLeave}
	ondrop={onDrop}
>
	{#if loadError}
		<Empty.Root>
			<Empty.Header>
				<Empty.Media variant="icon"><FolderIcon /></Empty.Media>
				<Empty.Title>Couldn't load this folder</Empty.Title>
				<Empty.Description>{loadError}</Empty.Description>
			</Empty.Header>
			<Empty.Content>
				<Button variant="outline" onclick={retry}>Retry</Button>
			</Empty.Content>
		</Empty.Root>
	{:else if contents === null}
		<!-- Loading: skeletons shaped like the active view. -->
		{#if view === 'grid'}
			<div class="flex flex-col gap-3">
				<Skeleton class="h-4 w-20" />
				<div
					class="grid gap-3"
					style="grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));"
				>
					{#each Array(4), i (i)}
						<Skeleton class="h-[68px] w-full" />
					{/each}
				</div>
			</div>
			<div class="flex flex-col gap-3">
				<Skeleton class="h-4 w-16" />
				<div
					class="grid gap-3"
					style="grid-template-columns: repeat(auto-fill, minmax(170px, 1fr));"
				>
					{#each Array(8), i (i)}
						<div class="flex flex-col border">
							<Skeleton class="aspect-[4/3] w-full rounded-none" />
							<div class="flex flex-col gap-1.5 p-2.5">
								<Skeleton class="h-4 w-3/4" />
								<Skeleton class="h-3 w-1/2" />
							</div>
						</div>
					{/each}
				</div>
			</div>
		{:else}
			<div class="overflow-hidden rounded-md border">
				<div class="bg-muted/50 flex items-center gap-3 border-b px-4 py-2.5">
					<Skeleton class="h-4 w-24" />
					<Skeleton class="ms-auto h-4 w-14" />
					<Skeleton class="h-4 w-12" />
				</div>
				{#each Array(8), i (i)}
					<div class="flex items-center gap-3 border-b px-4 py-3 last:border-b-0">
						<Skeleton class="size-4" />
						<Skeleton class="h-4 w-52" />
						<Skeleton class="ms-auto h-4 w-16" />
						<Skeleton class="h-4 w-12" />
					</div>
				{/each}
			</div>
		{/if}
	{:else if isEmpty}
		<Empty.Root>
			<Empty.Header>
				<Empty.Media variant="icon"><FolderOpenIcon /></Empty.Media>
				<Empty.Title>This folder is empty</Empty.Title>
				<Empty.Description>
					Drag files here to upload, or create a folder to start organizing.
				</Empty.Description>
			</Empty.Header>
			<Empty.Content>
				<div class="flex flex-wrap items-center justify-center gap-2">
					<UploadButton folderId={currentFolderId} />
					<NewFolderDialog parentId={currentFolderId} oncreated={onFolderCreated} />
				</div>
			</Empty.Content>
		</Empty.Root>
	{:else if view === 'grid'}
		<div class="flex flex-col gap-7">
			{#if sortedFolders.length > 0}
				<section class="flex flex-col gap-3">
					<h2 class="flex items-baseline gap-2 text-sm font-medium">
						Folders
						<span class="text-muted-foreground/70 text-xs font-normal tabular-nums">
							{sortedFolders.length}
						</span>
					</h2>
					<div
						class="grid gap-3"
						style="grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));"
					>
						{#each sortedFolders as folder, i (folder.id)}
							<FolderCard {folder} index={i} onclick={() => open(folder.id)} />
						{/each}
					</div>
				</section>
			{/if}

			{#if sortedFiles.length > 0}
				<section class="flex flex-col gap-3">
					<h2 class="flex items-baseline gap-2 text-sm font-medium">
						Files
						<span class="text-muted-foreground/70 text-xs font-normal tabular-nums">
							{sortedFiles.length}
						</span>
					</h2>
					<div
						class="grid gap-3"
						style="grid-template-columns: repeat(auto-fill, minmax(170px, 1fr));"
					>
						{#each sortedFiles as file, i (file.id)}
							<FileCard {file} index={i} />
						{/each}
					</div>
				</section>
			{/if}
		</div>
	{:else}
		<div class="flex flex-col gap-4">
			<div class="flex items-center justify-end">
				<p class="text-muted-foreground text-sm whitespace-nowrap" role="status" aria-live="polite">
					{itemCount}
					{itemCount === 1 ? 'item' : 'items'}
				</p>
			</div>
			<FileList
				folders={sortedFolders}
				files={sortedFiles}
				bind:sortKey
				bind:sortDir
				onOpenFolder={open}
			/>
		</div>
	{/if}

	<!-- Drop overlay: covers the content region while files are dragged over it.
	     pointer-events-none so the drop lands on the region below, not the overlay. -->
	{#if isDragging}
		<div
			class="border-primary/60 bg-primary/5 pointer-events-none absolute inset-2 z-20 flex flex-col items-center justify-center gap-3 border-2 border-dashed backdrop-blur-[1px] md:inset-4"
			aria-hidden="true"
		>
			<div class="bg-primary/10 text-primary flex size-12 items-center justify-center rounded-full">
				<UploadCloudIcon class="size-6" />
			</div>
			<p class="text-sm font-medium">
				Drop to upload to <span class="text-primary">{dropLabel}</span>
			</p>
		</div>
	{/if}
</div>
