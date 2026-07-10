<script lang="ts">
	import * as ToggleGroup from '$lib/components/ui/toggle-group';
	import LayoutGridIcon from '@lucide/svelte/icons/layout-grid';
	import ListIcon from '@lucide/svelte/icons/list';

	export type FileView = 'grid' | 'list';

	// A two-option segmented control for switching the explorer between grid and
	// list. One view is always active: deselecting the current option (which a
	// single-select toggle group would otherwise allow) is ignored.
	let { value = $bindable('grid') }: { value?: FileView } = $props();
</script>

<ToggleGroup.Root
	type="single"
	variant="outline"
	size="sm"
	aria-label="View"
	{value}
	onValueChange={(next) => {
		if (next === 'grid' || next === 'list') value = next;
	}}
>
	<ToggleGroup.Item value="grid" aria-label="Grid view">
		<LayoutGridIcon />
	</ToggleGroup.Item>
	<ToggleGroup.Item value="list" aria-label="List view">
		<ListIcon />
	</ToggleGroup.Item>
</ToggleGroup.Root>
