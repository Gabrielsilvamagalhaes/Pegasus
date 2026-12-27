-- What an agent may do on the host without asking (issue #14). Hosts saved
-- before these columns existed start with the allowlist too.
ALTER TABLE hosts ADD COLUMN policy_level TEXT NOT NULL DEFAULT 'allowlist'
    CHECK (policy_level IN ('approve_all', 'allowlist', 'automatic'));
-- One entry per line. NULL is the list that ships with the application, so a
-- host whose list nobody edited follows it.
ALTER TABLE hosts ADD COLUMN policy_allowlist TEXT;

-- A root login is never automatic, whichever statement changes the user. The
-- level is lowered for good: it must not come back when the user changes again.
CREATE TRIGGER hosts_root_is_not_automatic AFTER UPDATE OF user ON hosts
WHEN NEW.policy_level = 'automatic' AND lower(trim(NEW.user)) = 'root'
BEGIN
    UPDATE hosts SET policy_level = 'allowlist' WHERE id = NEW.id;
END;
