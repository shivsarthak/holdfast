CREATE INDEX IF NOT EXISTS folders_user_search_name_idx
	ON folders(user_id, lower(name))
	WHERE parent_id IS NOT NULL AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS files_user_search_name_idx
	ON files(user_id, lower(name))
	WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS files_user_usage_idx
	ON files(user_id);
