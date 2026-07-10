<script lang="ts">
	import { formatBytes } from '$lib/format';

	let { bytes }: { bytes: number } = $props();
</script>

<span class="text-muted-foreground block text-right font-mono text-[11px]"
	>{formatBytes(bytes)}</span
>
