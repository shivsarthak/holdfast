<script lang="ts">
	import { page } from '$app/state';
	import NavStorage from './nav-storage.svelte';
	import { navItems, isActive } from './nav';
	import { session } from '$lib/stores/session.svelte';
	import { uploads } from '$lib/stores/uploads.svelte';
	import UploadIcon from '@lucide/svelte/icons/upload';

	// The 220px rail from the design, below the top bar: a full-width primary
	// Upload button, a flat nav list, and the storage meter pinned to the bottom.
	// Admin-only items collapse away so the shell never shows an affordance the
	// user can't reach. Hidden on mobile, where the bottom tab bar takes over.
	const items = $derived(navItems.filter((item) => !item.adminOnly || session.isAdmin));

	// Upload lands in the folder currently in view when browsing files, and in
	// the library root from any other page — the button is always meaningful.
	const uploadFolderId = $derived(
		page.url.pathname === '/'
			? (page.url.searchParams.get('folder') ?? session.rootFolderId)
			: session.rootFolderId
	);

	let input = $state<HTMLInputElement | null>(null);

	function onchange(event: Event) {
		const target = event.currentTarget as HTMLInputElement;
		if (uploadFolderId && target.files && target.files.length > 0) {
			uploads.enqueue(Array.from(target.files), uploadFolderId);
		}
		// Reset so selecting the same file again still fires a change.
		target.value = '';
	}
</script>

<input bind:this={input} type="file" multiple class="hidden" {onchange} />

<aside class="bg-card hidden w-[220px] shrink-0 flex-col gap-0.5 border-r p-3 md:flex">
	<button
		type="button"
		class="bg-primary text-primary-foreground hover:bg-primary/90 mb-2.5 flex h-[38px] w-full items-center justify-center gap-2 rounded-[9px] font-semibold transition-colors disabled:opacity-50"
		disabled={!uploadFolderId}
		onclick={() => input?.click()}
	>
		<UploadIcon class="size-[15px]" />
		Upload
	</button>

	{#each items as item (item.href)}
		{@const active = isActive(item.href, page.url.pathname)}
		<a
			href={item.href}
			class={active
				? 'bg-accent text-accent-foreground flex h-[35px] items-center gap-2.5 rounded-lg px-3 font-medium'
				: 'text-muted-foreground hover:bg-secondary/60 hover:text-foreground flex h-[35px] items-center gap-2.5 rounded-lg px-3 font-medium transition-colors'}
		>
			<item.icon class="size-[15px] shrink-0" />
			<span class="truncate">{item.label}</span>
		</a>
	{/each}

	<div class="flex-1"></div>
	<NavStorage />
</aside>
