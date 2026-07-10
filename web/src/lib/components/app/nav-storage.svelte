<script lang="ts">
	import { Skeleton } from '$lib/components/ui/skeleton';
	import { api } from '$lib/api';
	import { formatBytes } from '$lib/format';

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

	// No meter bar: with no quota to divide by, any fill fraction implies a
	// ceiling that doesn't exist (900 GB used would read as an alarming
	// nearly-full bar against a fictional 1 TB). The honest number stands alone.
</script>

<div class="flex flex-col gap-1.5 px-2 py-1.5 group-data-[collapsible=icon]:hidden">
	<div class="text-muted-foreground font-mono text-[11px]">
		{#if loading}
			<Skeleton class="h-3 w-20" />
		{:else if error}
			Storage — unavailable
		{:else}
			{formatBytes(used ?? 0)} used
		{/if}
	</div>
</div>
