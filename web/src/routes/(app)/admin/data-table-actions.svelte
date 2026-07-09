<script lang="ts">
	import type { ManagedUser } from '$lib/api';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu';
	import { Button } from '$lib/components/ui/button';
	import { session } from '$lib/stores/session.svelte';
	import MoreHorizontalIcon from '@lucide/svelte/icons/more-horizontal';
	import Trash2Icon from '@lucide/svelte/icons/trash-2';

	// Per-row actions. Choosing "Delete" only *requests* removal — the confirm
	// dialog lives at the page level so it isn't unmounted (leaving an orphaned
	// overlay) when this row disappears from the list after a successful delete.
	let {
		user,
		onRequestDelete
	}: { user: ManagedUser; onRequestDelete: (user: ManagedUser) => void } = $props();

	// You can't delete the account you're signed in as — that's the one guard the
	// client can enforce honestly (the API tells us nothing about which admin is
	// the un-removable bootstrap one; the backend rejects that and it surfaces as
	// a toast). Blanket-disabling every admin would wrongly lock out removable ones.
	const isSelf = $derived(user.id === session.current?.id);
</script>

<DropdownMenu.Root>
	<DropdownMenu.Trigger>
		{#snippet child({ props })}
			<Button
				variant="ghost"
				size="icon"
				class="size-8"
				aria-label={`Actions for ${user.username}`}
				{...props}
			>
				<MoreHorizontalIcon />
			</Button>
		{/snippet}
	</DropdownMenu.Trigger>
	<DropdownMenu.Content align="end">
		<DropdownMenu.Group>
			<DropdownMenu.Label>Actions</DropdownMenu.Label>
			<DropdownMenu.Separator />
			<DropdownMenu.Item
				variant="destructive"
				disabled={isSelf}
				onSelect={() => onRequestDelete(user)}
			>
				<Trash2Icon data-icon="inline-start" />
				Delete user
			</DropdownMenu.Item>
			{#if isSelf}
				<p class="text-muted-foreground px-2 py-1.5 text-xs">You can't remove your own account.</p>
			{/if}
		</DropdownMenu.Group>
	</DropdownMenu.Content>
</DropdownMenu.Root>
