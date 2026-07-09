-- Track the most recent successful login per user for the admin user list.
-- Nullable: NULL means the account has never signed in.
ALTER TABLE users ADD COLUMN last_login_at TEXT;
