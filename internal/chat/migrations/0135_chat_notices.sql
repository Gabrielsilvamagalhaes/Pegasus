-- Whether the desktop tells that an agent of the chat finished. One row at most: without
-- it, it does.
CREATE TABLE chat_notice_settings (
    id       INTEGER PRIMARY KEY CHECK (id = 1),
    notifies INTEGER NOT NULL CHECK (notifies IN (0, 1))
);
