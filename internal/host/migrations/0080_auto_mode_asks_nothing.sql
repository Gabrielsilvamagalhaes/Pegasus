-- Auto mode does not ask about anything anymore, for any login (PR 80). Whoever chose the
-- level before was still asked about sudo, inputs and file transfers, so they choose again.
UPDATE hosts SET policy_level = 'allowlist' WHERE policy_level = 'automatic';

-- It was chosen for one account on one server, as the lines of the allowlist were
-- (0015_lines_of_a_login.sql): it must not go on as root, or on another server.
DROP TRIGGER hosts_odd_login_is_not_automatic;
CREATE TRIGGER hosts_other_login_leaves_auto_mode AFTER UPDATE OF address, port, user ON hosts
WHEN NEW.policy_level = 'automatic' AND (
    NEW.address IS NOT OLD.address OR NEW.port IS NOT OLD.port OR NEW.user IS NOT OLD.user
)
BEGIN
    UPDATE hosts SET policy_level = 'allowlist' WHERE id = NEW.id;
END;
