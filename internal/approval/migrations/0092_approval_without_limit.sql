-- Whether a request waits until the user answers it, however long that takes. The
-- minutes then stand for nothing.
ALTER TABLE approval_settings ADD COLUMN is_unlimited INTEGER NOT NULL DEFAULT 0
    CHECK (is_unlimited IN (0, 1));
