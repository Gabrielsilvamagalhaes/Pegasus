-- Queries of agents on a database: command is then the SQL, never the rows, and
-- database_name the name that the connection had.
ALTER TABLE audit_entries ADD COLUMN is_query INTEGER NOT NULL DEFAULT 0 CHECK (is_query IN (0, 1));
ALTER TABLE audit_entries ADD COLUMN database_name TEXT NOT NULL DEFAULT '';
