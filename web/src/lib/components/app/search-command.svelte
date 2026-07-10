<script lang="ts">
	import { goto } from '$app/navigation';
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

	function onKeydown(event: KeyboardEvent) {
		if (event.key === 'k' && (event.metaKey || event.ctrlKey)) {
			event.preventDefault();
			open = !open;
			return;
		}
		// The design's "/" shortcut — only when not already typing somewhere.
		if (event.key === '/' && !event.metaKey && !event.ctrlKey && !event.altKey) {
			const target = event.target as HTMLElement | null;
			if (
				target &&
				(target.isContentEditable ||
					target.tagName === 'INPUT' ||
					target.tagName === 'TEXTAREA' ||
					target.tagName === 'SELECT')
			)
				return;
			event.preventDefault();
			open = true;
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

<button
	type="button"
	class="bg-secondary text-muted-foreground hover:bg-secondary/80 flex h-[34px] w-full max-w-[440px] min-w-0 items-center gap-2 rounded-[9px] px-3 text-[13px] transition-colors"
	onclick={() => (open = true)}
>
	<SearchIcon class="size-[15px] shrink-0" />
	<!-- The hint stays visible at every width — an unlabeled pill reads as dead
	     chrome on a phone. Short label under sm, full sentence above. -->
	<span class="truncate sm:hidden">Search</span>
	<span class="hidden truncate sm:inline">Search files and folders</span>
	<!-- The "/" shortcut only means something with a keyboard attached. -->
	<kbd
		class="border-input pointer-events-none ml-auto hidden shrink-0 items-center rounded-[5px] border px-1.5 py-px font-mono text-[11px] sm:inline-flex pointer-coarse:hidden"
	>
		/
	</kbd>
</button>

<!-- Anchored like the design's search dropdown: a 560px panel just below the
     top bar, with the dim layer starting under the bar so it stays visible. -->
<Command.Dialog
	bind:open
	shouldFilter={false}
	title="Search"
	description="Search your files and folders by name"
	class="top-[47px] w-[560px] max-w-[calc(100%-2rem)] translate-y-0 rounded-[13px]! shadow-lg sm:max-w-[560px]"
	overlayClass="inset-auto inset-x-0 top-[54px] bottom-0 bg-black/20 supports-backdrop-filter:backdrop-blur-none"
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
						<Command.Item
							value={`folder-${folder.id}`}
							onSelect={() => openFolder(folder.id)}
							class="h-[38px] rounded-lg"
						>
							<FolderIcon class="text-muted-foreground size-[15px]" />
							<span class="truncate">{folder.name}</span>
							<Command.Shortcut class="font-mono text-[10.5px] tracking-normal">
								Folder
							</Command.Shortcut>
						</Command.Item>
					{/each}
				</Command.Group>
			{/if}
			{#if results.folders.length > 0 && results.files.length > 0}
				<Command.Separator />
			{/if}
			{#if results.files.length > 0}
				<Command.Group heading="Files">
					{#each results.files as file (file.id)}
						{@const kind = fileKind(file.content_type)}
						<Command.Item
							value={`file-${file.id}`}
							onSelect={() => revealFile(file)}
							class="h-[38px] rounded-lg"
						>
							<kind.icon class="text-muted-foreground size-[15px]" />
							<span class="truncate">{file.name}</span>
							<Command.Shortcut class="font-mono text-[10.5px] tracking-normal">
								{kind.label} · {formatBytes(file.size_bytes)}
							</Command.Shortcut>
						</Command.Item>
					{/each}
				</Command.Group>
			{/if}
		{/if}
	</Command.List>
	<!-- Keyboard-hint footer, styled like the design's mono caption strip. -->
	<div
		class="text-muted-foreground flex items-center gap-4 border-t px-3.5 py-2 font-mono text-[10.5px]"
	>
		<span>↵ open</span>
		<span>↑↓ navigate</span>
		<span>esc close</span>
	</div>
</Command.Dialog>
