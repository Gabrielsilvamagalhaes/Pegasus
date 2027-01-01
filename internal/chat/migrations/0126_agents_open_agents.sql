-- Whether an agent of the chat can open others. It can until the user turns it off, and
-- only once they turned on several agents.
ALTER TABLE chat_agent_settings ADD COLUMN can_open INTEGER NOT NULL DEFAULT 1 CHECK (can_open IN (0, 1));

-- The model and the effort that an agent was opened with. Empty for those of the user, and
-- for every other item.
ALTER TABLE chat_items ADD COLUMN engine_model TEXT NOT NULL DEFAULT '';
ALTER TABLE chat_items ADD COLUMN engine_effort TEXT NOT NULL DEFAULT '';
