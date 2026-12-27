-- The sudo password of a host was saved for one account on one server (issue #18).
-- Whichever statement changes the address, the port or the user, nothing finds it
-- as the sudo password anymore, also if the keyring cannot delete it right then.
-- The reference stays under a kind of its own until the keyring entry is gone,
-- because without it nobody could delete that.
CREATE TRIGGER hosts_other_login_loses_sudo_password AFTER UPDATE OF address, port, user ON hosts
WHEN NEW.address IS NOT OLD.address OR NEW.port IS NOT OLD.port OR NEW.user IS NOT OLD.user
BEGIN
    UPDATE host_secrets SET kind = 'outdated:' || ref WHERE host_id = NEW.id AND kind = 'sudo';
END;
