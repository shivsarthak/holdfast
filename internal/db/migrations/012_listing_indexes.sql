-- Folder listings order by lower(name). Without an index covering both the
-- (user_id, folder_id) seek and that sort order, SQLite prefers the search
-- indexes from 007 to avoid the sort — seeking on user_id alone and scanning
-- every row the user owns, which makes listing any folder slow down with the
-- total library size (see BenchmarkScaleListFixedFolder).

CREATE INDEX IF NOT EXISTS files_folder_name_idx
	ON files(user_id, folder_id, lower(name), name)
	WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS folders_parent_name_idx
	ON folders(user_id, parent_id, lower(name), name)
	WHERE deleted_at IS NULL;

-- Strictly covered by files_folder_name_idx.
DROP INDEX IF EXISTS files_folder_idx;
