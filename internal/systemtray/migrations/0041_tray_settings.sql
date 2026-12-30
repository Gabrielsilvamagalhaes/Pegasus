-- What closing the window does. One row at most: without it, the default of the
-- application counts, which is to keep running, with the user not told of it yet.
CREATE TABLE tray_settings (
    id            INTEGER PRIMARY KEY CHECK (id = 1),
    keeps_running INTEGER NOT NULL DEFAULT 1 CHECK (keeps_running IN (0, 1)),
    is_told       INTEGER NOT NULL DEFAULT 0 CHECK (is_told IN (0, 1))
);
