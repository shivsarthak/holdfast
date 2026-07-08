CREATE TABLE IF NOT EXISTS folders (
	id TEXT PRIMARY KEY,
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	parent_id TEXT REFERENCES folders(id) ON DELETE CASCADE,
	name TEXT NOT NULL,
	created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
	updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

CREATE UNIQUE INDEX IF NOT EXISTS folders_single_root_per_user_idx
	ON folders(user_id)
	WHERE parent_id IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS folders_sibling_name_idx
	ON folders(user_id, parent_id, name)
	WHERE parent_id IS NOT NULL;

INSERT INTO folders (id, user_id, parent_id, name, created_at, updated_at)
SELECT lower(hex(randomblob(16))), users.id, NULL, '', users.created_at, users.updated_at
FROM users
WHERE NOT EXISTS (
	SELECT 1
	FROM folders
	WHERE folders.user_id = users.id
	  AND folders.parent_id IS NULL
);
