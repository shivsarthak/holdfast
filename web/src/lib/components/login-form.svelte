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
	import { cn } from '$lib/utils';
	import type { HTMLAttributes } from 'svelte/elements';

	let { class: className, ...restProps }: HTMLAttributes<HTMLDivElement> = $props();

	const id = $props.id();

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

<div class={cn('flex flex-col gap-6', className)} {...restProps}>
	<Card.Root>
		<Card.Header class="text-center">
			<Card.Title class="text-xl">Welcome back</Card.Title>
			<Card.Description>Sign in to your Cloud storage.</Card.Description>
		</Card.Header>
		<Card.Content>
			<form onsubmit={submit}>
				<Field.FieldGroup>
					<Field.Field data-invalid={error ? true : undefined}>
						<Field.FieldLabel for="username-{id}">Username</Field.FieldLabel>
						<Input
							id="username-{id}"
							name="username"
							bind:value={username}
							autocomplete="username"
							required
							aria-invalid={error ? true : undefined}
						/>
					</Field.Field>
					<Field.Field data-invalid={error ? true : undefined}>
						<div class="flex items-center">
							<Field.FieldLabel for="password-{id}">Password</Field.FieldLabel>
						</div>
						<Input
							id="password-{id}"
							name="password"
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
					<Field.Field>
						<Button type="submit" disabled={submitting}>
							{#if submitting}
								<Spinner data-icon="inline-start" />
							{/if}
							Sign in
						</Button>
						<Field.FieldDescription class="text-center">
							First time here? <a href="/setup">Set up your admin account</a>
						</Field.FieldDescription>
					</Field.Field>
				</Field.FieldGroup>
			</form>
		</Card.Content>
	</Card.Root>
</div>
