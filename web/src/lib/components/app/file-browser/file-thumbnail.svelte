<script lang="ts">
	import { api, type ListedFile } from '$lib/api';
	import { fileKind } from './file-kind';

	// The preview area of a grid tile. We ask the backend for a preview for every
	// file — it returns a real raster thumbnail when it can (images always;
	// video/PDF when ffmpeg/poppler are present) and a rendered type-placeholder
	// otherwise — so the grid reads as one consistent system instead of mixing
	// real thumbnails with ad-hoc icons. Only a genuine 404 (preview never
	// generated) falls through to the local type icon. Parent grids key each tile
	// by file id, so this component's state resets when the tile is reused.
	let { file }: { file: ListedFile } = $props();

	const kind = $derived(fileKind(file.content_type));
	let failed = $state(false);
	let loaded = $state(false);

	const Icon = $derived(kind.icon);
</script>

<div class="bg-muted/60 relative flex h-full w-full items-center justify-center overflow-hidden">
	{#if !failed}
		<img
			src={api.filePreviewUrl(file.id)}
			alt=""
			data-testid="file-thumbnail"
			loading="lazy"
			decoding="async"
			class="h-full w-full object-cover transition-opacity duration-300 ease-out motion-reduce:transition-none"
			class:opacity-0={!loaded}
			onload={() => (loaded = true)}
			onerror={() => (failed = true)}
		/>
	{/if}
	{#if failed || !loaded}
		<div class="text-muted-foreground/70 absolute inset-0 flex items-center justify-center">
			<Icon class="size-8" />
		</div>
	{/if}
</div>
