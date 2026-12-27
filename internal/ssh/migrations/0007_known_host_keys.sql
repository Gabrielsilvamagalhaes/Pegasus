-- Host keys the user confirmed (issue #7), one per address and port. The
-- fingerprint and the key type are read from the key, so they cannot disagree
-- with it. Nothing here is a secret.
CREATE TABLE known_host_keys (
    address    TEXT NOT NULL,
    port       INTEGER NOT NULL CHECK (port BETWEEN 1 AND 65535),
    public_key BLOB NOT NULL,
    PRIMARY KEY (address, port)
);
