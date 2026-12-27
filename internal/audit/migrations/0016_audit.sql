-- What the agent did on the servers (issue #16). No column holds the output of
-- a command. There is no reference to hosts: an entry outlives its host, so it
-- keeps the name the host had. command holds the exact bytes the agent sent.
CREATE TABLE audit_entries (
    seq           INTEGER PRIMARY KEY AUTOINCREMENT,
    recorded_at   INTEGER NOT NULL,
    client_id     TEXT NOT NULL,
    session_id    TEXT NOT NULL,
    host_id       TEXT NOT NULL,
    host_name     TEXT NOT NULL,
    command       BLOB NOT NULL,
    cut           INTEGER NOT NULL CHECK (cut IN (0, 1)),
    invalid_input INTEGER NOT NULL CHECK (invalid_input IN (0, 1)),
    decision      TEXT NOT NULL,
    outcome       TEXT NOT NULL CHECK (outcome IN ('pending', 'running', 'completed', 'not_run', 'unknown')),
    exit_code     INTEGER
);

CREATE INDEX audit_entries_by_time ON audit_entries (recorded_at);
CREATE INDEX audit_entries_by_host ON audit_entries (host_id, recorded_at);
