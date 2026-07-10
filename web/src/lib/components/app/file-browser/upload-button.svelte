<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import { uploads } from '$lib/stores/uploads.svelte';
	import UploadIcon from '@lucide/svelte/icons/upload';

	// The explicit upload affordance in the page header: a real file picker for
	// people who'd rather click than drag. Disabled until there's a destination
	// folder to upload into.
	let { folderId }: { folderId: string | null } = $props();

	let input = $state<HTMLInputElement | null>(null);

	function onchange(event: Event) {
		const target = event.currentTarget as HTMLInputElement;
		if (folderId && target.files && target.files.length > 0) {
			uploads.enqueue(Array.from(target.files), folderId);
		}
		// Reset so selecting the same file again still fires a change.
		target.value = '';
	}
</script>

<input bind:this={input} type="file" multiple class="hidden" {onchange} />
<Button
	size="sm"
	class="bg-primary text-primary-foreground hover:bg-primary/90 h-9 gap-2 rounded-[9px] px-3.5 font-semibold"
	disabled={!folderId}
	onclick={() => input?.click()}
>
	<UploadIcon data-icon="inline-start" class="size-[15px]" />
	<span class="sr-only sm:not-sr-only">Upload</span>
</Button>
