<script lang="ts">
	import * as Sidebar from '$lib/components/ui/sidebar';
	import AppSidebar from '$lib/components/app/app-sidebar.svelte';
	import TransferTray from '$lib/components/app/file-browser/transfer-tray.svelte';

	let { children } = $props();
</script>

<Sidebar.Provider>
	<AppSidebar />
	<Sidebar.Inset>
		{@render children()}
	</Sidebar.Inset>
</Sidebar.Provider>

<!-- Mounted once at the shell so uploads stay visible and keep running while the
     user navigates between folders and pages. -->
<TransferTray />
