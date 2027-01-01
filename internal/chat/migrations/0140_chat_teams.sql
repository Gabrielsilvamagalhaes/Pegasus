-- Which chats worked together, as agents of one window, so that they come back together.
-- A chat can be in more than one team: the user can go on with one agent in a new chat
-- while the others stay in theirs.
CREATE TABLE chat_teams (id INTEGER PRIMARY KEY AUTOINCREMENT);

CREATE TABLE chat_team_members (
    team_id        INTEGER NOT NULL REFERENCES chat_teams (id) ON DELETE CASCADE,
    chat_id        TEXT    NOT NULL REFERENCES chats (id) ON DELETE CASCADE,
    number         INTEGER NOT NULL,
    opened_by      INTEGER NOT NULL DEFAULT 0,
    has_own_engine INTEGER NOT NULL DEFAULT 0 CHECK (has_own_engine IN (0, 1)),
    engine_model   TEXT    NOT NULL DEFAULT '',
    engine_effort  TEXT    NOT NULL DEFAULT '',
    PRIMARY KEY (team_id, chat_id),
    UNIQUE (team_id, number)
);

CREATE INDEX chat_team_members_by_chat ON chat_team_members (chat_id);

-- The team a chat comes back with: the last one that still has another chat.
CREATE VIEW chat_last_teams AS
SELECT m.chat_id, MAX(m.team_id) AS team_id
FROM chat_team_members m
WHERE (SELECT COUNT(*) FROM chat_team_members o WHERE o.team_id = m.team_id) > 1
GROUP BY m.chat_id;

-- Chats of before are found by what they wrote: the same text as sent by one and as
-- received by the other, each with the number of the other. An agent that was asked by
-- an agent that was asked itself is not found with the first one.
CREATE TEMP TABLE found_letters AS
SELECT sent.chat_id AS asker, CAST(MAX(got.tool) AS INTEGER) AS asker_number, got.chat_id AS asked,
       CAST(sent.tool AS INTEGER) AS asked_number, MAX(chats.updated_at) AS updated_at
FROM chat_items sent
JOIN chat_items got ON got.kind = 'from_agent' AND got.body = sent.body AND got.chat_id <> sent.chat_id
JOIN chats ON chats.id = got.chat_id
WHERE sent.kind IN ('to_agent', 'opened_agent') AND sent.state = 'done'
  AND CAST(sent.tool AS INTEGER) BETWEEN 1 AND 4 AND CAST(got.tool AS INTEGER) BETWEEN 1 AND 4
  AND sent.tool <> got.tool
GROUP BY sent.chat_id, got.chat_id, sent.tool;

-- The larger team comes later, so it is the one a chat comes back with.
CREATE TEMP TABLE found_teams AS
SELECT ROW_NUMBER() OVER (ORDER BY COUNT(DISTINCT asked_number), asker) AS id, asker, MAX(asker_number) AS number
FROM found_letters GROUP BY asker;

INSERT INTO chat_teams (id) SELECT id FROM found_teams;
INSERT INTO chat_team_members (team_id, chat_id, number) SELECT id, asker, number FROM found_teams;
INSERT OR IGNORE INTO chat_team_members (team_id, chat_id, number)
SELECT t.id, l.asked, l.asked_number FROM found_letters l JOIN found_teams t ON t.asker = l.asker
ORDER BY l.updated_at DESC;

DROP TABLE found_letters;
DROP TABLE found_teams;
