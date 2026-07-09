<script lang="ts">
	import { formatBytes } from '$lib/format';

	let { bytes }: { bytes: number } = $props();
</script>

<span class="text-muted-foreground block text-right text-sm tabular-nums">{formatBytes(bytes)}</span
>
