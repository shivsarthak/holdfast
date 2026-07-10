<script lang="ts">
	import * as Sidebar from '$lib/components/ui/sidebar';
	import { Skeleton } from '$lib/components/ui/skeleton';
	import { api } from '$lib/api';
	import { formatBytes } from '$lib/format';
	import HardDriveIcon from '@lucide/svelte/icons/hard-drive';

	// Live storage readout in the sidebar. The backend reports bytes used but no
	// capacity (self-hosters own the disk), so this is an honest number, not a
	// quota bar with an invented ceiling.
	let used = $state<number | null>(null);
	let loading = $state(true);
	let error = $state(false);

	$effect(() => {
		let cancelled = false;
		loading = true;
		error = false;
		api
			.storageUsage()
			.then((result) => {
				if (!cancelled) used = result.used_bytes;
			})
			.catch(() => {
				if (!cancelled) error = true;
			})
			.finally(() => {
				if (!cancelled) loading = false;
			});
		return () => {
			cancelled = true;
		};
	});
</script>

<Sidebar.Menu class="group-data-[collapsible=icon]:hidden">
	<Sidebar.MenuItem>
		<Sidebar.MenuButton>
			<HardDriveIcon />
			<span class="text-muted-foreground truncate">Storage used</span>
		</Sidebar.MenuButton>
		<Sidebar.MenuBadge class="font-medium tabular-nums">
			{#if loading}
				<Skeleton class="h-3.5 w-12" />
			{:else if error}
				<span class="text-muted-foreground">—</span>
			{:else}
				{formatBytes(used ?? 0)}
			{/if}
		</Sidebar.MenuBadge>
	</Sidebar.MenuItem>
</Sidebar.Menu>
