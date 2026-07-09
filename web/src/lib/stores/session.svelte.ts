import { ApiError, api, type User } from '$lib/api';

// App-wide session state. Because the app is a client-rendered SPA (ssr = false),
// the current user is resolved once against /api/session and kept in a rune so
// the shell and route guards can read it synchronously.

class SessionStore {
	current = $state<User | null>(null);
	/** The signed-in user's private root folder id, or null when unauthenticated. */
	rootFolderId = $state<string | null>(null);
	/** True until the first /api/session probe resolves. */
	loading = $state(true);

	get isAuthenticated(): boolean {
		return this.current !== null;
	}

	get isAdmin(): boolean {
		return this.current?.role === 'admin';
	}

	/** Probe the backend for an existing session. Safe to call repeatedly. */
	async refresh(): Promise<User | null> {
		this.loading = true;
		try {
			const result = await api.session();
			// A missing/HTML response (e.g. static preview with no backend) is
			// treated the same as an unauthenticated session.
			this.current = result?.user ?? null;
			this.rootFolderId = result?.root_folder_id ?? null;
			return this.current;
		} catch (error) {
			if (error instanceof ApiError && error.isUnauthorized) {
				this.current = null;
				this.rootFolderId = null;
				return null;
			}
			throw error;
		} finally {
			this.loading = false;
		}
	}

	async login(username: string, password: string): Promise<User> {
		const { user, root_folder_id } = await api.login({ username, password });
		this.current = user;
		this.rootFolderId = root_folder_id;
		this.loading = false;
		return user;
	}

	async logout(): Promise<void> {
		try {
			await api.logout();
		} finally {
			this.current = null;
			this.rootFolderId = null;
		}
	}

	set(user: User | null) {
		this.current = user;
		this.loading = false;
	}
}

export const session = new SessionStore();
