CREATE TABLE IF NOT EXISTS files (
	id TEXT PRIMARY KEY,
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	folder_id TEXT NOT NULL REFERENCES folders(id) ON DELETE CASCADE,
	name TEXT NOT NULL,
	size_bytes INTEGER NOT NULL CHECK (size_bytes >= 0),
	content_type TEXT NOT NULL DEFAULT 'application/octet-stream',
	created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
	updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
	deleted_at TEXT
);

CREATE UNIQUE INDEX IF NOT EXISTS files_sibling_name_idx
	ON files(user_id, folder_id, name)
	WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS files_folder_idx ON files(user_id, folder_id)
	WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS upload_sessions (
	id TEXT PRIMARY KEY,
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	folder_id TEXT NOT NULL REFERENCES folders(id) ON DELETE CASCADE,
	original_name TEXT NOT NULL,
	content_type TEXT NOT NULL DEFAULT 'application/octet-stream',
	length_bytes INTEGER NOT NULL CHECK (length_bytes >= 0),
	offset_bytes INTEGER NOT NULL DEFAULT 0 CHECK (offset_bytes >= 0),
	completed_file_id TEXT REFERENCES files(id) ON DELETE SET NULL,
	created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
	updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
	CHECK (offset_bytes <= length_bytes)
);

CREATE INDEX IF NOT EXISTS upload_sessions_user_idx ON upload_sessions(user_id, id);
