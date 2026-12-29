-- The commands that the user ran on each saved host, which the terminal suggests
-- again (PR 81). None that may hold a secret gets here: see MayHoldSecret. used_order
-- grows with every use and says which one is the latest.
CREATE TABLE used_commands (
    host_id    TEXT    NOT NULL REFERENCES hosts (id) ON DELETE CASCADE,
    command    TEXT    NOT NULL,
    used_order INTEGER NOT NULL,
    PRIMARY KEY (host_id, command)
);

CREATE INDEX used_commands_by_order ON used_commands (host_id, used_order);
