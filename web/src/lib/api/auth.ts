import { request } from './client';
import type { BootstrapStatus, Credentials, ManagedUser, User } from './types';

/**
 * Report whether first-run bootstrap is still open (no Admin exists yet). Public
 * and unauthenticated, so the UI can choose the bootstrap vs. login screen
 * before anyone is signed in.
 */
export function bootstrapStatus(): Promise<BootstrapStatus> {
	return request('/api/bootstrap');
}

/**
 * First-run bootstrap: create the initial Admin account. Succeeds only on an
 * empty install — once an Admin exists the backend returns 409.
 */
export function bootstrap(credentials: Credentials): Promise<{ user: ManagedUser }> {
	return request('/api/bootstrap', { method: 'POST', body: credentials });
}

export function login(credentials: Credentials): Promise<{ user: User }> {
	return request('/api/login', { method: 'POST', body: credentials });
}

export function logout(): Promise<void> {
	return request('/api/logout', { method: 'POST' });
}

/** Return the current session's user, or throw ApiError(401) if unauthenticated. */
export function session(): Promise<{ user: User }> {
	return request('/api/session');
}
