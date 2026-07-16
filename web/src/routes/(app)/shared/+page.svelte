<script lang="ts">
	import * as Table from '$lib/components/ui/table';
	import * as Empty from '$lib/components/ui/empty';
	import * as Dialog from '$lib/components/ui/dialog';
	import * as AlertDialog from '$lib/components/ui/alert-dialog';
	import { Badge } from '$lib/components/ui/badge';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Skeleton } from '$lib/components/ui/skeleton';
	import { Spinner } from '$lib/components/ui/spinner';
	import { api, type OwnedShareLink } from '$lib/api';
	import { formatDate, formatDateTime } from '$lib/format';
	import { toast } from 'svelte-sonner';
	import Link2Icon from '@lucide/svelte/icons/link-2';
	import FileIcon from '@lucide/svelte/icons/file';
	import FolderIcon from '@lucide/svelte/icons/folder';
	import CopyIcon from '@lucide/svelte/icons/copy';
	import CheckIcon from '@lucide/svelte/icons/check';
	import ExternalLinkIcon from '@lucide/svelte/icons/external-link';
	import Link2OffIcon from '@lucide/svelte/icons/link-2-off';
	import LockIcon from '@lucide/svelte/icons/lock';
	import KeyRoundIcon from '@lucide/svelte/icons/key-round';

	// The owner's overview of everything shared publicly: every active Share
	// Link, what it points at, and whether that target currently resolves (a
	// trashed target keeps its link but answers "unavailable" until restored).
	// This page is the audit surface — copy a link again, check it from the
	// visitor's side, or revoke it.
	let links = $state<OwnedShareLink[] | null>(null);
	let loadError = $state<string | null>(null);
	let copiedId = $state<string | null>(null);
	let copiedTimer: ReturnType<typeof setTimeout> | null = null;
	let revokeTarget = $state<OwnedShareLink | null>(null);
	let revoking = $state(false);
	let passwordTarget = $state<OwnedShareLink | null>(null);
	let passwordValue = $state('');
	let passwordBusy = $state(false);

	const isEmpty = $derived(links !== null && links.length === 0);

	async function load() {
		try {
			links = (await api.listAllShareLinks()).share_links;
			loadError = null;
		} catch (error) {
			loadError = error instanceof Error ? error.message : 'Could not load shared items.';
		}
	}

	$effect(() => {
		load();
		// The "Copied" flash timer dies with the page.
		return () => {
			if (copiedTimer) clearTimeout(copiedTimer);
		};
	});

	async function copy(link: OwnedShareLink) {
		try {
			await navigator.clipboard.writeText(link.url);
		} catch {
			toast.error('Couldn’t copy the link to the clipboard.');
			return;
		}
		copiedId = link.id;
		if (copiedTimer) clearTimeout(copiedTimer);
		copiedTimer = setTimeout(() => (copiedId = null), 2000);
	}

	function openPasswordDialog(link: OwnedShareLink) {
		passwordValue = '';
		passwordTarget = link;
	}

	// Sets or replaces the password (removePassword clears it). Either way the
	// backend invalidates every visitor's existing unlock for this link.
	async function savePassword(event: SubmitEvent) {
		event.preventDefault();
		await applyPassword(passwordValue);
	}

	async function removePassword() {
		await applyPassword('');
	}

	async function applyPassword(password: string) {
		const link = passwordTarget;
		if (!link || passwordBusy) return;
		if (password === '' && !link.password_protected) {
			toast.error('Enter a password first.');
			return;
		}
		passwordBusy = true;
		try {
			await api.setShareLinkPassword(link.id, password);
			links = (links ?? []).map((l) =>
				l.id === link.id ? { ...l, password_protected: password !== '' } : l
			);
			passwordTarget = null;
			toast.success(
				password !== ''
					? 'Password saved. Visitors must enter it to open this link.'
					: 'Password removed. The link opens without one again.'
			);
		} catch (error) {
			toast.error(error instanceof Error ? error.message : 'Could not update the password.');
		} finally {
			passwordBusy = false;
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
		} catch (error) {
			toast.error(error instanceof Error ? error.message : 'Could not revoke this link.');
		} finally {
			revoking = false;
		}
	}
</script>

<svelte:head><title>Shared · Holdfast</title></svelte:head>

<!-- Announces the visual Copy → Copied flip to screen readers. -->
<span class="sr-only" role="status">{copiedId !== null ? 'Link copied to clipboard.' : ''}</span>

<div class="flex flex-1 flex-col gap-4 px-4 py-5 md:px-6">
	<div class="flex flex-wrap items-start justify-between gap-3">
		<div class="flex min-w-0 flex-col gap-0.5">
			<h1 class="text-[19px] font-semibold">Shared links</h1>
			<p class="text-muted-foreground text-[13px]">
				Every public link you've created — revoke one to remove access immediately.
			</p>
		</div>
		{#if links !== null && links.length > 0}
			<Badge
				variant="secondary"
				class="text-muted-foreground h-[21px] shrink-0 rounded-full px-2 text-[11px] font-semibold tabular-nums"
			>
				{links.length} active
			</Badge>
		{/if}
	</div>
	{#if loadError}
		<Empty.Root>
			<Empty.Header>
				<Empty.Media variant="icon"><Link2Icon /></Empty.Media>
				<Empty.Title>Couldn't load shared items</Empty.Title>
				<Empty.Description>{loadError}</Empty.Description>
			</Empty.Header>
			<Empty.Content>
				<Button variant="outline" onclick={load}>Retry</Button>
			</Empty.Content>
		</Empty.Root>
	{:else if isEmpty}
		<Empty.Root>
			<Empty.Header>
				<Empty.Media variant="icon"><Link2Icon /></Empty.Media>
				<Empty.Title>Nothing shared yet</Empty.Title>
				<Empty.Description>
					Share a file or folder from its actions menu and every active link will show up here —
					ready to copy again or revoke.
				</Empty.Description>
			</Empty.Header>
			<Empty.Content>
				<Button variant="outline" href="/">Browse files</Button>
			</Empty.Content>
		</Empty.Root>
	{:else}
		<div class="bg-card overflow-hidden rounded-[11px] border">
			<Table.Root>
				<Table.Header>
					<Table.Row class="hover:bg-transparent">
						<!-- w-full + max-w-0 cells: Name absorbs slack and truncates instead
						     of stretching the table into a horizontal scroll on phones. -->
						<Table.Head
							class="text-muted-foreground h-[34px] w-full text-[11px] font-semibold tracking-[.06em] uppercase"
						>
							Name
						</Table.Head>
						<Table.Head
							class="text-muted-foreground hidden h-[34px] w-56 text-[11px] font-semibold tracking-[.06em] uppercase lg:table-cell"
						>
							Link
						</Table.Head>
						<Table.Head
							class="text-muted-foreground hidden h-[34px] w-32 text-[11px] font-semibold tracking-[.06em] uppercase md:table-cell"
						>
							Shared
						</Table.Head>
						<Table.Head class="h-[34px] w-0 text-right">
							<span class="sr-only">Actions</span>
						</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#if links === null}
						{#each Array(4), i (i)}
							<Table.Row class="h-[44px]">
								<Table.Cell>
									<span class="flex items-center gap-3">
										<Skeleton class="size-4" />
										<Skeleton class="h-4 w-48" />
									</span>
								</Table.Cell>
								<Table.Cell class="hidden lg:table-cell"><Skeleton class="h-3 w-40" /></Table.Cell>
								<Table.Cell class="hidden md:table-cell"><Skeleton class="h-3 w-20" /></Table.Cell>
								<Table.Cell></Table.Cell>
							</Table.Row>
						{/each}
					{:else}
						{#each links as link (link.id)}
							<Table.Row class="h-[44px]">
								<Table.Cell class="w-full max-w-0">
									<span class="flex items-center gap-3">
										{#if link.target_type === 'folder'}
											<FolderIcon class="text-muted-foreground size-4 shrink-0" />
										{:else}
											<FileIcon class="text-muted-foreground size-4 shrink-0" />
										{/if}
										<span class="flex min-w-0 flex-col">
											<span class="flex items-center gap-2">
												{#if link.target_type === 'folder' && link.target_available}
													<a
														href={`/?folder=${encodeURIComponent(link.target_id)}`}
														class="hover:text-primary focus-visible:ring-ring/50 truncate rounded-sm font-medium transition-colors focus-visible:ring-3 focus-visible:outline-none"
													>
														{link.target_name}
													</a>
												{:else}
													<span class="truncate font-medium">{link.target_name}</span>
												{/if}
												{#if link.password_protected}
													<Badge
														variant="secondary"
														class="text-muted-foreground h-[21px] shrink-0 gap-1 rounded-full px-2 text-[11px] font-semibold"
													>
														<LockIcon class="size-3" aria-hidden="true" />
														Password
													</Badge>
												{/if}
												{#if !link.target_available}
													<Badge
														variant="secondary"
														class="text-muted-foreground h-[21px] shrink-0 rounded-full px-2 text-[11px] font-semibold"
													>
														In Trash
													</Badge>
												{/if}
											</span>
											{#if link.label}
												<span class="text-muted-foreground truncate text-xs" title={link.label}>
													{link.label}
												</span>
											{/if}
										</span>
									</span>
								</Table.Cell>
								<Table.Cell class="hidden max-w-56 lg:table-cell">
									<span
										class="text-muted-foreground block truncate font-mono text-[11px]"
										title={link.url}
									>
										{link.url}
									</span>
								</Table.Cell>
								<Table.Cell
									class="text-muted-foreground hidden font-mono text-[11px] md:table-cell"
									title={formatDateTime(link.created_at)}
								>
									{formatDate(link.created_at)}
								</Table.Cell>
								<Table.Cell class="py-1.5 text-right whitespace-nowrap">
									<span class="inline-flex items-center justify-end gap-1.5">
										<Button
											variant="ghost"
											size="sm"
											class="border-input bg-card h-[29px] gap-2 rounded-lg border font-medium"
											aria-label={copiedId === link.id
												? 'Copied'
												: `Copy link to ${link.target_name}`}
											onclick={() => copy(link)}
										>
											<!-- Labels fold to icons below sm so all three actions stay
											     on-screen; the aria-labels carry the meaning. -->
											{#if copiedId === link.id}
												<CheckIcon data-icon="inline-start" class="text-primary" />
												<span class="max-sm:sr-only">Copied</span>
											{:else}
												<CopyIcon data-icon="inline-start" />
												<span class="max-sm:sr-only">Copy</span>
											{/if}
										</Button>
										<Button
											variant="ghost"
											size="icon-sm"
											class="border-input bg-card text-muted-foreground size-[29px] rounded-lg border"
											href={link.url}
											target="_blank"
											rel="noopener"
											aria-label={`Open share page for ${link.target_name}`}
										>
											<ExternalLinkIcon class="size-[15px]" />
										</Button>
										<Button
											variant="ghost"
											size="icon-sm"
											class="border-input bg-card text-muted-foreground size-[29px] rounded-lg border"
											aria-label={link.password_protected
												? `Change or remove the password for ${link.target_name}`
												: `Set a password for ${link.target_name}`}
											onclick={() => openPasswordDialog(link)}
										>
											<KeyRoundIcon class="size-[15px]" />
										</Button>
										<Button
											variant="ghost"
											size="sm"
											class="border-input bg-card text-destructive hover:text-destructive h-[29px] gap-2 rounded-lg border font-medium"
											aria-label={`Revoke link to ${link.target_name}`}
											onclick={() => (revokeTarget = link)}
										>
											<Link2OffIcon data-icon="inline-start" />
											<span class="max-sm:sr-only">Revoke</span>
										</Button>
									</span>
								</Table.Cell>
							</Table.Row>
						{/each}
					{/if}
				</Table.Body>
			</Table.Root>
		</div>
	{/if}
</div>

<Dialog.Root
	open={passwordTarget !== null}
	onOpenChange={(next) => {
		if (!next) passwordTarget = null;
	}}
>
	<Dialog.Content class="rounded-xl sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>
				{passwordTarget?.password_protected ? 'Change password' : 'Set a password'}
			</Dialog.Title>
			<Dialog.Description>
				{#if passwordTarget?.password_protected}
					Visitors currently need a password to open “{passwordTarget?.target_name}”. Saving a new
					one signs everyone out until they enter it; removing it makes the link open again.
				{:else}
					Anyone opening the link to “{passwordTarget?.target_name}” will have to enter this
					password before they can browse or download.
				{/if}
			</Dialog.Description>
		</Dialog.Header>
		<form onsubmit={savePassword} class="flex flex-col gap-3 py-2">
			<Input
				bind:value={passwordValue}
				type="password"
				maxlength={128}
				autocomplete="new-password"
				placeholder={passwordTarget?.password_protected ? 'New password' : 'Password'}
				aria-label="Share link password"
				disabled={passwordBusy}
			/>
			<div class="flex items-center justify-end gap-2">
				{#if passwordTarget?.password_protected}
					<Button
						type="button"
						variant="outline"
						class="text-destructive hover:text-destructive me-auto"
						disabled={passwordBusy}
						onclick={removePassword}
					>
						Remove password
					</Button>
				{/if}
				<Button
					type="button"
					variant="ghost"
					disabled={passwordBusy}
					onclick={() => (passwordTarget = null)}
				>
					Cancel
				</Button>
				<Button type="submit" disabled={passwordBusy || passwordValue === ''}>
					{#if passwordBusy}
						<Spinner data-icon="inline-start" />
					{/if}
					Save password
				</Button>
			</div>
		</form>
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
				Anyone using this link will immediately lose access to “{revokeTarget?.target_name}”. This
				can’t be undone — you’d need to share a new link.
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel disabled={revoking}>Cancel</AlertDialog.Cancel>
			<AlertDialog.Action
				variant="destructive"
				disabled={revoking}
				onclick={(event) => {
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
