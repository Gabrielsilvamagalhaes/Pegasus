-- The version that ran last, to tell once what is new in a later one. One row at most.
CREATE TABLE seen_version (
    id      INTEGER PRIMARY KEY CHECK (id = 1),
    version TEXT NOT NULL
);

-- Versions up to 0.10.0 did not save theirs, and a first installation has nothing new to
-- tell. Their databases have a migration that sorts after this one, and a new one does not
-- have it yet: migrations run in the order of their names.
INSERT INTO seen_version (id, version)
SELECT 1, '' WHERE EXISTS (SELECT 1 FROM schema_migrations WHERE name > '0077_seen_version.sql');
