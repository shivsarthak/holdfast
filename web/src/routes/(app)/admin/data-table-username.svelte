<script lang="ts">
	import type { ManagedUser } from '$lib/api';
	import * as Avatar from '$lib/components/ui/avatar';
	import { session } from '$lib/stores/session.svelte';

	let { user }: { user: ManagedUser } = $props();

	// Two-letter monogram, matching the sidebar account avatar (nav-user.svelte).
	const initials = $derived((user.username || '?').slice(0, 2).toUpperCase());
	const isYou = $derived(user.id === session.current?.id);
</script>

<div class="flex items-center gap-3">
	<Avatar.Root class="size-7 rounded-lg">
		<Avatar.Fallback class="bg-secondary text-muted-foreground rounded-lg text-[11px] font-medium">
			{initials}
		</Avatar.Fallback>
	</Avatar.Root>
	<span class="min-w-0 truncate font-medium" title={user.username}>{user.username}</span>
	{#if isYou}
		<span
			class="bg-accent text-accent-foreground inline-flex h-[21px] shrink-0 items-center rounded-full px-2 text-[11px] font-semibold"
		>
			You
		</span>
	{/if}
</div>
