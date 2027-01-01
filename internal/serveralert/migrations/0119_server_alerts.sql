-- The limits above which a server has an alert. The row with an empty server counts for
-- every server without one of its own. Without it, the default of the application counts.
CREATE TABLE server_alert_limits (
    server          TEXT PRIMARY KEY,
    cpu_on          INTEGER NOT NULL CHECK (cpu_on IN (0, 1)),
    cpu_percent     INTEGER NOT NULL CHECK (cpu_percent BETWEEN 1 AND 99),
    memory_on       INTEGER NOT NULL CHECK (memory_on IN (0, 1)),
    memory_percent  INTEGER NOT NULL CHECK (memory_percent BETWEEN 1 AND 99),
    storage_on      INTEGER NOT NULL CHECK (storage_on IN (0, 1)),
    storage_percent INTEGER NOT NULL CHECK (storage_percent BETWEEN 1 AND 99)
);

-- Whether the desktop tells of an alert. One row at most: without it, it does.
CREATE TABLE server_alert_settings (
    id       INTEGER PRIMARY KEY CHECK (id = 1),
    notifies INTEGER NOT NULL CHECK (notifies IN (0, 1))
);
