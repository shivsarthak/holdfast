<script lang="ts">
	import { goto } from '$app/navigation';
	import * as Card from '$lib/components/ui/card';
	import * as Field from '$lib/components/ui/field';
	import * as Alert from '$lib/components/ui/alert';
	import { Input } from '$lib/components/ui/input';
	import { Button } from '$lib/components/ui/button';
	import { Spinner } from '$lib/components/ui/spinner';
	import { api, ApiError } from '$lib/api';
	import { session } from '$lib/stores/session.svelte';
	import { toast } from 'svelte-sonner';
	import CloudIcon from '@lucide/svelte/icons/cloud';
	import ShieldCheckIcon from '@lucide/svelte/icons/shield-check';

	let username = $state('');
	let password = $state('');
	let submitting = $state(false);
	let error = $state<string | null>(null);
	let closed = $state(false);

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		submitting = true;
		error = null;
		try {
			await api.bootstrap({ username: username.trim(), password });
			// Bootstrap creates the admin but does not start a session — sign in.
			await session.login(username.trim(), password);
			toast.success('Admin account created.');
			await goto('/');
		} catch (err) {
			if (err instanceof ApiError && err.status === 409) {
				closed = true;
				error = null;
			} else {
				error = err instanceof ApiError ? err.message : 'Something went wrong. Please try again.';
			}
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head><title>Set up · Cloud</title></svelte:head>

<div class="bg-muted flex min-h-svh flex-col items-center justify-center gap-6 p-6 md:p-10">
	<div class="flex w-full max-w-sm flex-col gap-6">
		<a href="/" class="flex items-center gap-2 self-center font-medium">
			<div class="bg-primary text-primary-foreground flex size-6 items-center justify-center">
				<CloudIcon class="size-4" />
			</div>
			Cloud
		</a>

		{#if closed}
			<Alert.Root>
				<ShieldCheckIcon />
				<Alert.Title>Setup already complete</Alert.Title>
				<Alert.Description>
					An Admin already exists on this install.
					<a href="/login" class="font-medium underline underline-offset-4">Sign in instead</a>.
				</Alert.Description>
			</Alert.Root>
		{:else}
			<Card.Root>
				<Card.Header class="text-center">
					<Card.Title class="text-xl">Set up Cloud</Card.Title>
					<Card.Description>Create the first Admin account for this install.</Card.Description>
				</Card.Header>
				<Card.Content>
					<form onsubmit={submit}>
						<Field.FieldGroup>
							<Field.Field data-invalid={error ? true : undefined}>
								<Field.FieldLabel for="username">Admin username</Field.FieldLabel>
								<Input
									id="username"
									name="username"
									bind:value={username}
									autocomplete="username"
									required
									aria-invalid={error ? true : undefined}
								/>
							</Field.Field>
							<Field.Field data-invalid={error ? true : undefined}>
								<Field.FieldLabel for="password">Password</Field.FieldLabel>
								<Input
									id="password"
									name="password"
									type="password"
									bind:value={password}
									autocomplete="new-password"
									required
									aria-invalid={error ? true : undefined}
								/>
								<Field.FieldDescription>
									{#if error}
										{error}
									{:else}
										Use at least 8 characters. You can add more users after signing in.
									{/if}
								</Field.FieldDescription>
							</Field.Field>
							<Field.Field>
								<Button type="submit" disabled={submitting}>
									{#if submitting}
										<Spinner data-icon="inline-start" />
									{/if}
									Create admin account
								</Button>
								<Field.FieldDescription class="text-center">
									Already set up? <a href="/login">Sign in</a>
								</Field.FieldDescription>
							</Field.Field>
						</Field.FieldGroup>
					</form>
				</Card.Content>
			</Card.Root>
		{/if}
	</div>
</div>
