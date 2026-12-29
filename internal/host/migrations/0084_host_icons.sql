-- The icon of a host in the lists (pull request #84). A host without a line here has the
-- automatic one, and system is what its server said it runs, empty until then.
CREATE TABLE host_icons (
    host_id TEXT PRIMARY KEY REFERENCES hosts (id) ON DELETE CASCADE,
    kind    TEXT NOT NULL DEFAULT 'automatic' CHECK (kind IN ('automatic', 'system', 'symbol', 'image')),
    name    TEXT NOT NULL DEFAULT '',
    tint    TEXT NOT NULL DEFAULT '',
    image   TEXT NOT NULL DEFAULT '',
    system  TEXT NOT NULL DEFAULT ''
);

-- What the server runs was said by one server.
CREATE TRIGGER hosts_other_server_forgets_system AFTER UPDATE OF address, port ON hosts
WHEN NEW.address IS NOT OLD.address OR NEW.port IS NOT OLD.port
BEGIN
    UPDATE host_icons SET system = '' WHERE host_id = NEW.id;
END;
