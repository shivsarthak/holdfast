<script lang="ts">
	import { goto } from '$app/navigation';
	import { browser } from '$app/environment';
	import * as Command from '$lib/components/ui/command';
	import { Button } from '$lib/components/ui/button';
	import { Skeleton } from '$lib/components/ui/skeleton';
	import { api, type ListedFile, type SearchResults } from '$lib/api';
	import { session } from '$lib/stores/session.svelte';
	import { formatBytes } from '$lib/format';
	import { fileKind } from './file-browser/file-kind';
	import SearchIcon from '@lucide/svelte/icons/search';
	import FolderIcon from '@lucide/svelte/icons/folder';
	import SearchXIcon from '@lucide/svelte/icons/search-x';

	// Filename search over the user's own tree, presented as a ⌘K command
	// dialog (the pattern Linear and Raycast taught). Results come from the
	// server — the backend owns matching and ordering — so the palette's own
	// client-side filtering is disabled and queries are debounced instead.
	//
	// Selecting a folder opens it; selecting a file reveals its containing
	// folder, the same "locate" gesture Drive uses, keeping every file action
	// (download, share, rename) on the file card where the rest of the app
	// already has it.

	let open = $state(false);
	let query = $state('');
	let results = $state<SearchResults | null>(null);
	let loading = $state(false);
	let error = $state(false);
	// Bumped by "Try again" to re-run the same query after a failure.
	let attempt = $state(0);

	const isMac = browser && /mac/i.test(navigator.platform);

	function onKeydown(event: KeyboardEvent) {
		if (event.key === 'k' && (event.metaKey || event.ctrlKey)) {
			event.preventDefault();
			open = !open;
		}
	}

	// Debounce keystrokes, and abort the in-flight request when the query moves
	// on — the cleanup runs before every re-run, so a stale response can never
	// land on top of a newer query's results.
	$effect(() => {
		void attempt;
		const q = query.trim();
		if (!open) return;
		if (q === '') {
			results = null;
			loading = false;
			error = false;
			return;
		}
		loading = true;
		error = false;
		const controller = new AbortController();
		const timer = setTimeout(async () => {
			try {
				const found = await api.search(q, controller.signal);
				results = found;
				loading = false;
			} catch {
				if (controller.signal.aborted) return;
				results = null;
				error = true;
				loading = false;
			}
		}, 250);
		return () => {
			clearTimeout(timer);
			controller.abort();
		};
	});

	// A fresh open starts a fresh search; stale results from last time would
	// flash before the first keystroke.
	$effect(() => {
		if (!open) {
			query = '';
			results = null;
			loading = false;
			error = false;
		}
	});

	function openFolder(id: string) {
		open = false;
		goto(id === session.rootFolderId ? '/' : `/?folder=${encodeURIComponent(id)}`);
	}

	function revealFile(file: ListedFile) {
		openFolder(file.folder_id);
	}

	const isEmpty = $derived(
		results !== null && results.folders.length === 0 && results.files.length === 0
	);
</script>

<svelte:document onkeydown={onKeydown} />

<Button
	variant="outline"
	size="sm"
	class="text-muted-foreground font-normal"
	onclick={() => (open = true)}
>
	<SearchIcon data-icon="inline-start" />
	<span class="sr-only sm:not-sr-only">Search</span>
	<kbd
		class="bg-muted pointer-events-none hidden h-5 items-center rounded border px-1.5 font-mono text-[10px] font-medium sm:inline-flex"
	>
		{isMac ? '⌘' : 'Ctrl'} K
	</kbd>
</Button>

<Command.Dialog
	bind:open
	shouldFilter={false}
	title="Search"
	description="Search your files and folders by name"
>
	<Command.Input placeholder="Search files and folders…" bind:value={query} />
	<Command.List>
		{#if query.trim() === ''}
			<p class="text-muted-foreground py-6 text-center text-sm">
				Start typing to search your files and folders.
			</p>
		{:else if error}
			<div class="flex flex-col items-center gap-3 py-6">
				<p class="text-muted-foreground text-center text-sm">Search didn't go through.</p>
				<Button variant="outline" size="sm" onclick={() => (attempt += 1)}>Try again</Button>
			</div>
		{:else if loading && results === null}
			<Command.Loading>
				<div class="flex flex-col gap-1 p-1" aria-hidden="true">
					{#each Array(3), i (i)}
						<div class="flex items-center gap-2 px-2 py-1.5">
							<Skeleton class="size-4 shrink-0" />
							<Skeleton class="h-4 w-40" />
						</div>
					{/each}
				</div>
			</Command.Loading>
		{:else if isEmpty}
			<Command.Empty forceMount>
				<div class="flex flex-col items-center gap-1">
					<SearchXIcon class="text-muted-foreground mb-1" />
					<span>No matches for “{results?.query}”</span>
					<span class="text-muted-foreground text-xs font-normal">
						Search looks at file and folder names in your library.
					</span>
				</div>
			</Command.Empty>
		{:else if results}
			{#if results.folders.length > 0}
				<Command.Group heading="Folders">
					{#each results.folders as folder (folder.id)}
						<Command.Item value={`folder-${folder.id}`} onSelect={() => openFolder(folder.id)}>
							<FolderIcon class="text-muted-foreground" />
							<span class="truncate">{folder.name}</span>
							<Command.Shortcut class="tracking-normal">Folder</Command.Shortcut>
						</Command.Item>
					{/each}
				</Command.Group>
			{/if}
			{#if results.files.length > 0}
				<Command.Group heading="Files">
					{#each results.files as file (file.id)}
						{@const kind = fileKind(file.content_type)}
						<Command.Item value={`file-${file.id}`} onSelect={() => revealFile(file)}>
							<kind.icon class="text-muted-foreground" />
							<span class="truncate">{file.name}</span>
							<Command.Shortcut class="tracking-normal">
								{kind.label} · {formatBytes(file.size_bytes)}
							</Command.Shortcut>
						</Command.Item>
					{/each}
				</Command.Group>
			{/if}
		{/if}
	</Command.List>
</Command.Dialog>
