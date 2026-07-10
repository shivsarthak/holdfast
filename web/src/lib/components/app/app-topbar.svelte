<script lang="ts">
	import SearchCommand from './search-command.svelte';
	import NavUser from './nav-user.svelte';
	import { toggleMode } from 'mode-watcher';
	import AnchorIcon from '@lucide/svelte/icons/anchor';
	import MoonIcon from '@lucide/svelte/icons/moon';
	import SunIcon from '@lucide/svelte/icons/sun';

	// The global 54px top bar from the design: brand on the left, the search
	// field dead-center (440px), theme toggle and account avatar on the right.
	// It spans the full viewport width; the sidebar starts below it.
	//
	// The dead-center search is a desktop luxury: below md the absolute overlay
	// would sit on top of the right-side controls, so the field drops into the
	// normal flex flow and simply fills the space between brand and controls.
</script>

<header class="bg-card relative z-10 flex h-[54px] shrink-0 items-center gap-3.5 border-b px-4">
	<a href="/" class="flex shrink-0 items-center gap-3.5" aria-label="Home">
		<div
			class="bg-primary text-primary-foreground flex size-[27px] items-center justify-center rounded-lg"
		>
			<AnchorIcon class="size-[15px]" />
		</div>
		<span class="hidden text-[15px] font-bold sm:inline">Holdfast</span>
	</a>
	<!-- md+: absolute centering (not flex auto-margins) so the field stays centered
	     on the viewport regardless of how wide the brand and right-side controls
	     are. Below md it participates in the flex row instead — an absolute overlay
	     would cover the theme toggle on narrow viewports. -->
	<div
		class="flex min-w-0 flex-1 justify-center md:pointer-events-none md:absolute md:inset-x-0 md:px-16"
	>
		<div class="w-full max-w-[440px] md:pointer-events-auto">
			<SearchCommand />
		</div>
	</div>
	<div class="ml-auto flex shrink-0 items-center gap-3.5">
		<button
			type="button"
			onclick={toggleMode}
			aria-label="Toggle theme"
			class="border-border bg-card text-muted-foreground hover:text-foreground inline-flex size-[33px] shrink-0 items-center justify-center rounded-[9px] border transition-colors"
		>
			<MoonIcon class="size-[15px] dark:hidden" />
			<SunIcon class="hidden size-[15px] dark:block" />
		</button>
		<NavUser />
	</div>
</header>
