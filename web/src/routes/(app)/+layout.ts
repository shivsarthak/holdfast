import { redirect } from '@sveltejs/kit';
import { api } from '$lib/api';
import { session } from '$lib/stores/session.svelte';
import type { LayoutLoad } from './$types';

// Client-side session guard for the authenticated app shell. Runs in the browser
// (ssr = false); any unauthenticated or failed session probe bounces to /login
// with a redirect back to the requested path — or to /setup on a fresh install
// that has no Admin yet, so the very first visit lands on bootstrap.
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
		// Defaults to false, so a failed probe falls back to the login screen.
		let bootstrapRequired = false;
		try {
			bootstrapRequired = (await api.bootstrapStatus()).required;
		} catch {
			// Keep the login fallback.
		}
		if (bootstrapRequired) {
			redirect(307, '/setup');
		}
		const target = url.pathname + url.search;
		redirect(307, `/login?redirect=${encodeURIComponent(target)}`);
	}
	return { user };
};
