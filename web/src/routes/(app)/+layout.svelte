<script lang="ts">
	import AppTopbar from '$lib/components/app/app-topbar.svelte';
	import AppSidebar from '$lib/components/app/app-sidebar.svelte';
	import AppTabbar from '$lib/components/app/app-tabbar.svelte';
	import TransferTray from '$lib/components/app/file-browser/transfer-tray.svelte';

	let { children } = $props();
</script>

<!-- The design's shell: a full-width 54px top bar, with the 220px sidebar and
     the scrolling content region side by side underneath it. 13.5px base type
     per the design's screen spec. -->
<div class="flex h-svh flex-col text-[13.5px]">
	<AppTopbar />
	<div class="flex min-h-0 flex-1">
		<AppSidebar />
		<main class="flex min-w-0 flex-1 flex-col overflow-y-auto pb-16 md:pb-0">
			{@render children()}
		</main>
	</div>
</div>

<AppTabbar />

<!-- Mounted once at the shell so uploads stay visible and keep running while the
     user navigates between folders and pages. -->
<TransferTray />
