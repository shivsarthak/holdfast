<script lang="ts">
	import AppHeader from '$lib/components/app/app-header.svelte';
	import * as Card from '$lib/components/ui/card';
	import * as Empty from '$lib/components/ui/empty';
	import { Button } from '$lib/components/ui/button';
	import { Badge } from '$lib/components/ui/badge';
	import { Skeleton } from '$lib/components/ui/skeleton';
	import { api } from '$lib/api';
	import { formatBytes } from '$lib/format';
	import { session } from '$lib/stores/session.svelte';
	import UploadIcon from '@lucide/svelte/icons/upload';
	import FolderPlusIcon from '@lucide/svelte/icons/folder-plus';
	import HardDriveIcon from '@lucide/svelte/icons/hard-drive';
	import ShieldCheckIcon from '@lucide/svelte/icons/shield-check';

	// File browsing lands in a downstream slice (the session bootstrap doesn't yet
	// expose a root folder id). Until then the home is an honest overview: live
	// storage, the signed-in account, and the empty state that teaches the surface.
	const usage = $state<{ used: number | null; loading: boolean; error: boolean }>({
		used: null,
		loading: true,
		error: false
	});

	function loadUsage() {
		usage.loading = true;
		usage.error = false;
		let cancelled = false;
		api
			.storageUsage()
			.then((result) => {
				if (!cancelled) usage.used = result.used_bytes;
			})
			.catch(() => {
				if (!cancelled) {
					usage.used = null;
					usage.error = true;
				}
			})
			.finally(() => {
				if (!cancelled) usage.loading = false;
			});
		return () => {
			cancelled = true;
		};
	}

	$effect(loadUsage);
</script>

<svelte:head><title>Files · Cloud</title></svelte:head>

<AppHeader crumbs={[{ label: 'Files' }]}>
	{#snippet actions()}
		<Button variant="outline" size="sm" disabled>
			<FolderPlusIcon data-icon="inline-start" />
			New folder
		</Button>
		<Button size="sm" disabled>
			<UploadIcon data-icon="inline-start" />
			Upload
		</Button>
	{/snippet}
</AppHeader>

<div class="flex flex-1 flex-col gap-6 p-4 md:p-6">
	<div>
		<h2 class="font-heading text-xl font-semibold tracking-tight">
			Welcome back, {session.current?.username}
		</h2>
		<p class="text-muted-foreground mt-1 text-sm">
			Your files, on your own hardware. Here's where things stand.
		</p>
	</div>

	<div class="grid gap-4 sm:grid-cols-2">
		<Card.Root>
			<Card.Header>
				<Card.Description class="flex items-center gap-2">
					<HardDriveIcon class="size-4" />
					Storage used
				</Card.Description>
				<Card.Title class="text-3xl tabular-nums">
					{#if usage.loading}
						<Skeleton class="h-9 w-28" />
					{:else if usage.error}
						<span class="text-muted-foreground">—</span>
					{:else}
						{formatBytes(usage.used ?? 0)}
					{/if}
				</Card.Title>
			</Card.Header>
			<Card.Footer>
				{#if usage.error}
					<p class="text-muted-foreground flex items-center gap-2 text-sm">
						Couldn't load usage.
						<button
							class="text-foreground font-medium underline underline-offset-4"
							onclick={loadUsage}
						>
							Retry
						</button>
					</p>
				{:else}
					<p class="text-muted-foreground text-sm">Across every file you've stored.</p>
				{/if}
			</Card.Footer>
		</Card.Root>

		<Card.Root>
			<Card.Header>
				<Card.Description class="flex items-center gap-2">
					<ShieldCheckIcon class="size-4" />
					Signed in as
				</Card.Description>
				<Card.Title class="flex items-center gap-2 text-3xl">
					<span class="truncate">{session.current?.username}</span>
					{#if session.isAdmin}
						<Badge variant="secondary" class="translate-y-0.5">Admin</Badge>
					{/if}
				</Card.Title>
			</Card.Header>
			<Card.Footer>
				<p class="text-muted-foreground text-sm">
					{session.isAdmin
						? 'You manage accounts and everything stored on this instance.'
						: 'You have access to your own files on this instance.'}
				</p>
			</Card.Footer>
		</Card.Root>
	</div>

	<Card.Root class="flex-1">
		<Card.Content class="flex h-full items-center justify-center py-16">
			<Empty.Root>
				<Empty.Header>
					<Empty.Media variant="icon"><UploadIcon /></Empty.Media>
					<Empty.Title>No files yet</Empty.Title>
					<Empty.Description>
						Upload files or create folders to start organizing your storage.
					</Empty.Description>
				</Empty.Header>
				<Empty.Content>
					<Button disabled>
						<UploadIcon data-icon="inline-start" />
						Upload files
					</Button>
				</Empty.Content>
			</Empty.Root>
		</Card.Content>
	</Card.Root>
</div>
