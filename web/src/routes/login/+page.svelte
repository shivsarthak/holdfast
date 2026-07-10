<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import LoginForm from '$lib/components/login-form.svelte';
	import { api } from '$lib/api';
	import AnchorIcon from '@lucide/svelte/icons/anchor';
	import ShieldCheckIcon from '@lucide/svelte/icons/shield-check';

	// On a fresh install there is no Admin to sign in as yet — send the visitor to
	// bootstrap instead. A failed probe (e.g. no backend) simply leaves them here.
	onMount(async () => {
		try {
			if ((await api.bootstrapStatus()).required) await goto('/setup');
		} catch {
			// Stay on the login screen.
		}
	});
</script>

<svelte:head><title>Sign in · Holdfast</title></svelte:head>

<div class="bg-muted flex min-h-svh flex-col items-center justify-center gap-6 p-6 md:p-10">
	<div class="flex w-full max-w-sm flex-col gap-6">
		<div class="flex flex-col items-center gap-2">
			<a href="/" class="flex items-center gap-2 font-medium">
				<div class="bg-primary text-primary-foreground flex size-6 items-center justify-center">
					<AnchorIcon class="size-4" />
				</div>
				Holdfast
			</a>
			<p class="text-muted-foreground text-sm">Self-hosted file storage</p>
		</div>
		<LoginForm />
		<p class="text-muted-foreground px-1 text-center text-xs text-balance">
			<ShieldCheckIcon class="mr-1.5 inline size-3.5 align-[-0.15em]" />
			You're signing in to your own server. No third-party accounts, no email resets.
		</p>
	</div>
</div>
