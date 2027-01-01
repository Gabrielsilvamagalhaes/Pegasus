-- When the user last connected to a host, which orders the cards of the start screen. A
-- host without a line here was not connected to since this table exists. connected_at is in
-- milliseconds since 1970.
CREATE TABLE host_last_connections (
    host_id      TEXT PRIMARY KEY REFERENCES hosts (id) ON DELETE CASCADE,
    connected_at INTEGER NOT NULL
);

-- It was a connection to one server.
CREATE TRIGGER hosts_other_server_forgets_last_connection AFTER UPDATE OF address, port ON hosts
WHEN NEW.address IS NOT OLD.address OR NEW.port IS NOT OLD.port
BEGIN
    DELETE FROM host_last_connections WHERE host_id = NEW.id;
END;
