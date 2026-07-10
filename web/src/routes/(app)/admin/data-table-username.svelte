<script lang="ts">
	import type { ManagedUser } from '$lib/api';
	import * as Avatar from '$lib/components/ui/avatar';
	import { Badge } from '$lib/components/ui/badge';
	import { session } from '$lib/stores/session.svelte';

	let { user }: { user: ManagedUser } = $props();

	// Two-letter monogram, matching the sidebar account avatar (nav-user.svelte).
	const initials = $derived((user.username || '?').slice(0, 2).toUpperCase());
	const isYou = $derived(user.id === session.current?.id);
</script>

<div class="flex items-center gap-3">
	<Avatar.Root class="size-8 rounded-md">
		<Avatar.Fallback class="rounded-md text-xs font-medium">{initials}</Avatar.Fallback>
	</Avatar.Root>
	<span class="min-w-0 truncate font-medium">{user.username}</span>
	{#if isYou}
		<Badge variant="outline">You</Badge>
	{/if}
</div>
