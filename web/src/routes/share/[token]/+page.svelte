<script lang="ts">
	import { page } from '$app/state';
	import * as Breadcrumb from '$lib/components/ui/breadcrumb';
	import * as Empty from '$lib/components/ui/empty';
	import * as Table from '$lib/components/ui/table';
	import { Button } from '$lib/components/ui/button';
	import { Skeleton } from '$lib/components/ui/skeleton';
	import { fileKind, mediaKind } from '$lib/components/app/file-browser/file-kind';
	import FileThumbnail from '$lib/components/app/file-browser/file-thumbnail.svelte';
	import FilePreview from '$lib/components/app/file-browser/file-preview.svelte';
	import {
		api,
		ApiError,
		type ListedFile,
		type SharedFolder,
		type SharedFolderResponse
	} from '$lib/api';
	import { formatBytes } from '$lib/format';
	import { Input } from '$lib/components/ui/input';
	import { Spinner } from '$lib/components/ui/spinner';
	import AnchorIcon from '@lucide/svelte/icons/anchor';
	import LockIcon from '@lucide/svelte/icons/lock';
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
	// but its target is in the owner's Trash, 401 = password protected and not
	// yet unlocked, anything else = trouble.
	type ViewState =
		| { kind: 'loading' }
		| { kind: 'locked' }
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

	// Bumped on every load; file pages still streaming in for a previous
	// folder see the mismatch and stop.
	let loadSequence = 0;

	async function load(currentToken: string, folderId: string | null) {
		view = { kind: 'loading' };
		const seq = ++loadSequence;
		try {
			const resolved = await api.resolveShareLink(currentToken);
			if (seq !== loadSequence) return;
			if ('file' in resolved) {
				view = { kind: 'file', file: resolved.file, downloadUrl: resolved.download_url };
				return;
			}
			const root = resolved.folder;
			const contents =
				folderId && folderId !== root.id
					? await api.listSharedFolder(currentToken, folderId)
					: resolved;
			if (seq !== loadSequence) return;
			view = { kind: 'folder', root, contents };
			// Folders larger than one server page stream the rest of their
			// files in the background, appending as pages arrive.
			await api.forEachRemainingFilePage(
				contents,
				(cursor) => api.listSharedFolder(currentToken, contents.folder.id, cursor),
				(filePage) => {
					if (seq !== loadSequence || view.kind !== 'folder') return false;
					view = {
						...view,
						contents: {
							...view.contents,
							files: [...view.contents.files, ...filePage.files],
							next_file_cursor: filePage.next_file_cursor
						}
					};
					return true;
				}
			);
		} catch (error) {
			if (seq !== loadSequence) return;
			if (error instanceof ApiError && error.status === 401) view = { kind: 'locked' };
			else if (error instanceof ApiError && error.status === 410) view = { kind: 'unavailable' };
			else if (error instanceof ApiError && error.status === 404) view = { kind: 'not-found' };
			else
				view = {
					kind: 'error',
					message: error instanceof Error ? error.message : 'Something went wrong.'
				};
		}
	}

	// The password gate: a correct password sets an HttpOnly unlock cookie
	// scoped to this link, after which every share request (including plain
	// download and thumbnail URLs) passes; then the page just loads normally.
	let unlockPassword = $state('');
	let unlocking = $state(false);
	let unlockError = $state<string | null>(null);

	async function unlock(event: SubmitEvent) {
		event.preventDefault();
		if (unlocking || unlockPassword === '') return;
		unlocking = true;
		unlockError = null;
		try {
			await api.unlockShareLink(token, unlockPassword);
			unlockPassword = '';
			await load(token, folderParam);
		} catch (error) {
			if (error instanceof ApiError && error.status === 401) {
				unlockError = 'That password isn’t right. Check it with whoever shared the link.';
			} else {
				unlockError = error instanceof Error ? error.message : 'Something went wrong.';
			}
		} finally {
			unlocking = false;
		}
	}

	function folderHref(id: string): string {
		return `/share/${encodeURIComponent(token)}?folder=${encodeURIComponent(id)}`;
	}

	const rootHref = $derived(`/share/${encodeURIComponent(token)}`);

	const title = $derived.by(() => {
		if (view.kind === 'file') return `${view.file.name} · Shared via Holdfast`;
		if (view.kind === 'folder') return `${view.contents.folder.name} · Shared via Holdfast`;
		return 'Shared link · Holdfast';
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

	// Windowed rendering, as on the dashboard: the full listing is in memory,
	// but only a window of rows is mounted — a sentinel below the table
	// extends it before the visitor reaches the bottom.
	const RENDER_CHUNK = 200;
	let renderLimit = $state(RENDER_CHUNK);
	const visibleFiles = $derived(sortedFiles.slice(0, renderLimit));
	const hasUnrenderedFiles = $derived(sortedFiles.length > renderLimit);

	// Reset the window when navigating between shared folders.
	$effect(() => {
		void token;
		void folderParam;
		renderLimit = RENDER_CHUNK;
	});

	let renderSentinel = $state<HTMLElement | null>(null);
	$effect(() => {
		// Re-run after every extension: observe() reports the initial state, so
		// a sentinel still inside the margin keeps extending instead of stalling.
		void renderLimit;
		const sentinel = renderSentinel;
		if (!sentinel) return;
		const observer = new IntersectionObserver(
			(entries) => {
				if (entries.some((entry) => entry.isIntersecting)) renderLimit += RENDER_CHUNK;
			},
			{ rootMargin: '200% 0px' }
		);
		observer.observe(sentinel);
		return () => observer.disconnect();
	});

	// The full-screen viewer for files in a shared folder, wired to the
	// token-scoped endpoints. Inline rendering matches the backend allowlist:
	// passive media plus PDF (browsers isolate their PDF viewer from our
	// origin); script-capable types (HTML, SVG) are download-to-open.
	let viewerFile = $state<ListedFile | null>(null);

	function sharedInlineUrl(file: ListedFile): string | null {
		return mediaKind(file.content_type) !== 'other'
			? api.sharedFileInlineUrl(token, file.id)
			: null;
	}
</script>

<svelte:head><title>{title}</title></svelte:head>

<div class="bg-background flex min-h-svh flex-col">
	<header class="bg-card h-[54px] border-b px-4">
		<div class="mx-auto flex h-full w-full max-w-4xl items-center justify-between gap-4 md:px-2">
			<a
				href="/"
				class="focus-visible:ring-ring/50 flex items-center gap-2.5 rounded-sm focus-visible:ring-3 focus-visible:outline-none"
			>
				<span
					class="bg-primary text-primary-foreground flex size-[27px] items-center justify-center rounded-lg"
				>
					<AnchorIcon class="size-4" />
				</span>
				<span class="text-[15px] font-bold">Holdfast</span>
			</a>
			<p class="text-muted-foreground font-mono text-[11.5px]">Shared with a link</p>
		</div>
	</header>

	<main class="mx-auto flex w-full max-w-4xl flex-1 flex-col px-4 py-6 md:px-6">
		{#if view.kind === 'loading'}
			<div class="flex flex-col gap-4" aria-busy="true" aria-label="Loading shared content">
				<Skeleton class="h-5 w-48" />
				<div class="bg-card overflow-hidden rounded-[11px] border">
					<div class="bg-muted/50 flex h-10 items-center gap-3 border-b px-4">
						<Skeleton class="h-3.5 w-24" />
						<Skeleton class="ms-auto h-3.5 w-14" />
					</div>
					{#each Array(5), i (i)}
						<div class="flex h-11 items-center gap-3 border-b px-4 last:border-b-0">
							<Skeleton class="size-4" />
							<Skeleton class="h-4 w-52" />
							<Skeleton class="ms-auto h-4 w-16" />
						</div>
					{/each}
				</div>
			</div>
		{:else if view.kind === 'locked'}
			<div class="flex flex-1 items-center justify-center">
				<div class="flex w-full max-w-sm flex-col items-center gap-5 text-center">
					<span
						class="bg-secondary text-muted-foreground flex size-16 items-center justify-center rounded-[11px] border"
					>
						<LockIcon class="size-[26px]" />
					</span>
					<div class="flex flex-col gap-1.5">
						<h1 class="text-lg font-bold">This link is password protected</h1>
						<p class="text-muted-foreground text-sm text-balance">
							Enter the password from whoever shared this link to view and download its contents.
						</p>
					</div>
					<form onsubmit={unlock} class="flex w-full flex-col gap-3">
						<Input
							bind:value={unlockPassword}
							type="password"
							maxlength={128}
							autocomplete="current-password"
							placeholder="Password"
							aria-label="Share link password"
							aria-invalid={unlockError !== null}
							disabled={unlocking}
							class="bg-card"
						/>
						{#if unlockError}
							<p class="text-destructive text-sm" role="alert">{unlockError}</p>
						{/if}
						<Button
							type="submit"
							disabled={unlocking || unlockPassword === ''}
							class="bg-primary text-primary-foreground hover:bg-primary/90 h-9 w-full rounded-[9px] font-semibold"
						>
							{#if unlocking}
								<Spinner data-icon="inline-start" />
							{/if}
							Unlock
						</Button>
					</form>
				</div>
			</div>
		{:else if view.kind === 'file'}
			{@const kind = fileKind(view.file.content_type)}
			{@const Icon = kind.icon}
			{@const media = mediaKind(view.file.content_type)}
			{@const inlineUrl = sharedInlineUrl(view.file)}
			<div class="flex flex-1 items-center justify-center py-10">
				<div
					class={[
						'flex w-full flex-col items-center gap-5 text-center',
						media === 'image' || media === 'video' || media === 'pdf' ? 'max-w-2xl' : 'max-w-sm'
					]}
				>
					{#if inlineUrl !== null && media === 'image'}
						<!-- Media and PDFs render in place so visitors see what they're
						     downloading. Script-capable types never get an inline URL,
						     and the anonymous endpoints force them to download anyway. -->
						<img
							src={inlineUrl}
							alt={view.file.name}
							class="bg-secondary max-h-[55svh] max-w-full rounded-[11px] border object-contain"
						/>
					{:else if inlineUrl !== null && media === 'video'}
						<!-- svelte-ignore a11y_media_has_caption -->
						<video src={inlineUrl} controls class="max-h-[55svh] max-w-full rounded-[11px] border"
						></video>
					{:else if inlineUrl !== null && media === 'audio'}
						<span
							class="bg-secondary text-muted-foreground flex size-16 items-center justify-center rounded-[11px] border"
						>
							<Icon class="size-[26px]" />
						</span>
						<audio src={inlineUrl} controls class="w-full max-w-sm"></audio>
					{:else if inlineUrl !== null && media === 'pdf'}
						<iframe
							src={inlineUrl}
							title={view.file.name}
							class="bg-card h-[65svh] w-full rounded-[11px] border"
						></iframe>
					{:else if kind.previewable}
						<!-- Token-scoped thumbnail from the share preview endpoint; the
						     component falls back to its type placeholder if none exists. -->
						<div class="h-44 w-full max-w-sm overflow-hidden rounded-[11px] border">
							<FileThumbnail file={view.file} src={api.sharedFilePreviewUrl(token, view.file.id)} />
						</div>
					{:else}
						<span
							class="bg-secondary text-muted-foreground flex size-16 items-center justify-center rounded-[11px] border"
						>
							<Icon class="size-[26px]" />
						</span>
					{/if}
					<div class="flex flex-col gap-1.5">
						<h1 class="text-lg font-bold break-words" style="overflow-wrap: anywhere;">
							{view.file.name}
						</h1>
						<p class="text-muted-foreground font-mono text-[11.5px]">
							{kind.label} · {formatBytes(view.file.size_bytes)}
						</p>
					</div>
					<Button
						href={view.downloadUrl}
						download
						class="bg-primary text-primary-foreground hover:bg-primary/90 h-9 w-full max-w-60 rounded-[9px] font-semibold"
					>
						<DownloadIcon data-icon="inline-start" />
						Download
					</Button>
					<p class="text-muted-foreground max-w-xs text-xs text-balance">
						This file was shared with you through a link. Downloads come straight from the owner's
						Holdfast storage.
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
								<Breadcrumb.Page class="font-bold">{view.root.name}</Breadcrumb.Page>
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
								<Breadcrumb.Page class="font-bold">{current.name}</Breadcrumb.Page>
							</Breadcrumb.Item>
						{/if}
					</Breadcrumb.List>
				</Breadcrumb.Root>

				{#if itemCount === 0}
					<Empty.Root>
						<Empty.Header>
							<Empty.Media variant="icon" class="text-muted-foreground"
								><FolderOpenIcon /></Empty.Media
							>
							<Empty.Title class="font-sans font-semibold">This folder is empty</Empty.Title>
							<Empty.Description>There's nothing shared here yet.</Empty.Description>
						</Empty.Header>
					</Empty.Root>
				{:else}
					<p class="text-muted-foreground font-mono text-[11.5px]" role="status">
						{itemCount}
						{itemCount === 1 ? 'item' : 'items'} · view and download only
					</p>
					<div class="bg-card overflow-hidden rounded-[11px] border">
						<Table.Root>
							<Table.Header>
								<Table.Row class="bg-muted/50 hover:bg-muted/50">
									<!-- Name takes the slack (w-full) so its cells truncate rather
									     than stretch the table sideways on phones. -->
									<Table.Head
										class="text-muted-foreground w-full text-[11px] font-semibold tracking-[.07em] uppercase"
										>Name</Table.Head
									>
									<Table.Head
										class="text-muted-foreground hidden w-32 text-[11px] font-semibold tracking-[.07em] uppercase sm:table-cell"
										>Type</Table.Head
									>
									<Table.Head
										class="text-muted-foreground w-20 text-right text-[11px] font-semibold tracking-[.07em] uppercase sm:w-28"
										>Size</Table.Head
									>
									<Table.Head class="w-0 text-right"
										><span class="sr-only">Download</span></Table.Head
									>
								</Table.Row>
							</Table.Header>
							<Table.Body>
								{#each sortedFolders as folder (folder.id)}
									<Table.Row class="h-11">
										<Table.Cell class="w-full max-w-0">
											<a
												href={folderHref(folder.id)}
												class="group focus-visible:ring-ring/50 flex items-center gap-3 rounded-sm focus-visible:ring-3 focus-visible:outline-none"
											>
												<span
													class="text-muted-foreground flex size-7 shrink-0 items-center justify-center"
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
										<Table.Cell class="text-muted-foreground hidden text-[12.5px] sm:table-cell"
											>Folder</Table.Cell
										>
										<Table.Cell class="text-muted-foreground text-right font-mono text-[11.5px]"
											>—</Table.Cell
										>
										<Table.Cell class="text-right"></Table.Cell>
									</Table.Row>
								{/each}
								{#each visibleFiles as file (file.id)}
									{@const kind = fileKind(file.content_type)}
									{@const Icon = kind.icon}
									{@const downloadHref = api.sharedFileDownloadUrl(token, file.id)}
									<Table.Row class="h-11">
										<Table.Cell class="w-full max-w-0">
											<!-- Opens the viewer so visitors can see the file before
											     deciding to download; the row's Download button keeps
											     the direct attachment path. -->
											<button
												type="button"
												onclick={() => (viewerFile = file)}
												class="group focus-visible:ring-ring/50 flex w-full items-center gap-3 rounded-sm text-left focus-visible:ring-3 focus-visible:outline-none"
											>
												<span
													class="text-muted-foreground relative flex size-7 shrink-0 items-center justify-center overflow-hidden"
													class:rounded-md={kind.previewable}
													class:border={kind.previewable}
													class:bg-secondary={kind.previewable}
												>
													<Icon class="size-4" />
													{#if kind.previewable}
														<!-- Thumbnail covers the type icon once loaded; a broken
														     image hides itself, so the icon stays the fallback. -->
														<img
															src={api.sharedFilePreviewUrl(token, file.id)}
															alt=""
															loading="lazy"
															decoding="async"
															class="absolute inset-0 h-full w-full object-cover"
															onerror={(event) =>
																(event.currentTarget as HTMLImageElement).style.setProperty(
																	'display',
																	'none'
																)}
														/>
													{/if}
												</span>
												<span
													class="group-hover:text-primary truncate font-medium transition-colors"
												>
													{file.name}
												</span>
											</button>
										</Table.Cell>
										<Table.Cell class="text-muted-foreground hidden text-[12.5px] sm:table-cell"
											>{kind.label}</Table.Cell
										>
										<Table.Cell class="text-muted-foreground text-right font-mono text-[11.5px]">
											{formatBytes(file.size_bytes)}
										</Table.Cell>
										<Table.Cell class="text-right">
											<Button
												variant="ghost"
												size="sm"
												href={downloadHref}
												download
												class="border-input bg-card h-[29px] gap-2 rounded-lg border font-medium"
												aria-label="Download {file.name}"
											>
												<DownloadIcon class="size-[15px]" />
												<span class="hidden md:inline">Download</span>
											</Button>
										</Table.Cell>
									</Table.Row>
								{/each}
							</Table.Body>
						</Table.Root>
					</div>
					{#if hasUnrenderedFiles}
						<div bind:this={renderSentinel} class="h-px" aria-hidden="true"></div>
					{/if}
				{/if}
			</div>

			<!-- Same full-screen viewer as the app, on token-scoped URLs. -->
			<FilePreview
				bind:file={viewerFile}
				files={sortedFiles}
				urls={{
					download: (f) => api.sharedFileDownloadUrl(token, f.id),
					inline: sharedInlineUrl
				}}
			/>
		{:else if view.kind === 'unavailable'}
			<div class="flex flex-1 items-center justify-center">
				<Empty.Root>
					<Empty.Header>
						<Empty.Media variant="icon" class="text-muted-foreground"
							><FileQuestionIcon /></Empty.Media
						>
						<Empty.Title class="font-sans font-semibold">
							This content is no longer available
						</Empty.Title>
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
						<Empty.Media variant="icon" class="text-muted-foreground"><Link2OffIcon /></Empty.Media>
						<Empty.Title class="font-sans font-semibold">This link isn't available</Empty.Title>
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
						<Empty.Media variant="icon" class="text-muted-foreground"
							><CircleAlertIcon /></Empty.Media
						>
						<Empty.Title class="font-sans font-semibold">Couldn't load this link</Empty.Title>
						<Empty.Description>{view.message}</Empty.Description>
					</Empty.Header>
					<Empty.Content>
						<Button
							variant="ghost"
							size="sm"
							class="border-input bg-card h-8 gap-2 rounded-lg border px-3 font-medium"
							onclick={() => load(token, folderParam)}
						>
							Try again
						</Button>
					</Empty.Content>
				</Empty.Root>
			</div>
		{/if}
	</main>
</div>
