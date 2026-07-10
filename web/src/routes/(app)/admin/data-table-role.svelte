<script lang="ts">
	import type { Role } from '$lib/api';
	import { cn } from '$lib/utils';

	let { role }: { role: Role } = $props();

	const isAdmin = $derived(role === 'admin');
</script>

<span
	class={cn(
		'inline-flex h-[21px] items-center rounded-full px-2.5 text-[11px] font-semibold capitalize',
		isAdmin ? 'bg-accent text-accent-foreground' : 'bg-secondary text-muted-foreground'
	)}
>
	{role}
</span>
