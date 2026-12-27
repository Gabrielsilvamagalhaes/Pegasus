-- How long a request of the agent waits for the user (issue #15). One row at
-- most: without it, the default of the application counts.
CREATE TABLE approval_settings (
    id              INTEGER PRIMARY KEY CHECK (id = 1),
    timeout_minutes INTEGER NOT NULL CHECK (timeout_minutes BETWEEN 1 AND 60)
);
