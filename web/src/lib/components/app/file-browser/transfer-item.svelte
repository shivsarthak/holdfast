<script lang="ts">
	import type { UploadItem } from '$lib/stores/uploads.svelte';
	import { fileKind } from './file-kind';
	import { formatBytes } from '$lib/format';
	import { Button } from '$lib/components/ui/button';
	import PauseIcon from '@lucide/svelte/icons/pause';
	import PlayIcon from '@lucide/svelte/icons/play';
	import XIcon from '@lucide/svelte/icons/x';
	import RotateCwIcon from '@lucide/svelte/icons/rotate-cw';
	import CheckIcon from '@lucide/svelte/icons/check';
	import TriangleAlertIcon from '@lucide/svelte/icons/triangle-alert';

	// One row of the transfer tray: a genuinely stateful widget showing a single
	// upload's progress and the right control for its state. Purely presentational
	// — it takes an UploadItem and callbacks, holds no upload logic — so its every
	// state is directly testable (see transfer-item.test.ts).
	let {
		item,
		onpause,
		onresume,
		oncancel,
		onretry
	}: {
		item: UploadItem;
		onpause: (id: string) => void;
		onresume: (id: string) => void;
		oncancel: (id: string) => void;
		onretry: (id: string) => void;
	} = $props();

	const kind = $derived(fileKind(item.contentType));
	const Icon = $derived(kind.icon);

	// A zero-byte upload is 100% the instant it exists; otherwise it's the
	// confirmed fraction, clamped so a late offset correction can't overshoot.
	const percent = $derived(
		item.status === 'done'
			? 100
			: item.size === 0
				? 0
				: Math.min(100, Math.round((item.uploaded / item.size) * 100))
	);

	// The status line pairs an icon/text with color so state never rests on hue
	// alone (PRODUCT.md: never rely on color alone).
	const statusLabel = $derived.by(() => {
		switch (item.status) {
			case 'queued':
				return 'Waiting…';
			case 'uploading':
				return `${formatBytes(item.uploaded)} of ${formatBytes(item.size)}`;
			case 'paused':
				return `Paused · ${percent}%`;
			case 'done':
				return 'Uploaded';
			case 'error':
				return item.error ?? 'Upload failed';
			case 'canceled':
				return 'Canceled';
		}
	});
</script>

<div class="flex items-center gap-3 px-3 py-2.5" data-status={item.status}>
	<span
		class="text-muted-foreground flex size-8 shrink-0 items-center justify-center"
		class:text-primary={item.status === 'done'}
		class:text-destructive={item.status === 'error'}
	>
		{#if item.status === 'done'}
			<CheckIcon class="size-4" />
		{:else if item.status === 'error'}
			<TriangleAlertIcon class="size-4" />
		{:else}
			<Icon class="size-4" />
		{/if}
	</span>

	<div class="min-w-0 flex-1">
		<p class="truncate text-sm font-medium" title={item.name}>{item.name}</p>
		<p
			class="truncate text-xs"
			class:text-destructive={item.status === 'error'}
			class:text-muted-foreground={item.status !== 'error'}
		>
			{statusLabel}
		</p>

		{#if item.status !== 'done' && item.status !== 'error'}
			<div
				class="bg-muted mt-1.5 h-1 w-full overflow-hidden rounded-full"
				role="progressbar"
				aria-valuemin={0}
				aria-valuemax={100}
				aria-valuenow={percent}
				aria-label="Upload progress for {item.name}"
			>
				<div
					class="h-full rounded-full transition-[width] duration-200 ease-out motion-reduce:transition-none"
					class:bg-primary={item.status === 'uploading' || item.status === 'queued'}
					class:bg-muted-foreground={item.status === 'paused'}
					class:progress-indeterminate={item.status === 'queued'}
					style="width: {item.status === 'queued' ? 100 : percent}%"
				></div>
			</div>
		{/if}
	</div>

	<div class="flex shrink-0 items-center gap-0.5">
		{#if item.status === 'uploading' || item.status === 'queued'}
			<Button
				variant="ghost"
				size="icon-sm"
				onclick={() => onpause(item.id)}
				aria-label="Pause upload of {item.name}"
			>
				<PauseIcon />
			</Button>
		{:else if item.status === 'paused'}
			<Button
				variant="ghost"
				size="icon-sm"
				onclick={() => onresume(item.id)}
				aria-label="Resume upload of {item.name}"
			>
				<PlayIcon />
			</Button>
		{:else if item.status === 'error'}
			<Button
				variant="ghost"
				size="icon-sm"
				onclick={() => onretry(item.id)}
				aria-label="Retry upload of {item.name}"
			>
				<RotateCwIcon />
			</Button>
		{/if}

		{#if item.status !== 'done'}
			<Button
				variant="ghost"
				size="icon-sm"
				class="text-muted-foreground hover:text-foreground"
				onclick={() => oncancel(item.id)}
				aria-label="Cancel upload of {item.name}"
			>
				<XIcon />
			</Button>
		{/if}
	</div>
</div>

<style>
	/* Queued rows show an indeterminate sweep so a waiting upload reads as pending
	   rather than stalled. Suppressed under reduced motion, where the full-width
	   muted bar alone signals "waiting". */
	.progress-indeterminate {
		background: linear-gradient(90deg, transparent 0%, var(--color-primary) 50%, transparent 100%);
		background-size: 40% 100%;
		background-repeat: no-repeat;
		animation: progress-sweep 1.4s ease-in-out infinite;
	}
	@keyframes progress-sweep {
		0% {
			background-position: -40% 0;
		}
		100% {
			background-position: 140% 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.progress-indeterminate {
			animation: none;
			background: var(--color-muted-foreground);
		}
	}
</style>
