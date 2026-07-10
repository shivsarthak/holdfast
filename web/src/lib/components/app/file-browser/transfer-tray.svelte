<script lang="ts">
	import { uploads } from '$lib/stores/uploads.svelte';
	import TransferItem from './transfer-item.svelte';
	import { Button } from '$lib/components/ui/button';
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import XIcon from '@lucide/svelte/icons/x';

	// The persistent transfer tray: pinned bottom-right, it survives folder
	// navigation because it's mounted once in the (app) layout and reads the
	// module-scoped upload manager. Collapses to its header; hidden entirely when
	// there's nothing to show.
	let collapsed = $state(false);

	const items = $derived(uploads.items);
	const active = $derived(uploads.activeCount);
	const percent = $derived(Math.round(uploads.overallProgress * 100));

	const done = $derived(items.filter((i) => i.status === 'done').length);
	const failed = $derived(items.filter((i) => i.status === 'error').length);
	const finished = $derived(
		items.every((i) => i.status === 'done' || i.status === 'error' || i.status === 'canceled')
	);

	// The header line reports the aggregate honestly: what's uploading, or the
	// settled result once everything's done.
	const summary = $derived.by(() => {
		if (active > 0) {
			const total = items.filter((i) => i.status !== 'canceled' && i.status !== 'error').length;
			return `Uploading ${done + 1} of ${total} · ${percent}%`;
		}
		if (failed > 0) return `${done} uploaded · ${failed} failed`;
		if (done > 0) return `${done} ${done === 1 ? 'file' : 'files'} uploaded`;
		return 'Transfers';
	});

	// Warn before leaving with uploads still in flight — losing them silently
	// would violate the "trust through clarity" principle.
	$effect(() => {
		if (active === 0) return;
		const handler = (event: BeforeUnloadEvent) => event.preventDefault();
		window.addEventListener('beforeunload', handler);
		return () => window.removeEventListener('beforeunload', handler);
	});
</script>

{#if items.length > 0}
	<!-- bottom-20 below md clears the bottom tab bar (same offset as the bulk
	     bar); on desktop the tray sits in the usual bottom-right corner. -->
	<section
		class="bg-card fixed right-4 bottom-20 z-40 flex w-[min(22rem,calc(100vw-2rem))] flex-col overflow-hidden rounded-xl border shadow-lg md:bottom-4"
		aria-label="File transfers"
	>
		<header class="flex items-center gap-2 border-b px-3.5 py-2.5">
			<div class="min-w-0 flex-1">
				<p class="truncate text-[13px] font-semibold" role="status" aria-live="polite">
					{summary}
				</p>
			</div>
			{#if finished}
				<Button
					variant="ghost"
					size="icon-sm"
					class="text-muted-foreground"
					onclick={() => uploads.clearFinished()}
					aria-label="Dismiss finished transfers"
				>
					<XIcon />
				</Button>
			{/if}
			<Button
				variant="ghost"
				size="icon-sm"
				class="text-muted-foreground"
				onclick={() => (collapsed = !collapsed)}
				aria-expanded={!collapsed}
				aria-label={collapsed ? 'Expand transfers' : 'Collapse transfers'}
			>
				<ChevronDownIcon
					class="transition-transform duration-200 motion-reduce:transition-none {collapsed
						? 'rotate-180'
						: ''}"
				/>
			</Button>
		</header>

		{#if !collapsed}
			<div class="max-h-[min(24rem,60vh)] divide-y overflow-y-auto">
				{#each items as item (item.id)}
					<TransferItem
						{item}
						onpause={(id) => uploads.pause(id)}
						onresume={(id) => uploads.resume(id)}
						oncancel={(id) => uploads.cancel(id)}
						onretry={(id) => uploads.retry(id)}
					/>
				{/each}
			</div>
		{/if}
	</section>
{/if}
