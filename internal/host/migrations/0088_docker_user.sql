-- Who Docker runs as on a host, through sudo, in place of the user that logs in (pull
-- request #88). An empty name, or no line, is the user that logs in.
CREATE TABLE host_docker_users (
    host_id TEXT PRIMARY KEY REFERENCES hosts (id) ON DELETE CASCADE,
    name    TEXT NOT NULL
);

-- It was chosen for one account on one server, as the sudo password was
-- (0018_sudo_of_a_login.sql).
CREATE TRIGGER hosts_other_login_loses_docker_user AFTER UPDATE OF address, port, user ON hosts
WHEN NEW.address IS NOT OLD.address OR NEW.port IS NOT OLD.port OR NEW.user IS NOT OLD.user
BEGIN
    DELETE FROM host_docker_users WHERE host_id = NEW.id;
END;
