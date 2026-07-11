<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu';
	import { cn } from '$lib/utils';
	import { uploads } from '$lib/stores/uploads.svelte';
	import UploadIcon from '@lucide/svelte/icons/upload';
	import FileIcon from '@lucide/svelte/icons/file';
	import FolderIcon from '@lucide/svelte/icons/folder';

	// The explicit upload affordance in the page header and empty state: a real
	// file picker for people who'd rather click than drag. Disabled until there's
	// a destination folder to upload into. Two hidden inputs back one button: a
	// plain multi-file picker, and a `webkitdirectory` picker whose selected
	// files carry `webkitRelativePath` so the upload queue can recreate the
	// folder structure server-side.
	let {
		folderId,
		label = 'responsive',
		class: className
	}: {
		folderId: string | null;
		/** 'responsive' collapses the label to the icon below `sm`; 'always' keeps it. */
		label?: 'responsive' | 'always';
		class?: string;
	} = $props();

	let fileInput = $state<HTMLInputElement | null>(null);
	let folderInput = $state<HTMLInputElement | null>(null);

	function onchange(event: Event) {
		const target = event.currentTarget as HTMLInputElement;
		if (folderId && target.files && target.files.length > 0) {
			uploads.enqueue(Array.from(target.files), folderId);
		}
		// Reset so selecting the same file (or folder) again still fires a change.
		target.value = '';
	}
</script>

<input bind:this={fileInput} type="file" multiple class="hidden" {onchange} />
<input bind:this={folderInput} type="file" multiple webkitdirectory class="hidden" {onchange} />

<DropdownMenu.Root>
	<DropdownMenu.Trigger>
		{#snippet child({ props })}
			<Button
				{...props}
				size="sm"
				class={cn(
					'bg-primary text-primary-foreground hover:bg-primary/90 h-9 gap-2 rounded-[9px] px-3.5 font-semibold',
					className
				)}
				disabled={!folderId}
			>
				<UploadIcon data-icon="inline-start" class="size-[15px]" />
				<span class={label === 'always' ? undefined : 'sr-only sm:not-sr-only'}>Upload</span>
			</Button>
		{/snippet}
	</DropdownMenu.Trigger>
	<DropdownMenu.Content align="end">
		<DropdownMenu.Item onSelect={() => fileInput?.click()}>
			<FileIcon data-icon="inline-start" class="size-4" />
			Upload files
		</DropdownMenu.Item>
		<DropdownMenu.Item onSelect={() => folderInput?.click()}>
			<FolderIcon data-icon="inline-start" class="size-4" />
			Upload folder
		</DropdownMenu.Item>
	</DropdownMenu.Content>
</DropdownMenu.Root>
