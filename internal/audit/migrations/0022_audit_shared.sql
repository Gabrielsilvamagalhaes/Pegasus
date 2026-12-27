-- Whether the command was for a tab that the user opened and shared with the agent
-- (issue #22). In the sessions of before this file the agent opened them all.
ALTER TABLE audit_entries ADD COLUMN shared INTEGER NOT NULL DEFAULT 0 CHECK (shared IN (0, 1));
