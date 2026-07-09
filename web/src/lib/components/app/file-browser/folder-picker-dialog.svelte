<script lang="ts">
	import * as Dialog from '$lib/components/ui/dialog';
	import { Button } from '$lib/components/ui/button';
	import { Skeleton } from '$lib/components/ui/skeleton';
	import { Spinner } from '$lib/components/ui/spinner';
	import {
		api,
		type Folder,
		type FolderContents,
		type ListedFile,
		type OperationItems
	} from '$lib/api';
	import { toast } from 'svelte-sonner';
	import FolderIcon from '@lucide/svelte/icons/folder';
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';
	import FolderOpenIcon from '@lucide/svelte/icons/folder-open';

	// Drill-down destination picker for move/copy: open it by setting `request`.
	// The dialog owns browsing and the API call, then hands the landed items to
	// the page (which diffs names to surface auto-renames and refreshes). One
	// picker serves single-item menu actions and bulk selections alike — the
	// same journey Drive users already know, and it works where drag can't
	// (touch, keyboard).
	export type PickerRequest = {
		op: 'move' | 'copy';
		files: ListedFile[];
		folders: Folder[];
		/** The folder the items live in now — moving "into" it is a no-op. */
		sourceFolderId: string;
	};

	let {
		request = $bindable(null),
		ondone
	}: {
		request: PickerRequest | null;
		ondone: (request: PickerRequest, destination: Folder, result: OperationItems) => void;
	} = $props();

	let browseId = $state<string | null>(null);
	let contents = $state<FolderContents | null>(null);
	let loadError = $state<string | null>(null);
	let submitting = $state(false);

	const open = $derived(request !== null);
	// Folders being moved can't receive themselves; hiding descent into them
	// also rules out every descendant, since that's the only way down.
	const movingFolderIds = $derived(new Set((request?.folders ?? []).map((f) => f.id)));

	const itemCount = $derived(request ? request.files.length + request.folders.length : 0);
	const itemLabel = $derived.by(() => {
		if (!request) return '';
		if (itemCount === 1) {
			const only = request.files[0]?.name ?? request.folders[0]?.name ?? '';
			return `“${only}”`;
		}
		return `${itemCount} items`;
	});

	const label = (f: Folder) => (f.name === '' ? 'Files' : f.name);

	// Start browsing where the items live each time the picker opens.
	$effect(() => {
		if (request === null) {
			browseId = null;
			return;
		}
		if (browseId === null) browseId = request.sourceFolderId;
	});

	// A token guards against out-of-order responses while navigating quickly.
	let loadToken = 0;
	function load(id: string) {
		const token = ++loadToken;
		contents = null;
		loadError = null;
		api.getFolder(id).then(
			(loaded) => {
				if (token === loadToken) contents = loaded;
			},
			(error) => {
				if (token !== loadToken) return;
				loadError = error instanceof Error ? error.message : 'Could not load this folder.';
			}
		);
	}

	$effect(() => {
		if (browseId) load(browseId);
	});

	const isNoopMove = $derived(
		request?.op === 'move' && contents !== null && contents.folder.id === request.sourceFolderId
	);

	function onOpenChange(next: boolean) {
		if (!next && !submitting) request = null;
	}

	async function confirm() {
		const req = request;
		const destination = contents?.folder;
		if (!req || !destination || submitting) return;

		submitting = true;
		const items = {
			file_ids: req.files.map((f) => f.id),
			folder_ids: req.folders.map((f) => f.id)
		};
		try {
			const result =
				req.op === 'move'
					? await api.moveItems(destination.id, items)
					: await api.copyItems(destination.id, items);
			ondone(req, destination, result);
			request = null;
		} catch (error) {
			toast.error(
				error instanceof Error
					? error.message
					: `Could not ${req.op} ${itemCount === 1 ? 'this item' : 'these items'}.`
			);
		} finally {
			submitting = false;
		}
	}
</script>

<Dialog.Root {open} {onOpenChange}>
	<Dialog.Content>
		<Dialog.Header>
			<Dialog.Title>{request?.op === 'copy' ? 'Copy' : 'Move'} {itemLabel}</Dialog.Title>
			<Dialog.Description>
				Choose a destination. Items that would clash with an existing name are renamed
				automatically.
			</Dialog.Description>
		</Dialog.Header>

		<div class="flex flex-col gap-2 py-2">
			<!-- Where you are: the browsed folder's ancestor trail, each a step back up. -->
			<nav
				aria-label="Destination path"
				class="text-muted-foreground flex min-h-8 items-center overflow-x-auto text-sm"
			>
				{#if contents}
					{#each contents.ancestors as ancestor (ancestor.id)}
						<Button
							variant="ghost"
							size="sm"
							class="text-muted-foreground hover:text-foreground h-7 shrink-0 px-1.5 font-normal"
							onclick={() => (browseId = ancestor.id)}
						>
							{label(ancestor)}
						</Button>
						<ChevronRightIcon class="size-3.5 shrink-0" />
					{/each}
					<span class="text-foreground shrink-0 px-1.5 font-medium">{label(contents.folder)}</span>
				{:else if !loadError}
					<Skeleton class="h-4 w-40" />
				{/if}
			</nav>

			<div class="h-56 overflow-y-auto rounded-md border" aria-label="Subfolders">
				{#if loadError}
					<div class="flex h-full flex-col items-center justify-center gap-3 p-4 text-center">
						<p class="text-muted-foreground text-sm">{loadError}</p>
						<Button variant="outline" size="sm" onclick={() => browseId && load(browseId)}>
							Retry
						</Button>
					</div>
				{:else if contents === null}
					<div class="flex flex-col">
						{#each Array(4), i (i)}
							<div class="flex items-center gap-3 border-b px-3 py-2.5 last:border-b-0">
								<Skeleton class="size-4" />
								<Skeleton class="h-4 w-40" />
							</div>
						{/each}
					</div>
				{:else if contents.folders.length === 0}
					<div class="flex h-full flex-col items-center justify-center gap-2 p-4 text-center">
						<FolderOpenIcon class="text-muted-foreground/60 size-5" />
						<p class="text-muted-foreground text-sm">No subfolders here.</p>
					</div>
				{:else}
					<div class="flex flex-col">
						{#each contents.folders.filter((f) => !movingFolderIds.has(f.id)) as sub (sub.id)}
							<button
								type="button"
								class="hover:bg-accent/50 focus-visible:bg-accent/50 flex w-full items-center gap-3 border-b px-3 py-2.5 text-left text-sm transition-colors last:border-b-0 focus-visible:outline-none"
								onclick={() => (browseId = sub.id)}
							>
								<FolderIcon class="text-primary size-4 shrink-0" />
								<span class="min-w-0 flex-1 truncate font-medium">{sub.name}</span>
								<ChevronRightIcon class="text-muted-foreground size-4 shrink-0" />
							</button>
						{/each}
					</div>
				{/if}
			</div>
		</div>

		<Dialog.Footer class="items-center sm:justify-between">
			{#if isNoopMove}
				<p class="text-muted-foreground text-xs">Already in this folder.</p>
			{:else}
				<span></span>
			{/if}
			<Button onclick={confirm} disabled={submitting || contents === null || isNoopMove}>
				{#if submitting}
					<Spinner data-icon="inline-start" />
				{/if}
				{request?.op === 'copy' ? 'Copy here' : 'Move here'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
