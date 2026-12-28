-- What the agent types into a running command shares the log with commands (issue
-- #21). The text cannot tell them apart, because the agent chooses it.
ALTER TABLE audit_entries ADD COLUMN is_input INTEGER NOT NULL DEFAULT 0 CHECK (is_input IN (0, 1));
