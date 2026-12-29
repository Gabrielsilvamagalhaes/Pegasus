-- The chats with the agent. The ID is also the session ID of Claude Code, which
-- keeps its own copy of what was said and needs it to go on.
CREATE TABLE chats (
    id         TEXT PRIMARY KEY,
    title      TEXT NOT NULL,
    updated_at INTEGER NOT NULL
);

CREATE INDEX chats_by_time ON chats (updated_at DESC);

CREATE TABLE chat_items (
    chat_id    TEXT    NOT NULL REFERENCES chats (id) ON DELETE CASCADE,
    position   INTEGER NOT NULL,
    kind       TEXT    NOT NULL,
    state      TEXT    NOT NULL,
    body       TEXT    NOT NULL,
    tool       TEXT    NOT NULL,
    session_id TEXT    NOT NULL,
    exit_code  INTEGER,
    PRIMARY KEY (chat_id, position)
);
