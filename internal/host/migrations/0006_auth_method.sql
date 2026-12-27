-- How a host authenticates (issue #6). key_path is where the private key file
-- is; its content is never stored. Hosts saved before keep using a password.
ALTER TABLE hosts ADD COLUMN auth_method TEXT NOT NULL DEFAULT 'password' CHECK (auth_method IN ('password', 'key'));
ALTER TABLE hosts ADD COLUMN key_path TEXT NOT NULL DEFAULT '';
