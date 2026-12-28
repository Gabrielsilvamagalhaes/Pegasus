-- An input can end after its first key (issue #21). SQLite changes no CHECK, so the
-- column is made anew with one more outcome. The rest of the table stays as it is,
-- whichever of the later files ran before this one.
ALTER TABLE audit_entries RENAME COLUMN outcome TO old_outcome;
ALTER TABLE audit_entries ADD COLUMN outcome TEXT NOT NULL DEFAULT 'pending'
    CHECK (outcome IN ('pending', 'running', 'completed', 'not_run', 'unknown', 'first_key_typed'));
UPDATE audit_entries SET outcome = old_outcome;
ALTER TABLE audit_entries DROP COLUMN old_outcome;
