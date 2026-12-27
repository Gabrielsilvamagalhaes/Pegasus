-- Local port forwards of the saved hosts (issue #25).
CREATE TABLE forwards (
    id          TEXT PRIMARY KEY,
    host_id     TEXT NOT NULL REFERENCES hosts (id) ON DELETE CASCADE,
    label       TEXT NOT NULL,
    local_port  INTEGER NOT NULL CHECK (local_port BETWEEN 1 AND 65535),
    remote_host TEXT NOT NULL,
    remote_port INTEGER NOT NULL CHECK (remote_port BETWEEN 1 AND 65535)
);

CREATE INDEX forwards_by_host ON forwards (host_id);
