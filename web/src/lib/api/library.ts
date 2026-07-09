import { request } from './client';
import type { FolderContents, SearchResults, StorageUsage } from './types';

/** Filename search across the current user's tree. */
export function search(query: string, signal?: AbortSignal): Promise<SearchResults> {
	return request('/api/search', { query: { q: query }, signal });
}

/** Total bytes stored by the current user. */
export function storageUsage(): Promise<StorageUsage> {
	return request('/api/storage-usage');
}

export function listTrash(): Promise<FolderContents> {
	return request('/api/trash');
}

export function emptyTrash(): Promise<void> {
	return request('/api/trash', { method: 'DELETE' });
}

export function restoreFile(id: string): Promise<void> {
	return request(`/api/trash/files/${encodeURIComponent(id)}/restore`, { method: 'POST' });
}

export function restoreFolder(id: string): Promise<void> {
	return request(`/api/trash/folders/${encodeURIComponent(id)}/restore`, { method: 'POST' });
}
