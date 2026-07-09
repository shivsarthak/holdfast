import { request } from './client';
import type { Credentials, ManagedUser } from './types';

// Admin-only account management. There is deliberately no open registration —
// only an Admin can create users.

export function listUsers(): Promise<{ users: ManagedUser[] }> {
	return request('/api/users');
}

export function createUser(credentials: Credentials): Promise<{ user: ManagedUser }> {
	return request('/api/users', { method: 'POST', body: credentials });
}

export function deleteUser(id: string): Promise<void> {
	return request(`/api/users/${encodeURIComponent(id)}`, { method: 'DELETE' });
}

/** Trigger a DB↔disk reconcile scan (Admin only). */
export function reconcile(): Promise<void> {
	return request('/api/admin/reconcile', { method: 'POST' });
}
