<script lang="ts">
	import { api, type ListedFile } from '$lib/api';
	import { fileKind } from './file-kind';
	import FileThumbnail from './file-thumbnail.svelte';
	import { formatBytes } from '$lib/format';

	// Canonical grid representation of a File: a preview tile (thumbnail or the
	// backend's rendered type-placeholder) over a name + type · size caption.
	// Clicking downloads the file. `index` drives the staggered entrance.
	let { file, index = 0 }: { file: ListedFile; index?: number } = $props();

	const kind = $derived(fileKind(file.content_type));
	const Icon = $derived(kind.icon);
</script>

<a
	href={api.fileDownloadUrl(file.id)}
	download
	style="--i: {index};"
	class="tile-in group bg-card hover:border-primary/40 focus-visible:ring-ring/60 flex flex-col border transition-[color,border-color,box-shadow,transform] duration-150 ease-out hover:-translate-y-px hover:shadow-sm focus-visible:ring-2 focus-visible:outline-none"
>
	<div class="aspect-[4/3] overflow-hidden border-b">
		<FileThumbnail {file} />
	</div>
	<div class="flex items-start gap-2 p-2.5">
		<Icon class="text-muted-foreground mt-0.5 size-4 shrink-0" />
		<div class="min-w-0 flex-1">
			<p class="truncate text-sm font-medium" title={file.name}>{file.name}</p>
			<p class="text-muted-foreground truncate text-xs">
				{kind.label} · {formatBytes(file.size_bytes)}
			</p>
		</div>
	</div>
</a>

<style>
	@keyframes tile-in {
		from {
			opacity: 0;
			transform: translateY(6px);
		}
		to {
			opacity: 1;
			transform: none;
		}
	}
	@media (prefers-reduced-motion: no-preference) {
		.tile-in {
			animation: tile-in 260ms cubic-bezier(0.22, 1, 0.36, 1) backwards;
			animation-delay: calc(22ms * min(var(--i, 0), 12));
		}
	}
</style>
