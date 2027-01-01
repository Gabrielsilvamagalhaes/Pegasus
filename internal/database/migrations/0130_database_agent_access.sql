-- Whether agents can use a connection, which the user turns on for each one, and whether
-- they read from a direct one without a question. One through a server follows the auto
-- mode of that server.
ALTER TABLE database_connections ADD COLUMN agent_allowed INTEGER NOT NULL DEFAULT 0 CHECK (agent_allowed IN (0, 1));
ALTER TABLE database_connections ADD COLUMN agent_reads_freely INTEGER NOT NULL DEFAULT 0
    CHECK (agent_reads_freely IN (0, 1));
