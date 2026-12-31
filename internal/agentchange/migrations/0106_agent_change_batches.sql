-- The files that one copy of a folder changed belong together, so that they can be undone
-- together (issue #36). Both are empty for a file that was copied or edited on its own.
ALTER TABLE agent_changes ADD COLUMN batch TEXT NOT NULL DEFAULT '';
ALTER TABLE agent_changes ADD COLUMN batch_folder TEXT NOT NULL DEFAULT '';
CREATE INDEX agent_changes_by_batch ON agent_changes (batch);
