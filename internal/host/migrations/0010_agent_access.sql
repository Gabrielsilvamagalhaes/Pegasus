-- The "allow agent" switch (issue #10). Off unless the user turns it on, also
-- for the hosts saved before this column existed.
ALTER TABLE hosts ADD COLUMN agent_allowed INTEGER NOT NULL DEFAULT 0 CHECK (agent_allowed IN (0, 1));
