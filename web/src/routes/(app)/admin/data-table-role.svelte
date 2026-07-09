<script lang="ts">
	import type { Role } from '$lib/api';
	import { Badge } from '$lib/components/ui/badge';
	import { cn } from '$lib/utils';

	let { role }: { role: Role } = $props();

	const isAdmin = $derived(role === 'admin');
</script>

<Badge variant="outline" class="gap-1.5 py-1 capitalize">
	<span
		class={cn('size-1.5 rounded-full', isAdmin ? 'bg-primary' : 'bg-muted-foreground/60')}
		aria-hidden="true"
	></span>
	{role}
</Badge>
