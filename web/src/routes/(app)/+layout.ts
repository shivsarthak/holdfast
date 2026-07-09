import { redirect } from '@sveltejs/kit';
import { session } from '$lib/stores/session.svelte';
import type { LayoutLoad } from './$types';

// Client-side session guard for the authenticated app shell. Runs in the browser
// (ssr = false); any unauthenticated or failed session probe bounces to /login
// with a redirect back to the requested path.
export const load: LayoutLoad = async ({ url }) => {
	let user = session.current;
	if (!user) {
		try {
			user = await session.refresh();
		} catch {
			user = null;
		}
	}
	if (!user) {
		const target = url.pathname + url.search;
		redirect(307, `/login?redirect=${encodeURIComponent(target)}`);
	}
	return { user };
};
