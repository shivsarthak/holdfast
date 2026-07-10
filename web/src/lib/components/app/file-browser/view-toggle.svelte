<script lang="ts">
	import * as ToggleGroup from '$lib/components/ui/toggle-group';
	import LayoutGridIcon from '@lucide/svelte/icons/layout-grid';
	import ListIcon from '@lucide/svelte/icons/list';

	export type FileView = 'grid' | 'list';

	// A two-option segmented control for switching the explorer between grid and
	// list. One view is always active: deselecting the current option (which a
	// single-select toggle group would otherwise allow) is ignored.
	let { value = $bindable('grid') }: { value?: FileView } = $props();

	const itemCls =
		'h-[30px] w-9 min-w-9 rounded-none border-0 text-muted-foreground first:rounded-l-[7px] last:rounded-r-[7px] data-[state=on]:bg-secondary data-[state=on]:text-foreground';
</script>

<ToggleGroup.Root
	type="single"
	variant="outline"
	size="sm"
	aria-label="View"
	class="border-input bg-card gap-0 overflow-hidden rounded-lg border shadow-none"
	{value}
	onValueChange={(next) => {
		if (next === 'grid' || next === 'list') value = next;
	}}
>
	<ToggleGroup.Item value="grid" aria-label="Grid view" title="Grid view" class={itemCls}>
		<LayoutGridIcon class="size-[15px]" />
	</ToggleGroup.Item>
	<ToggleGroup.Item value="list" aria-label="List view" title="List view" class={itemCls}>
		<ListIcon class="size-[15px]" />
	</ToggleGroup.Item>
</ToggleGroup.Root>
