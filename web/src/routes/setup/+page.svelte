<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import * as Card from '$lib/components/ui/card';
	import * as Field from '$lib/components/ui/field';
	import * as Alert from '$lib/components/ui/alert';
	import * as InputGroup from '$lib/components/ui/input-group';
	import { Input } from '$lib/components/ui/input';
	import { Button } from '$lib/components/ui/button';
	import { Spinner } from '$lib/components/ui/spinner';
	import { api, ApiError } from '$lib/api';
	import { session } from '$lib/stores/session.svelte';
	import { toast } from 'svelte-sonner';
	import AnchorIcon from '@lucide/svelte/icons/anchor';
	import ShieldCheckIcon from '@lucide/svelte/icons/shield-check';
	import CircleAlertIcon from '@lucide/svelte/icons/circle-alert';
	import KeyRoundIcon from '@lucide/svelte/icons/key-round';
	import EyeIcon from '@lucide/svelte/icons/eye';
	import EyeOffIcon from '@lucide/svelte/icons/eye-off';

	const MIN_PASSWORD_LENGTH = 8;

	let username = $state('');
	let password = $state('');
	let confirmPassword = $state('');
	let showPassword = $state(false);
	let submitting = $state(false);
	let attempted = $state(false);
	let serverError = $state<string | null>(null);
	let closed = $state(false);

	// Bootstrap is a one-time step: once an Admin exists it must disappear. Probe
	// on load and send the visitor to sign in instead. A failed probe (e.g. no
	// backend in a static preview) leaves the form in place. The 409 handling in
	// submit() remains the backstop for the race where an Admin is created between
	// this probe and submission.
	onMount(async () => {
		try {
			if (!(await api.bootstrapStatus()).required) await goto('/login');
		} catch {
			// Stay on the setup screen.
		}
	});

	// Field-level validation stays quiet until the first submit, then updates
	// live as the user corrects each field.
	const usernameError = $derived(
		attempted && username.trim().length === 0 ? 'Enter a username for the Admin account.' : null
	);
	const passwordError = $derived.by(() => {
		if (!attempted) return null;
		if (password.length === 0) return 'Choose a password.';
		if (password.length < MIN_PASSWORD_LENGTH)
			return `Use at least ${MIN_PASSWORD_LENGTH} characters.`;
		return null;
	});
	const confirmError = $derived(
		attempted && confirmPassword !== password ? "Passwords don't match." : null
	);

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		attempted = true;
		serverError = null;

		// Don't hit the network until the account details are internally valid.
		if (usernameError || passwordError || confirmError) return;

		submitting = true;
		try {
			await api.bootstrap({ username: username.trim(), password });
			// Bootstrap creates the admin but does not start a session — sign in.
			await session.login(username.trim(), password);
			toast.success('Admin account created.');
			await goto('/');
		} catch (err) {
			if (err instanceof ApiError && err.status === 409) {
				closed = true;
				serverError = null;
			} else {
				serverError =
					err instanceof ApiError ? err.message : 'Something went wrong. Please try again.';
			}
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head><title>Set up · Holdfast</title></svelte:head>

<div class="bg-muted flex min-h-svh flex-col items-center justify-center gap-6 p-6 md:p-10">
	<div class="flex w-full max-w-sm flex-col gap-6">
		<a href="/" class="flex items-center gap-2 self-center font-medium">
			<div class="bg-primary text-primary-foreground flex size-6 items-center justify-center">
				<AnchorIcon class="size-4" />
			</div>
			Holdfast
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
					<Card.Title class="text-xl">Set up Holdfast</Card.Title>
					<Card.Description>
						Create the first Admin account for this install. It owns this server — you can add more
						users once you're signed in. This is a one-time step; there's no open registration.
					</Card.Description>
				</Card.Header>
				<Card.Content>
					<form onsubmit={submit} novalidate>
						<Field.FieldGroup>
							{#if serverError}
								<Alert.Root variant="destructive">
									<CircleAlertIcon />
									<Alert.Title>Couldn't create the account</Alert.Title>
									<Alert.Description>{serverError}</Alert.Description>
								</Alert.Root>
							{/if}

							<Field.Field data-invalid={usernameError ? true : undefined}>
								<Field.FieldLabel for="username">Admin username</Field.FieldLabel>
								<Input
									id="username"
									name="username"
									bind:value={username}
									autocomplete="username"
									autocapitalize="none"
									autocorrect="off"
									spellcheck="false"
									required
									aria-invalid={usernameError ? true : undefined}
								/>
								{#if usernameError}
									<Field.FieldError>{usernameError}</Field.FieldError>
								{:else}
									<Field.FieldDescription>
										You'll sign in with this. Choose something you'll remember.
									</Field.FieldDescription>
								{/if}
							</Field.Field>

							<Field.Field data-invalid={passwordError ? true : undefined}>
								<Field.FieldLabel for="password">Password</Field.FieldLabel>
								<InputGroup.Root>
									<InputGroup.Input
										id="password"
										name="password"
										type={showPassword ? 'text' : 'password'}
										bind:value={password}
										autocomplete="new-password"
										required
										aria-invalid={passwordError ? true : undefined}
									/>
									<InputGroup.Addon align="inline-end">
										<InputGroup.Button
											size="icon-xs"
											onclick={() => (showPassword = !showPassword)}
											aria-pressed={showPassword}
											aria-label={showPassword ? 'Hide password' : 'Show password'}
										>
											{#if showPassword}
												<EyeOffIcon />
											{:else}
												<EyeIcon />
											{/if}
										</InputGroup.Button>
									</InputGroup.Addon>
								</InputGroup.Root>
								{#if passwordError}
									<Field.FieldError>{passwordError}</Field.FieldError>
								{:else}
									<Field.FieldDescription>
										At least {MIN_PASSWORD_LENGTH} characters. Longer is stronger.
									</Field.FieldDescription>
								{/if}
							</Field.Field>

							<Field.Field data-invalid={confirmError ? true : undefined}>
								<Field.FieldLabel for="confirm-password">Confirm password</Field.FieldLabel>
								<Input
									id="confirm-password"
									name="confirm-password"
									type={showPassword ? 'text' : 'password'}
									bind:value={confirmPassword}
									autocomplete="new-password"
									required
									aria-invalid={confirmError ? true : undefined}
								/>
								{#if confirmError}
									<Field.FieldError>{confirmError}</Field.FieldError>
								{/if}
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

			<p class="text-muted-foreground flex items-start gap-2 px-1 text-xs text-balance">
				<KeyRoundIcon class="mt-0.5 size-3.5 shrink-0" />
				<span>
					Your credentials live only on your server. There's no email-based reset — keep this
					password somewhere safe.
				</span>
			</p>
		{/if}
	</div>
</div>
