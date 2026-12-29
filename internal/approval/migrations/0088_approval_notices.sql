-- Whether the desktop tells of a request that waits. One row at most: without
-- it, the default of the application counts, which is yes.
CREATE TABLE approval_notice_settings (
    id         INTEGER PRIMARY KEY CHECK (id = 1),
    is_enabled INTEGER NOT NULL CHECK (is_enabled IN (0, 1))
);
