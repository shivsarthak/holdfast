<script lang="ts">
	import { goto } from '$app/navigation';
	import PageHeader from '$lib/components/app/page-header.svelte';
	import * as Table from '$lib/components/ui/table';
	import * as Dialog from '$lib/components/ui/dialog';
	import * as Field from '$lib/components/ui/field';
	import * as Empty from '$lib/components/ui/empty';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Badge } from '$lib/components/ui/badge';
	import { Spinner } from '$lib/components/ui/spinner';
	import { Skeleton } from '$lib/components/ui/skeleton';
	import { api, ApiError, type ManagedUser } from '$lib/api';
	import { session } from '$lib/stores/session.svelte';
	import { toast } from 'svelte-sonner';
	import UserPlusIcon from '@lucide/svelte/icons/user-plus';
	import Trash2Icon from '@lucide/svelte/icons/trash-2';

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
		try {
			await api.deleteUser(user.id);
			toast.success(`Removed ${user.username}.`);
			await load();
		} catch (error) {
			toast.error(error instanceof Error ? error.message : 'Could not remove user.');
		}
	}
</script>

<svelte:head><title>Users · Cloud</title></svelte:head>

<PageHeader title="Users">
	{#snippet actions()}
		<Dialog.Root bind:open={dialogOpen}>
			<Dialog.Trigger>
				{#snippet child({ props })}
					<Button size="sm" {...props}>
						<UserPlusIcon data-icon="inline-start" />
						Add user
					</Button>
				{/snippet}
			</Dialog.Trigger>
			<Dialog.Content>
				<form onsubmit={createUser}>
					<Dialog.Header>
						<Dialog.Title>Add user</Dialog.Title>
						<Dialog.Description>
							Create a new account. There is no open registration — only Admins can add users.
						</Dialog.Description>
					</Dialog.Header>
					<Field.FieldGroup class="py-4">
						<Field.Field data-invalid={formError ? true : undefined}>
							<Field.FieldLabel for="new-username">Username</Field.FieldLabel>
							<Input
								id="new-username"
								bind:value={username}
								autocomplete="off"
								required
								aria-invalid={formError ? true : undefined}
							/>
						</Field.Field>
						<Field.Field data-invalid={formError ? true : undefined}>
							<Field.FieldLabel for="new-password">Password</Field.FieldLabel>
							<Input
								id="new-password"
								type="password"
								bind:value={password}
								autocomplete="new-password"
								required
								aria-invalid={formError ? true : undefined}
							/>
							{#if formError}
								<Field.FieldDescription>{formError}</Field.FieldDescription>
							{/if}
						</Field.Field>
					</Field.FieldGroup>
					<Dialog.Footer>
						<Button type="submit" disabled={submitting}>
							{#if submitting}
								<Spinner data-icon="inline-start" />
							{/if}
							Create user
						</Button>
					</Dialog.Footer>
				</form>
			</Dialog.Content>
		</Dialog.Root>
	{/snippet}
</PageHeader>

<div class="flex flex-1 flex-col gap-4 p-4 md:p-6">
	{#if loadError}
		<Empty.Root>
			<Empty.Header>
				<Empty.Title>Couldn't load users</Empty.Title>
				<Empty.Description>{loadError}</Empty.Description>
			</Empty.Header>
			<Empty.Content>
				<Button variant="outline" onclick={load}>Retry</Button>
			</Empty.Content>
		</Empty.Root>
	{:else}
		<div class="rounded-lg border">
			<Table.Root>
				<Table.Header>
					<Table.Row>
						<Table.Head>Username</Table.Head>
						<Table.Head>Role</Table.Head>
						<Table.Head class="w-0 text-right">Actions</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#if users === null}
						{#each Array(3), i (i)}
							<Table.Row>
								<Table.Cell><Skeleton class="h-4 w-32" /></Table.Cell>
								<Table.Cell><Skeleton class="h-4 w-16" /></Table.Cell>
								<Table.Cell></Table.Cell>
							</Table.Row>
						{/each}
					{:else}
						{#each users as user (user.id)}
							<Table.Row>
								<Table.Cell class="font-medium">{user.username}</Table.Cell>
								<Table.Cell>
									<Badge variant={user.role === 'admin' ? 'default' : 'secondary'}>
										{user.role}
									</Badge>
								</Table.Cell>
								<Table.Cell class="text-right">
									{#if user.role !== 'admin'}
										<Button
											variant="ghost"
											size="icon"
											aria-label={`Remove ${user.username}`}
											onclick={() => removeUser(user)}
										>
											<Trash2Icon />
										</Button>
									{/if}
								</Table.Cell>
							</Table.Row>
						{/each}
					{/if}
				</Table.Body>
			</Table.Root>
		</div>
	{/if}
</div>
