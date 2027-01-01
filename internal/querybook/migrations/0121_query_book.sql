-- The queries of the MySQL client that the user saved, and those that ran. Deleting a
-- connection takes both with it, except for the saved queries of all connections.

-- connection_id is null for a query of all connections, which runs in the database in use.
CREATE TABLE saved_queries (
    id            TEXT PRIMARY KEY,
    connection_id TEXT REFERENCES database_connections (id) ON DELETE CASCADE,
    name          TEXT NOT NULL,
    database      TEXT NOT NULL,
    text          TEXT NOT NULL
);

-- outcome says what amount is of: rows that were read, or rows that were changed.
CREATE TABLE ran_queries (
    id            INTEGER PRIMARY KEY,
    connection_id TEXT NOT NULL REFERENCES database_connections (id) ON DELETE CASCADE,
    database      TEXT NOT NULL,
    text          TEXT NOT NULL,
    ran_at        INTEGER NOT NULL,
    times         INTEGER NOT NULL,
    outcome       TEXT NOT NULL CHECK (outcome IN ('read', 'changed', 'failed', 'stopped')),
    amount        INTEGER NOT NULL,
    has_more      INTEGER NOT NULL CHECK (has_more IN (0, 1)),
    milliseconds  INTEGER NOT NULL,
    message       TEXT NOT NULL,
    UNIQUE (connection_id, database, text)
);
