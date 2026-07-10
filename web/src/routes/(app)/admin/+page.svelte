<script lang="ts">
	import { goto } from '$app/navigation';
	import * as Dialog from '$lib/components/ui/dialog';
	import * as AlertDialog from '$lib/components/ui/alert-dialog';
	import * as Field from '$lib/components/ui/field';
	import * as Empty from '$lib/components/ui/empty';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Spinner } from '$lib/components/ui/spinner';
	import { Skeleton } from '$lib/components/ui/skeleton';
	import { api, ApiError, type ManagedUser } from '$lib/api';
	import { session } from '$lib/stores/session.svelte';
	import { toast } from 'svelte-sonner';
	import UserPlusIcon from '@lucide/svelte/icons/user-plus';
	import UsersIcon from '@lucide/svelte/icons/users';
	import DataTable from './data-table.svelte';
	import { createColumns } from './columns';

	// Non-admins never reach the nav item, but guard the route directly too.
	$effect(() => {
		if (!session.loading && !session.isAdmin) goto('/');
	});

	let users = $state<ManagedUser[] | null>(null);
	let loadError = $state<string | null>(null);

	let dialogOpen = $state(false);
	let username = $state('');
	let password = $state('');
	let submitting = $state(false);
	let formError = $state<string | null>(null);

	// Attribute a create-user error to the field it's actually about so we light
	// up the right control and never overwrite the password hint. Anything we
	// can't confidently place stays a form-level message.
	const usernameError = $derived(
		!!formError && /user\s?name|taken|exists|already|in use|duplicate/i.test(formError)
	);
	const passwordError = $derived(
		!!formError && !usernameError && /password|character|8|short|weak|length/i.test(formError)
	);
	const formLevelError = $derived(!!formError && !usernameError && !passwordError);

	// The row menu requests a deletion; this single, page-level dialog confirms it.
	// Keeping the dialog here (not inside the row) means it never unmounts when the
	// deleted row leaves the list, so no orphaned overlay is left behind.
	let pendingRemoval = $state<ManagedUser | null>(null);
	let removing = $state(false);

	const columns = createColumns((user) => (pendingRemoval = user));

	async function load() {
		try {
			const result = await api.listUsers();
			users = result.users;
			loadError = null;
		} catch (error) {
			loadError = error instanceof Error ? error.message : 'Failed to load users';
		}
	}

	$effect(() => {
		load();
	});

	async function createUser(event: SubmitEvent) {
		event.preventDefault();
		submitting = true;
		formError = null;
		try {
			await api.createUser({ username: username.trim(), password });
			toast.success(`Created ${username.trim()}.`);
			username = '';
			password = '';
			dialogOpen = false;
			await load();
		} catch (error) {
			formError =
				error instanceof ApiError ? error.message : 'Could not create user. Please try again.';
		} finally {
			submitting = false;
		}
	}

	async function removeUser(user: ManagedUser) {
		removing = true;
		try {
			await api.deleteUser(user.id);
			toast.success(`Removed ${user.username}.`);
			pendingRemoval = null;
			await load();
		} catch (error) {
			toast.error(error instanceof Error ? error.message : 'Could not remove user.');
		} finally {
			removing = false;
		}
	}
</script>

<svelte:head><title>Users · Holdfast</title></svelte:head>

<!-- Create-user dialog. Opened from the page-header button below and from the
     empty state; keeping a single page-level Dialog.Root means both entry
     points share the same form state. -->
<Dialog.Root
	bind:open={dialogOpen}
	onOpenChange={(open) => {
		// A stale error from a previous attempt shouldn't greet the next open.
		if (!open) formError = null;
	}}
>
	<Dialog.Content class="rounded-xl">
		<form onsubmit={createUser}>
			<Dialog.Header>
				<Dialog.Title>Add user</Dialog.Title>
				<Dialog.Description>
					Create a new account. There is no open registration — only Admins can add users.
				</Dialog.Description>
			</Dialog.Header>
			<Field.FieldGroup class="py-4">
				<Field.Field data-invalid={usernameError ? true : undefined}>
					<Field.FieldLabel for="new-username">Username</Field.FieldLabel>
					<Input
						id="new-username"
						name="username"
						bind:value={username}
						autocomplete="off"
						required
						aria-invalid={usernameError ? true : undefined}
						aria-describedby={usernameError ? 'new-username-error' : undefined}
					/>
					{#if usernameError}
						<Field.FieldError id="new-username-error">{formError}</Field.FieldError>
					{/if}
				</Field.Field>
				<Field.Field data-invalid={passwordError ? true : undefined}>
					<Field.FieldLabel for="new-password">Password</Field.FieldLabel>
					<Input
						id="new-password"
						name="password"
						type="password"
						bind:value={password}
						autocomplete="new-password"
						required
						aria-invalid={passwordError ? true : undefined}
						aria-describedby="new-password-hint{passwordError ? ' new-password-error' : ''}"
					/>
					<Field.FieldDescription id="new-password-hint">
						Use at least 8 characters. The user can't change it themselves yet.
					</Field.FieldDescription>
					{#if passwordError}
						<Field.FieldError id="new-password-error">{formError}</Field.FieldError>
					{/if}
				</Field.Field>
				{#if formLevelError}
					<Field.FieldError>{formError}</Field.FieldError>
				{/if}
			</Field.FieldGroup>
			<Dialog.Footer>
				<Button type="submit" disabled={submitting || !username.trim() || !password}>
					{#if submitting}
						<Spinner data-icon="inline-start" />
					{/if}
					Create user
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>

<div class="flex flex-1 flex-col gap-4 px-4 py-5 md:px-6">
	<!-- Page header: title + muted context line left, the primary action right. -->
	<div class="flex flex-wrap items-start justify-between gap-3">
		<div class="flex min-w-0 flex-col gap-0.5">
			<h1 class="text-[19px] font-semibold">Users</h1>
			<p class="text-muted-foreground text-[13px]">
				Accounts on this install and how much storage each one uses.
			</p>
		</div>
		<Button class="h-9 rounded-[9px] font-semibold" onclick={() => (dialogOpen = true)}>
			<UserPlusIcon data-icon="inline-start" />
			Add user
		</Button>
	</div>

	{#if loadError}
		<Empty.Root>
			<Empty.Header>
				<Empty.Media variant="icon"><UsersIcon /></Empty.Media>
				<Empty.Title>Couldn't load users</Empty.Title>
				<Empty.Description>{loadError}</Empty.Description>
			</Empty.Header>
			<Empty.Content>
				<Button variant="outline" onclick={load}>Retry</Button>
			</Empty.Content>
		</Empty.Root>
	{:else if users === null}
		<div class="flex w-full flex-col gap-4">
			<div class="flex items-center justify-between">
				<Skeleton class="h-9 w-full max-w-xs rounded-[9px]" />
				<Skeleton class="h-3.5 w-16" />
			</div>
			<div class="bg-card overflow-hidden rounded-[11px] border">
				<div class="flex h-[34px] items-center gap-3 border-b px-3">
					<Skeleton class="h-3 w-24" />
					<Skeleton class="ms-auto h-3 w-12" />
				</div>
				{#each Array(4), i (i)}
					<div class="flex h-[44px] items-center gap-3 border-b px-3 last:border-b-0">
						<Skeleton class="size-7 rounded-lg" />
						<Skeleton class="h-4 w-40" />
						<Skeleton class="ms-auto h-[21px] w-20 rounded-full" />
						<Skeleton class="hidden h-3.5 w-20 md:block" />
						<Skeleton class="hidden h-3.5 w-20 lg:block" />
						<Skeleton class="h-3.5 w-14" />
						<Skeleton class="size-8 rounded-lg" />
					</div>
				{/each}
			</div>
		</div>
	{:else if users.length === 0}
		<Empty.Root>
			<Empty.Header>
				<Empty.Media variant="icon"><UsersIcon /></Empty.Media>
				<Empty.Title>No users yet</Empty.Title>
				<Empty.Description>Add an account to give someone access to this install.</Empty.Description
				>
			</Empty.Header>
			<Empty.Content>
				<Button class="h-9 rounded-[9px] font-semibold" onclick={() => (dialogOpen = true)}>
					<UserPlusIcon data-icon="inline-start" />
					Add user
				</Button>
			</Empty.Content>
		</Empty.Root>
	{:else}
		<DataTable data={users} {columns} />
	{/if}
</div>

<AlertDialog.Root
	open={pendingRemoval !== null}
	onOpenChange={(open) => {
		if (!open) pendingRemoval = null;
	}}
>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>
				Remove {pendingRemoval?.username}?
			</AlertDialog.Title>
			<AlertDialog.Description>
				This deletes the account and revokes access. This can't be undone.
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel disabled={removing}>Cancel</AlertDialog.Cancel>
			<AlertDialog.Action
				variant="destructive"
				disabled={removing}
				onclick={(event) => {
					// Keep the dialog open through the async delete; removeUser closes it
					// on success (and leaves it open with a toast on failure).
					event.preventDefault();
					if (pendingRemoval) removeUser(pendingRemoval);
				}}
			>
				{#if removing}
					<Spinner data-icon="inline-start" />
				{/if}
				Remove user
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
