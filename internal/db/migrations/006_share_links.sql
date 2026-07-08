CREATE TABLE IF NOT EXISTS share_links (
	id TEXT PRIMARY KEY,
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	target_type TEXT NOT NULL CHECK (target_type IN ('file', 'folder')),
	target_id TEXT NOT NULL,
	token_hash TEXT NOT NULL UNIQUE,
	created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
	revoked_at TEXT
);

CREATE INDEX IF NOT EXISTS share_links_owner_idx
	ON share_links(user_id, id)
	WHERE revoked_at IS NULL;

CREATE INDEX IF NOT EXISTS share_links_target_idx
	ON share_links(user_id, target_type, target_id)
	WHERE revoked_at IS NULL;
