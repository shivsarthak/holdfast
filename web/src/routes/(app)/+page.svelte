<script lang="ts">
	import PageHeader from '$lib/components/app/page-header.svelte';
	import * as Card from '$lib/components/ui/card';
	import * as Empty from '$lib/components/ui/empty';
	import { Button } from '$lib/components/ui/button';
	import { Skeleton } from '$lib/components/ui/skeleton';
	import { api } from '$lib/api';
	import { formatBytes } from '$lib/format';
	import { session } from '$lib/stores/session.svelte';
	import UploadIcon from '@lucide/svelte/icons/upload';
	import FolderPlusIcon from '@lucide/svelte/icons/folder-plus';
	import HardDriveIcon from '@lucide/svelte/icons/hard-drive';

	// The foundation slice wires the shell + API client. Real file browsing lands
	// in a downstream slice; here we prove the API path via live storage usage.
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

<PageHeader title="Files">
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
</PageHeader>

<div class="flex flex-1 flex-col gap-6 p-4 md:p-6">
	<div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
		<Card.Root>
			<Card.Header>
				<Card.Description class="flex items-center gap-2">
					<HardDriveIcon class="size-4" />
					Storage used
				</Card.Description>
				<Card.Title class="text-2xl">
					{#if usage.loading}
						<Skeleton class="h-8 w-24" />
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
					<p class="text-muted-foreground text-sm">
						Signed in as <span class="text-foreground font-medium">{session.current?.username}</span
						>
					</p>
				{/if}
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
