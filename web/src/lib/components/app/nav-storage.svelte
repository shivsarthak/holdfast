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

	// With no quota to divide by, the meter fills toward the next power-of-1024
	// unit boundary (412 GB → 40% of 1 TB) — derived from the same number the
	// caption shows, never an invented ceiling.
	const fillPercent = $derived.by(() => {
		if (used === null || used <= 0) return 0;
		let ceiling = 1024; // 1 KB floor so tiny usage still registers.
		while (ceiling < used) ceiling *= 1024;
		return Math.max(4, Math.round((used / ceiling) * 100));
	});
</script>

<div class="flex flex-col gap-1.5 px-2 py-1.5 group-data-[collapsible=icon]:hidden">
	<div class="bg-secondary h-1.5 w-full overflow-hidden rounded-full">
		<div class="bg-primary h-full rounded-full" style="width: {fillPercent}%"></div>
	</div>
	<div class="text-muted-foreground font-mono text-[10.5px]">
		{#if loading}
			<Skeleton class="h-3 w-20" />
		{:else if error}
			Storage — unavailable
		{:else}
			{formatBytes(used ?? 0)} used
		{/if}
	</div>
</div>
