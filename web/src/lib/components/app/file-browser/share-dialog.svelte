<script lang="ts">
	import * as Dialog from '$lib/components/ui/dialog';
	import * as AlertDialog from '$lib/components/ui/alert-dialog';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Skeleton } from '$lib/components/ui/skeleton';
	import { Spinner } from '$lib/components/ui/spinner';
	import { api, type Folder, type ListedFile, type ShareLink } from '$lib/api';
	import { formatDate } from '$lib/format';
	import { toast } from 'svelte-sonner';
	import LinkIcon from '@lucide/svelte/icons/link';
	import Link2OffIcon from '@lucide/svelte/icons/link-2-off';
	import CopyIcon from '@lucide/svelte/icons/copy';
	import CheckIcon from '@lucide/svelte/icons/check';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import LockIcon from '@lucide/svelte/icons/lock';

	// Page-level share dialog: opened by setting `target`, closed by clearing it.
	// Lists the target's active Share Links (anyone with a link can read and
	// download — possession is the grant), creates new ones, and revokes with a
	// confirm. Revocation is the only protection a link has, so it gets the
	// AlertDialog treatment reserved for permanent actions.
	export type ShareTarget = { type: 'file'; file: ListedFile } | { type: 'folder'; folder: Folder };

	let {
		target = $bindable(null),
		onchanged
	}: {
		target: ShareTarget | null;
		/** Fired after a link is created or revoked, so listings can re-badge. */
		onchanged?: () => void;
	} = $props();

	let links = $state<ShareLink[] | null>(null);
	let loadError = $state<string | null>(null);
	let creating = $state(false);
	let newLabel = $state('');
	let newPassword = $state('');
	let copiedId = $state<string | null>(null);
	let copiedTimer: ReturnType<typeof setTimeout> | null = null;
	let revokeTarget = $state<ShareLink | null>(null);
	let revoking = $state(false);

	const open = $derived(target !== null);
	const name = $derived(
		target === null ? '' : target.type === 'file' ? target.file.name : target.folder.name
	);

	// Fetch the target's active links each time the dialog opens for a new item.
	$effect(() => {
		const item = target;
		links = null;
		loadError = null;
		copiedId = null;
		newLabel = '';
		newPassword = '';
		if (item === null) return;
		load(item);
	});

	async function load(item: ShareTarget) {
		try {
			const response =
				item.type === 'file'
					? await api.listFileShareLinks(item.file.id)
					: await api.listFolderShareLinks(item.folder.id);
			// Ignore a slow response that lands after the dialog moved on.
			if (target !== item) return;
			links = response.share_links;
		} catch (error) {
			if (target !== item) return;
			loadError = error instanceof Error ? error.message : 'Could not load share links.';
		}
	}

	function onOpenChange(next: boolean) {
		if (!next) target = null;
	}

	async function copy(link: ShareLink) {
		try {
			await navigator.clipboard.writeText(link.url);
		} catch {
			toast.error('Couldn’t copy — copy the link from the field instead.');
			return;
		}
		copiedId = link.id;
		if (copiedTimer) clearTimeout(copiedTimer);
		copiedTimer = setTimeout(() => (copiedId = null), 2000);
	}

	async function create(event: SubmitEvent) {
		event.preventDefault();
		const item = target;
		if (!item || creating) return;
		creating = true;
		const label = newLabel.trim();
		const password = newPassword;
		try {
			const { share_link } =
				item.type === 'file'
					? await api.createFileShareLink(item.file.id, label, password)
					: await api.createFolderShareLink(item.folder.id, label, password);
			if (target === item) {
				links = [share_link, ...(links ?? [])];
				newLabel = '';
				newPassword = '';
			}
			onchanged?.();
			// Copy right away — creating a link almost always means sending it.
			try {
				await navigator.clipboard.writeText(share_link.url);
				toast.success('Link created and copied to clipboard.');
			} catch {
				toast.success('Link created.');
			}
		} catch (error) {
			toast.error(error instanceof Error ? error.message : 'Could not create a share link.');
		} finally {
			creating = false;
		}
	}

	async function revoke() {
		const link = revokeTarget;
		if (!link || revoking) return;
		revoking = true;
		try {
			await api.revokeShareLink(link.id);
			links = (links ?? []).filter((l) => l.id !== link.id);
			revokeTarget = null;
			toast.success('Link revoked. It no longer grants access.');
			onchanged?.();
		} catch (error) {
			toast.error(error instanceof Error ? error.message : 'Could not revoke this link.');
		} finally {
			revoking = false;
		}
	}
</script>

<Dialog.Root {open} {onOpenChange}>
	<Dialog.Content class="rounded-xl sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title>Share “{name}”</Dialog.Title>
			<Dialog.Description>
				Anyone with a link can view and download{target?.type === 'folder'
					? ' everything in this folder'
					: ' this file'} — no account needed. Links work until you revoke them.
			</Dialog.Description>
		</Dialog.Header>

		<div class="flex flex-col gap-3 py-4" aria-live="polite">
			{#if loadError}
				<div
					class="flex flex-col items-center gap-3 rounded-md border border-dashed px-4 py-6 text-center"
				>
					<p class="text-muted-foreground text-sm">{loadError}</p>
					<Button variant="outline" size="sm" onclick={() => target && load(target)}>Retry</Button>
				</div>
			{:else if links === null}
				<div class="flex flex-col gap-2">
					<div class="flex items-center gap-2">
						<Skeleton class="h-9 flex-1" />
						<Skeleton class="size-9" />
						<Skeleton class="size-9" />
					</div>
					<Skeleton class="h-3 w-28" />
				</div>
			{:else if links.length === 0}
				<div
					class="flex flex-col items-center gap-1.5 rounded-md border border-dashed px-4 py-8 text-center"
				>
					<div
						class="bg-muted text-muted-foreground mb-1 flex size-9 items-center justify-center rounded-md"
					>
						<LinkIcon class="size-4" />
					</div>
					<p class="text-sm font-medium">No links yet</p>
					<p class="text-muted-foreground max-w-xs text-sm text-balance">
						Create a link to give anyone read and download access to “{name}”.
					</p>
				</div>
			{:else}
				<ul class="flex flex-col gap-4">
					{#each links as link (link.id)}
						<li class="flex flex-col gap-1.5">
							{#if link.label}
								<p class="truncate text-sm font-medium" title={link.label}>{link.label}</p>
							{/if}
							<div class="flex items-center gap-2">
								<Input
									readonly
									value={link.url}
									aria-label="Share link for {name}"
									class="font-mono text-[11.5px]"
									onfocus={(event) => (event.currentTarget as HTMLInputElement).select()}
								/>
								<Button
									variant="outline"
									size="icon"
									aria-label={copiedId === link.id ? 'Copied' : 'Copy link'}
									onclick={() => copy(link)}
								>
									{#if copiedId === link.id}
										<CheckIcon class="text-primary" />
									{:else}
										<CopyIcon />
									{/if}
								</Button>
								<Button
									variant="outline"
									size="icon"
									class="text-destructive hover:text-destructive"
									aria-label="Revoke link"
									onclick={() => (revokeTarget = link)}
								>
									<Link2OffIcon />
								</Button>
							</div>
							<p class="text-muted-foreground flex items-center gap-1.5 font-mono text-[10.5px]">
								Created {formatDate(link.created_at)}
								{#if link.password_protected}
									<span class="inline-flex items-center gap-1" title="Password protected">
										· <LockIcon class="size-3" aria-hidden="true" /> Password protected
									</span>
								{/if}
							</p>
						</li>
					{/each}
				</ul>
			{/if}
		</div>

		<Dialog.Footer>
			<!-- The label is an owner-facing note to tell links apart ("Design team",
			     "Client review"); visitors never see it. The password is what
			     visitors must enter before the link resolves. Both optional —
			     plain Enter or the button creates the link either way. -->
			<form onsubmit={create} class="flex w-full flex-col gap-2">
				<Input
					bind:value={newLabel}
					maxlength={120}
					placeholder="Label for the new link (optional)"
					aria-label="Label for the new link"
					disabled={creating || links === null || !!loadError}
				/>
				<div class="flex w-full items-center gap-2">
					<Input
						bind:value={newPassword}
						type="password"
						maxlength={128}
						autocomplete="new-password"
						placeholder="Password visitors must enter (optional)"
						aria-label="Password for the new link"
						disabled={creating || links === null || !!loadError}
						class="flex-1"
					/>
					<Button
						type="submit"
						variant={links !== null && links.length > 0 ? 'outline' : 'default'}
						disabled={creating || links === null || !!loadError}
						class="shrink-0"
					>
						{#if creating}
							<Spinner data-icon="inline-start" />
						{:else}
							<PlusIcon data-icon="inline-start" />
						{/if}
						Create link
					</Button>
				</div>
			</form>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<AlertDialog.Root
	open={revokeTarget !== null}
	onOpenChange={(next) => {
		if (!next) revokeTarget = null;
	}}
>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>Revoke this link?</AlertDialog.Title>
			<AlertDialog.Description>
				Anyone using this link will immediately lose access to “{name}”. This can’t be undone —
				you’d need to share a new link.
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel disabled={revoking}>Cancel</AlertDialog.Cancel>
			<AlertDialog.Action
				variant="destructive"
				disabled={revoking}
				onclick={(event) => {
					// Keep the dialog open while the request is in flight.
					event.preventDefault();
					revoke();
				}}
			>
				{#if revoking}
					<Spinner data-icon="inline-start" />
				{/if}
				Revoke link
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
