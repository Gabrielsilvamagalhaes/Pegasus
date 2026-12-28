-- Whether Pegasus asks GitHub for a new version by itself. One row at most:
-- without it, the default of the application counts, which is yes.
CREATE TABLE update_settings (
    id               INTEGER PRIMARY KEY CHECK (id = 1),
    automatic_checks INTEGER NOT NULL CHECK (automatic_checks IN (0, 1))
);
