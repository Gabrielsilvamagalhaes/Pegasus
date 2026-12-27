-- File transfers share the log with commands (issue #24). Startup has to tell
-- them apart: an entry without a result is a transfer that never started, while
-- a command may have run. The text cannot tell, because the agent chooses it.
ALTER TABLE audit_entries ADD COLUMN is_transfer INTEGER NOT NULL DEFAULT 0 CHECK (is_transfer IN (0, 1));
