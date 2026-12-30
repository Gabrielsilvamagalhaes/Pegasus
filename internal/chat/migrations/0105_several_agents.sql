-- Whether the chat can have several agents, which is an experiment. One row at most:
-- without it the chat has one.
CREATE TABLE chat_agent_settings (
    id         INTEGER PRIMARY KEY CHECK (id = 1),
    is_several INTEGER NOT NULL CHECK (is_several IN (0, 1))
);
