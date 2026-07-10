<script lang="ts">
	import { page } from '$app/state';
	import * as Breadcrumb from '$lib/components/ui/breadcrumb';
	import * as Empty from '$lib/components/ui/empty';
	import * as Table from '$lib/components/ui/table';
	import { Button } from '$lib/components/ui/button';
	import { Skeleton } from '$lib/components/ui/skeleton';
	import { fileKind } from '$lib/components/app/file-browser/file-kind';
	import {
		api,
		ApiError,
		type ListedFile,
		type SharedFolder,
		type SharedFolderResponse
	} from '$lib/api';
	import { formatBytes } from '$lib/format';
	import CloudIcon from '@lucide/svelte/icons/cloud';
	import FolderIcon from '@lucide/svelte/icons/folder';
	import FolderOpenIcon from '@lucide/svelte/icons/folder-open';
	import DownloadIcon from '@lucide/svelte/icons/download';
	import Link2OffIcon from '@lucide/svelte/icons/link-2-off';
	import FileQuestionIcon from '@lucide/svelte/icons/file-question';
	import CircleAlertIcon from '@lucide/svelte/icons/circle-alert';

	// Public, unauthenticated Share Link page. The token in the URL is the whole
	// grant: resolving it yields either a single file (download panel) or a
	// browseable folder subtree. Everything here must hold up for a stranger
	// with zero context — no app chrome, no dead ends, honest error states.
	//
	// Backend status contract: 404 = link unknown or revoked, 410 = link valid
	// but its target is in the owner's Trash, anything else = trouble.
	type ViewState =
		| { kind: 'loading' }
		| { kind: 'file'; file: ListedFile; downloadUrl: string }
		| { kind: 'folder'; root: SharedFolder; contents: SharedFolderResponse }
		| { kind: 'not-found' }
		| { kind: 'unavailable' }
		| { kind: 'error'; message: string };

	const token = $derived(page.params.token ?? '');
	const folderParam = $derived(page.url.searchParams.get('folder'));

	let view = $state<ViewState>({ kind: 'loading' });

	$effect(() => {
		// Re-resolve on navigation between subfolders (and on first load).
		load(token, folderParam);
	});

	async function load(currentToken: string, folderId: string | null) {
		view = { kind: 'loading' };
		try {
			const resolved = await api.resolveShareLink(currentToken);
			if ('file' in resolved) {
				view = { kind: 'file', file: resolved.file, downloadUrl: resolved.download_url };
				return;
			}
			const root = resolved.folder;
			const contents =
				folderId && folderId !== root.id
					? await api.listSharedFolder(currentToken, folderId)
					: resolved;
			view = { kind: 'folder', root, contents };
		} catch (error) {
			if (error instanceof ApiError && error.status === 410) view = { kind: 'unavailable' };
			else if (error instanceof ApiError && error.status === 404) view = { kind: 'not-found' };
			else
				view = {
					kind: 'error',
					message: error instanceof Error ? error.message : 'Something went wrong.'
				};
		}
	}

	function folderHref(id: string): string {
		return `/share/${encodeURIComponent(token)}?folder=${encodeURIComponent(id)}`;
	}

	const rootHref = $derived(`/share/${encodeURIComponent(token)}`);

	const title = $derived.by(() => {
		if (view.kind === 'file') return `${view.file.name} · Shared via Cloud`;
		if (view.kind === 'folder') return `${view.contents.folder.name} · Shared via Cloud`;
		return 'Shared link · Cloud';
	});

	// Sort like the dashboard: folders first, both groups by name.
	const sortedFolders = $derived.by(() =>
		view.kind === 'folder'
			? [...view.contents.folders].sort((a, b) => a.name.localeCompare(b.name))
			: []
	);
	const sortedFiles = $derived.by(() =>
		view.kind === 'folder'
			? [...view.contents.files].sort((a, b) => a.name.localeCompare(b.name))
			: []
	);
	const itemCount = $derived(sortedFolders.length + sortedFiles.length);
</script>

<svelte:head><title>{title}</title></svelte:head>

<div class="flex min-h-svh flex-col">
	<header class="border-b">
		<div class="mx-auto flex w-full max-w-4xl items-center justify-between gap-4 px-4 py-3 md:px-6">
			<a
				href="/"
				class="focus-visible:ring-ring/50 flex items-center gap-2 rounded-sm focus-visible:ring-3 focus-visible:outline-none"
			>
				<span
					class="bg-primary text-primary-foreground flex size-7 items-center justify-center rounded-md"
				>
					<CloudIcon class="size-4" />
				</span>
				<span class="font-heading font-semibold">Cloud</span>
			</a>
			<p class="text-muted-foreground text-sm">Shared with a link</p>
		</div>
	</header>

	<main class="mx-auto flex w-full max-w-4xl flex-1 flex-col px-4 py-6 md:px-6">
		{#if view.kind === 'loading'}
			<div class="flex flex-col gap-4" aria-busy="true" aria-label="Loading shared content">
				<Skeleton class="h-5 w-48" />
				<div class="overflow-hidden rounded-md border">
					<div class="bg-muted/50 flex items-center gap-3 border-b px-4 py-2.5">
						<Skeleton class="h-4 w-24" />
						<Skeleton class="ms-auto h-4 w-14" />
					</div>
					{#each Array(5), i (i)}
						<div class="flex items-center gap-3 border-b px-4 py-3 last:border-b-0">
							<Skeleton class="size-4" />
							<Skeleton class="h-4 w-52" />
							<Skeleton class="ms-auto h-4 w-16" />
						</div>
					{/each}
				</div>
			</div>
		{:else if view.kind === 'file'}
			{@const kind = fileKind(view.file.content_type)}
			{@const Icon = kind.icon}
			<div class="flex flex-1 items-center justify-center py-10">
				<div class="flex w-full max-w-sm flex-col items-center gap-5 text-center">
					<span
						class="bg-muted text-muted-foreground flex size-16 items-center justify-center rounded-xl"
					>
						<Icon class="size-8" />
					</span>
					<div class="flex flex-col gap-1">
						<h1 class="text-lg font-semibold break-words" style="overflow-wrap: anywhere;">
							{view.file.name}
						</h1>
						<p class="text-muted-foreground text-sm">
							{kind.label} · {formatBytes(view.file.size_bytes)}
						</p>
					</div>
					<Button href={view.downloadUrl} download size="lg" class="w-full max-w-60">
						<DownloadIcon data-icon="inline-start" />
						Download
					</Button>
					<p class="text-muted-foreground max-w-xs text-xs text-balance">
						This file was shared with you through a link. Downloads come straight from the owner's
						Cloud storage.
					</p>
				</div>
			</div>
		{:else if view.kind === 'folder'}
			{@const current = view.contents.folder}
			{@const inSubfolder = current.id !== view.root.id}
			<div class="flex flex-col gap-4">
				<Breadcrumb.Root>
					<Breadcrumb.List>
						<Breadcrumb.Item>
							{#if inSubfolder}
								<Breadcrumb.Link href={rootHref}>{view.root.name}</Breadcrumb.Link>
							{:else}
								<Breadcrumb.Page class="font-heading font-semibold"
									>{view.root.name}</Breadcrumb.Page
								>
							{/if}
						</Breadcrumb.Item>
						{#if inSubfolder}
							{#if current.parent_id !== null && current.parent_id !== view.root.id}
								<Breadcrumb.Separator />
								<Breadcrumb.Item>
									<Breadcrumb.Link href={folderHref(current.parent_id)} aria-label="Parent folder">
										…
									</Breadcrumb.Link>
								</Breadcrumb.Item>
							{/if}
							<Breadcrumb.Separator />
							<Breadcrumb.Item>
								<Breadcrumb.Page class="font-heading font-semibold">{current.name}</Breadcrumb.Page>
							</Breadcrumb.Item>
						{/if}
					</Breadcrumb.List>
				</Breadcrumb.Root>

				{#if itemCount === 0}
					<Empty.Root>
						<Empty.Header>
							<Empty.Media variant="icon"><FolderOpenIcon /></Empty.Media>
							<Empty.Title>This folder is empty</Empty.Title>
							<Empty.Description>There's nothing shared here yet.</Empty.Description>
						</Empty.Header>
					</Empty.Root>
				{:else}
					<p class="text-muted-foreground text-sm" role="status">
						{itemCount}
						{itemCount === 1 ? 'item' : 'items'} · view and download only
					</p>
					<div class="overflow-hidden rounded-md border">
						<Table.Root>
							<Table.Header>
								<Table.Row class="bg-muted/50 hover:bg-muted/50">
									<Table.Head>Name</Table.Head>
									<Table.Head class="hidden w-32 sm:table-cell">Type</Table.Head>
									<Table.Head class="w-28 text-right">Size</Table.Head>
									<Table.Head class="w-0 text-right"
										><span class="sr-only">Download</span></Table.Head
									>
								</Table.Row>
							</Table.Header>
							<Table.Body>
								{#each sortedFolders as folder (folder.id)}
									<Table.Row>
										<Table.Cell>
											<a
												href={folderHref(folder.id)}
												class="group focus-visible:ring-ring/50 flex items-center gap-3 rounded-sm focus-visible:ring-3 focus-visible:outline-none"
											>
												<span
													class="bg-primary/10 text-primary flex size-7 shrink-0 items-center justify-center rounded-md"
												>
													<FolderIcon class="size-4" />
												</span>
												<span
													class="group-hover:text-primary truncate font-medium transition-colors"
												>
													{folder.name}
												</span>
											</a>
										</Table.Cell>
										<Table.Cell class="text-muted-foreground hidden sm:table-cell"
											>Folder</Table.Cell
										>
										<Table.Cell class="text-muted-foreground text-right">—</Table.Cell>
										<Table.Cell class="text-right"></Table.Cell>
									</Table.Row>
								{/each}
								{#each sortedFiles as file (file.id)}
									{@const kind = fileKind(file.content_type)}
									{@const Icon = kind.icon}
									{@const downloadHref = api.sharedFileDownloadUrl(token, file.id)}
									<Table.Row>
										<Table.Cell>
											<a
												href={downloadHref}
												download
												class="group focus-visible:ring-ring/50 flex items-center gap-3 rounded-sm focus-visible:ring-3 focus-visible:outline-none"
											>
												<span
													class="text-muted-foreground flex size-7 shrink-0 items-center justify-center"
												>
													<Icon class="size-4" />
												</span>
												<span
													class="group-hover:text-primary truncate font-medium transition-colors"
												>
													{file.name}
												</span>
											</a>
										</Table.Cell>
										<Table.Cell class="text-muted-foreground hidden sm:table-cell"
											>{kind.label}</Table.Cell
										>
										<Table.Cell class="text-muted-foreground text-right text-sm tabular-nums">
											{formatBytes(file.size_bytes)}
										</Table.Cell>
										<Table.Cell class="text-right">
											<Button
												variant="ghost"
												size="icon-sm"
												href={downloadHref}
												download
												class="text-muted-foreground"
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
				{/if}
			</div>
		{:else if view.kind === 'unavailable'}
			<div class="flex flex-1 items-center justify-center">
				<Empty.Root>
					<Empty.Header>
						<Empty.Media variant="icon"><FileQuestionIcon /></Empty.Media>
						<Empty.Title>This content is no longer available</Empty.Title>
						<Empty.Description>
							The link is valid, but the owner has removed what it pointed to. If they restore it,
							this link will work again.
						</Empty.Description>
					</Empty.Header>
				</Empty.Root>
			</div>
		{:else if view.kind === 'not-found'}
			<div class="flex flex-1 items-center justify-center">
				<Empty.Root>
					<Empty.Header>
						<Empty.Media variant="icon"><Link2OffIcon /></Empty.Media>
						<Empty.Title>This link isn't available</Empty.Title>
						<Empty.Description>
							It may have been revoked by its owner, or the address might not be quite right. Ask
							whoever shared it for a new link.
						</Empty.Description>
					</Empty.Header>
				</Empty.Root>
			</div>
		{:else}
			<div class="flex flex-1 items-center justify-center">
				<Empty.Root>
					<Empty.Header>
						<Empty.Media variant="icon"><CircleAlertIcon /></Empty.Media>
						<Empty.Title>Couldn't load this link</Empty.Title>
						<Empty.Description>{view.message}</Empty.Description>
					</Empty.Header>
					<Empty.Content>
						<Button variant="outline" onclick={() => load(token, folderParam)}>Try again</Button>
					</Empty.Content>
				</Empty.Root>
			</div>
		{/if}
	</main>
</div>
