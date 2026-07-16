-- Optional password protection for Share Links. NULL means the link works as
-- before (possession of the token is the whole grant); a non-NULL value is an
-- Argon2id hash a visitor must match before the link resolves.
ALTER TABLE share_links ADD COLUMN password_hash TEXT;
