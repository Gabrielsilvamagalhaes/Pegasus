-- Saved connections to databases, for the MySQL client. password_ref is the random name
-- of a keyring entry, never the password itself.
-- A connection outlives its server: host_id is then empty, and the user chooses another
-- one. Deleting it with the host would leave the keyring entry behind.
CREATE TABLE database_connections (
    id           TEXT PRIMARY KEY,
    name         TEXT NOT NULL,
    engine       TEXT NOT NULL CHECK (engine IN ('mysql')),
    reach        TEXT NOT NULL CHECK (reach IN ('server', 'direct')),
    host_id      TEXT REFERENCES hosts (id) ON DELETE SET NULL,
    address      TEXT NOT NULL,
    port         INTEGER NOT NULL CHECK (port BETWEEN 1 AND 65535),
    encryption   TEXT NOT NULL CHECK (encryption IN ('verified', 'own_certificate', 'none')),
    certificate  TEXT NOT NULL,
    login        TEXT NOT NULL,
    database     TEXT NOT NULL,
    read_only    INTEGER NOT NULL CHECK (read_only IN (0, 1)),
    password_ref TEXT UNIQUE
);
