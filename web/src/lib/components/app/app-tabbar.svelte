<script lang="ts">
	import { page } from '$app/state';
	import { navItems, isActive } from './nav';
	import { session } from '$lib/stores/session.svelte';

	// Mobile navigation per the design: a bottom tab bar replaces the sidebar
	// under the md breakpoint. Same nav data, same admin gating.
	const items = $derived(navItems.filter((item) => !item.adminOnly || session.isAdmin));
</script>

<nav
	class="bg-card fixed inset-x-0 bottom-0 z-10 flex border-t pb-[env(safe-area-inset-bottom)] md:hidden"
>
	{#each items as item (item.href)}
		{@const active = isActive(item.href, page.url.pathname)}
		<a
			href={item.href}
			class={active
				? 'text-primary flex flex-1 flex-col items-center gap-[3px] pt-2 pb-2.5 text-[10.5px] font-medium'
				: 'text-muted-foreground flex flex-1 flex-col items-center gap-[3px] pt-2 pb-2.5 text-[10.5px] font-medium'}
		>
			<item.icon class="size-[18px]" />
			<span>{item.label}</span>
		</a>
	{/each}
</nav>
