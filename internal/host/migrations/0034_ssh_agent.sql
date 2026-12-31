-- A host can log in with ssh-agent (issue #34). agent_key is the fingerprint of the key
-- to offer, empty for all it holds, and agent_key_name the comment the user knows it by.
-- SQLite changes no CHECK, so the method moves to a new column that takes the old name.
ALTER TABLE hosts ADD COLUMN login_method TEXT NOT NULL DEFAULT 'password' CHECK (login_method IN ('password', 'key', 'ssh-agent'));
UPDATE hosts SET login_method = auth_method;
ALTER TABLE hosts DROP COLUMN auth_method;
ALTER TABLE hosts RENAME COLUMN login_method TO auth_method;
ALTER TABLE hosts ADD COLUMN agent_key TEXT NOT NULL DEFAULT '';
ALTER TABLE hosts ADD COLUMN agent_key_name TEXT NOT NULL DEFAULT '';
