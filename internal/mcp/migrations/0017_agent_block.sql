-- One row at most: whether the user blocked the agent (issue #17).
CREATE TABLE agent_block (
    id      INTEGER PRIMARY KEY CHECK (id = 1),
    blocked INTEGER NOT NULL CHECK (blocked IN (0, 1))
);
