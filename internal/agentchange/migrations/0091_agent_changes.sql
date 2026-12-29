-- What agents changed in files, to compare and undo it (issue #91). The two contents are
-- encrypted with a key that is only in the keyring of the system. There is no reference
-- to hosts: a change outlives its host, so it keeps the name the host had.
CREATE TABLE agent_changes (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    changed_at     INTEGER NOT NULL,
    undone_at      INTEGER,
    tool           TEXT NOT NULL,
    approval       TEXT NOT NULL,
    host_id        TEXT NOT NULL,
    host_name      TEXT NOT NULL,
    address        TEXT NOT NULL,
    port           INTEGER NOT NULL,
    login_user     TEXT NOT NULL,
    path           TEXT NOT NULL,
    missing        TEXT NOT NULL,
    lines_known    INTEGER NOT NULL CHECK (lines_known IN (0, 1)),
    lines_added    INTEGER NOT NULL,
    lines_removed  INTEGER NOT NULL,
    before_exists  INTEGER NOT NULL CHECK (before_exists IN (0, 1)),
    before_size    INTEGER NOT NULL,
    before_version TEXT NOT NULL,
    before_mode    INTEGER NOT NULL,
    before_sealed  BLOB,
    after_size     INTEGER NOT NULL,
    after_version  TEXT NOT NULL,
    after_mode     INTEGER NOT NULL,
    after_sealed   BLOB
);

CREATE INDEX agent_changes_by_time ON agent_changes (changed_at);
