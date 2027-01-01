-- The database an agent looked at, and how many rows its query returned. The rows are
-- never kept.
ALTER TABLE chat_items ADD COLUMN connection_id TEXT NOT NULL DEFAULT '';
ALTER TABLE chat_items ADD COLUMN database_name TEXT NOT NULL DEFAULT '';
ALTER TABLE chat_items ADD COLUMN row_count INTEGER;
