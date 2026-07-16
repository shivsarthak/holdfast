// Wire types mirroring the Go backend's JSON responses (internal/server/*.go).
// Field names use snake_case to match the API exactly — do not rename them.

export type Role = 'admin' | 'user';

/** The authenticated principal, as returned by /api/session and /api/login. */
export interface User {
	id: string;
	username: string;
	role: Role;
}

/** A user as seen by an Admin managing accounts (includes their root folder). */
export interface ManagedUser {
	id: string;
	username: string;
	role: Role;
	root_folder_id: string;
	/** ISO-8601 timestamp of when the account was created. */
	created_at: string;
	/** ISO-8601 timestamp of the last successful login, or null if never. */
	last_login_at: string | null;
	/** Total bytes stored by the user (trashed items still count). */
	used_bytes: number;
}

export interface Folder {
	id: string;
	user_id: string;
	parent_id: string | null;
	name: string;
}

export interface ListedFile {
	id: string;
	folder_id: string;
	name: string;
	size_bytes: number;
	content_type: string;
	/** ISO-8601 timestamp of when the file was first stored. */
	created_at: string;
	/** ISO-8601 timestamp of the last change (rename, move, restore). */
	updated_at: string;
}

export interface FolderContents {
	folder: Folder;
	folders: Folder[];
	files: ListedFile[];
	/** Ancestor chain from the root down to this folder's parent (root first). */
	ancestors: Folder[];
	/** Listed children with at least one active Share Link (direct shares only). */
	shared_folder_ids: string[];
	shared_file_ids: string[];
	/**
	 * Present when the folder holds more files than one server page: pass it
	 * back as `file_cursor` to fetch the following files. Folders, ancestors,
	 * and share ids are complete on every page; only `files` is windowed.
	 */
	next_file_cursor?: string;
}

/**
 * Items as they landed after a move/copy. Names may differ from the source
 * items: the backend auto-renames on collision ("report.pdf" → "report (1).pdf"),
 * and the UI diffs these against the requested items to surface that.
 */
export interface OperationItems {
	files: ListedFile[];
	folders: Folder[];
}

/** The principal plus their root folder id, from /api/login and /api/session. */
export interface SessionResponse {
	user: User;
	root_folder_id: string;
}

export interface SearchResults {
	query: string;
	folders: Folder[];
	files: ListedFile[];
}

export interface StorageUsage {
	used_bytes: number;
}

export type ShareTargetType = 'file' | 'folder';

export interface ShareLink {
	id: string;
	target_type: ShareTargetType;
	target_id: string;
	url: string;
	/** Optional owner-facing note ("For the design team"); never shown to visitors. */
	label: string;
	created_at: string;
	/** True when visitors must enter a password before the link resolves. */
	password_protected: boolean;
}

/**
 * A Share Link on the owner's "Shared" overview, joined with its target. A
 * trashed target keeps its link (`target_available: false`) and works again
 * if restored before purge.
 */
export interface OwnedShareLink extends ShareLink {
	target_name: string;
	target_available: boolean;
}

/** The trimmed link identity embedded in anonymous share responses. */
export interface SharedLinkSummary {
	target_type: ShareTargetType;
	target_id: string;
}

/**
 * A folder as exposed through a Share Link. The shared root's `parent_id` is
 * always null — anonymous visitors can't see above the share boundary.
 */
export interface SharedFolder {
	id: string;
	parent_id: string | null;
	name: string;
}

/** GET /api/share-links/:token for a file-type link. */
export interface SharedFileResponse {
	share_link: SharedLinkSummary;
	file: ListedFile;
	download_url: string;
}

/** GET /api/share-links/:token (folder link) and .../folders/:id. */
export interface SharedFolderResponse {
	share_link: SharedLinkSummary;
	folder: SharedFolder;
	folders: SharedFolder[];
	files: ListedFile[];
	/** Present when more files follow; see FolderContents.next_file_cursor. */
	next_file_cursor?: string;
}

export interface Credentials {
	username: string;
	password: string;
}

/** Whether first-run bootstrap is still open, from GET /api/bootstrap. */
export interface BootstrapStatus {
	required: boolean;
}
