<script lang="ts">
	import LayoutGridIcon from '@lucide/svelte/icons/layout-grid';
	import ListIcon from '@lucide/svelte/icons/list';

	export type FileView = 'grid' | 'list';

	// A two-option segmented control for switching the explorer between grid and
	// list. Square-cornered to match the shell; the active option carries the
	// secondary surface and aria-pressed so the state is conveyed non-visually.
	let { value = $bindable('grid') }: { value?: FileView } = $props();
</script>

<div role="group" aria-label="View" class="bg-background flex items-center gap-0.5 border p-0.5">
	<button
		type="button"
		aria-label="Grid view"
		aria-pressed={value === 'grid'}
		onclick={() => (value = 'grid')}
		class="text-muted-foreground data-[active=true]:bg-secondary data-[active=true]:text-foreground hover:text-foreground focus-visible:ring-ring flex size-7 items-center justify-center transition-colors focus-visible:ring-2 focus-visible:outline-none"
		data-active={value === 'grid'}
	>
		<LayoutGridIcon class="size-4" />
	</button>
	<button
		type="button"
		aria-label="List view"
		aria-pressed={value === 'list'}
		onclick={() => (value = 'list')}
		class="text-muted-foreground data-[active=true]:bg-secondary data-[active=true]:text-foreground hover:text-foreground focus-visible:ring-ring flex size-7 items-center justify-center transition-colors focus-visible:ring-2 focus-visible:outline-none"
		data-active={value === 'list'}
	>
		<ListIcon class="size-4" />
	</button>
</div>
