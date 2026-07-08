ALTER TABLE folders ADD COLUMN deleted_at TEXT;

DROP INDEX IF EXISTS folders_sibling_name_idx;

CREATE UNIQUE INDEX IF NOT EXISTS folders_sibling_name_idx
	ON folders(user_id, parent_id, name)
	WHERE parent_id IS NOT NULL AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS folders_parent_idx
	ON folders(user_id, parent_id)
	WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS files_deleted_idx
	ON files(user_id, deleted_at)
	WHERE deleted_at IS NOT NULL;

CREATE INDEX IF NOT EXISTS folders_deleted_idx
	ON folders(user_id, deleted_at)
	WHERE deleted_at IS NOT NULL;
