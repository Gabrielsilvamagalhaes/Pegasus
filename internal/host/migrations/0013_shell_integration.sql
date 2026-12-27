-- Whether sessions on the host get shell integration, which commands of the
-- agent need (issue #13). On unless the user turns it off, also for the hosts
-- saved before this column existed.
ALTER TABLE hosts ADD COLUMN shell_integration INTEGER NOT NULL DEFAULT 1 CHECK (shell_integration IN (0, 1));
