-- Where the secrets of a host are in the OS keyring (issue #5). ref is the
-- random name of a keyring entry, never the secret itself.
-- No ON DELETE CASCADE: deleting a host that still has a reference must fail,
-- or its keyring entry would be left behind with nothing pointing to it.
CREATE TABLE host_secrets (
    host_id TEXT NOT NULL REFERENCES hosts (id),
    kind    TEXT NOT NULL,
    ref     TEXT NOT NULL UNIQUE,
    PRIMARY KEY (host_id, kind)
);
