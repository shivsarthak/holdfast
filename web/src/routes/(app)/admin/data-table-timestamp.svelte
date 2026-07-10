<script lang="ts">
	import { formatDate, formatDateTime, formatRelativeTime } from '$lib/format';
	import { cn } from '$lib/utils';

	// A timestamp cell. `relative` shows "2 hours ago"/"Never" (for last login);
	// otherwise a short absolute date (for created). The full date-time is always
	// available on hover via the title attribute.
	let { iso, relative = false }: { iso: string | null; relative?: boolean } = $props();

	const text = $derived(relative ? formatRelativeTime(iso) : iso ? formatDate(iso) : '—');
	const title = $derived(iso ? formatDateTime(iso) : undefined);
	const muted = $derived(!iso);
</script>

<span
	class={cn('text-muted-foreground font-mono text-[11px]', muted && 'text-muted-foreground/70')}
	{title}>{text}</span
>
