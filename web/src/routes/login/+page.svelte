<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import * as Card from '$lib/components/ui/card';
	import * as Field from '$lib/components/ui/field';
	import { Input } from '$lib/components/ui/input';
	import { Button } from '$lib/components/ui/button';
	import { Spinner } from '$lib/components/ui/spinner';
	import { session } from '$lib/stores/session.svelte';
	import { ApiError } from '$lib/api';
	import CloudIcon from '@lucide/svelte/icons/cloud';

	let username = $state('');
	let password = $state('');
	let submitting = $state(false);
	let error = $state<string | null>(null);

	const redirectTo = $derived(page.url.searchParams.get('redirect') || '/');

	// If an authenticated session already exists, don't linger on the login page.
	$effect(() => {
		if (session.isAuthenticated) goto(redirectTo);
	});

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		submitting = true;
		error = null;
		try {
			await session.login(username.trim(), password);
			await goto(redirectTo);
		} catch (err) {
			error =
				err instanceof ApiError && err.status === 401
					? 'Invalid username or password.'
					: 'Something went wrong. Please try again.';
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head><title>Sign in · Cloud</title></svelte:head>

<main class="bg-muted/40 flex min-h-svh flex-col items-center justify-center p-6">
	<div class="flex w-full max-w-sm flex-col gap-6">
		<div class="flex flex-col items-center gap-2 text-center">
			<div class="bg-primary text-primary-foreground flex size-10 items-center justify-center">
				<CloudIcon class="size-5" />
			</div>
			<h1 class="font-heading text-xl font-semibold">Welcome back</h1>
			<p class="text-muted-foreground text-sm">Sign in to your Cloud storage.</p>
		</div>

		<Card.Root>
			<Card.Content class="pt-6">
				<form onsubmit={submit}>
					<Field.FieldGroup>
						<Field.Field data-invalid={error ? true : undefined}>
							<Field.FieldLabel for="username">Username</Field.FieldLabel>
							<Input
								id="username"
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
								type="password"
								bind:value={password}
								autocomplete="current-password"
								required
								aria-invalid={error ? true : undefined}
							/>
							{#if error}
								<Field.FieldDescription>{error}</Field.FieldDescription>
							{/if}
						</Field.Field>
						<Button type="submit" class="w-full" disabled={submitting}>
							{#if submitting}
								<Spinner data-icon="inline-start" />
							{/if}
							Sign in
						</Button>
					</Field.FieldGroup>
				</form>
			</Card.Content>
		</Card.Root>

		<p class="text-muted-foreground text-center text-sm">
			First time here?
			<a href="/setup" class="text-foreground font-medium underline-offset-4 hover:underline">
				Set up your admin account
			</a>
		</p>
	</div>
</main>
