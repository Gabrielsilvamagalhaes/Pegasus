-- What the user attached to a message, as JSON: the ID, name, kind and size of each
-- file. The files themselves are not kept.
ALTER TABLE chat_items ADD COLUMN attachments TEXT NOT NULL DEFAULT '[]';
