-- The agents that were open last, as JSON, and whether they come back when Pegasus
-- starts. One row at most: without it they would, and there were none.
CREATE TABLE chat_open_agents (
    id           INTEGER PRIMARY KEY CHECK (id = 1),
    is_reopening INTEGER NOT NULL DEFAULT 1 CHECK (is_reopening IN (0, 1)),
    agents       TEXT    NOT NULL DEFAULT '[]'
);
