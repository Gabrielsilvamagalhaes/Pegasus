-- What the user added to the allowlist was allowed for one account on one server
-- (issue #15). Whichever statement changes the address, the port or the user, it
-- is gone, for good: it must not come back with the old login either. The names
-- of the default list only read whoever runs them, so those that are on the list
-- stay. This repeats DefaultAllowlist of package policy, and a test compares
-- them. A list that cannot be split, which something else wrote, is emptied. It
-- never becomes NULL, which stands for the whole default list.
CREATE TRIGGER hosts_other_login_loses_allowed_lines AFTER UPDATE OF address, port, user ON hosts
WHEN NEW.policy_allowlist IS NOT NULL AND (
    NEW.address IS NOT OLD.address OR NEW.port IS NOT OLD.port OR NEW.user IS NOT OLD.user
)
BEGIN
    UPDATE hosts SET policy_allowlist = coalesce((
        SELECT group_concat(value, char(10) ORDER BY key)
        FROM json_each(CASE
            WHEN json_valid('["' || replace(NEW.policy_allowlist, char(10), '","') || '"]')
            THEN '["' || replace(NEW.policy_allowlist, char(10), '","') || '"]'
            ELSE '[]'
        END)
        WHERE value IN (
            'date', 'df', 'du', 'free', 'grep', 'head', 'hostname', 'id', 'ls', 'pwd', 'sort',
            'ss', 'systemctl', 'tail', 'uname', 'uniq', 'uptime', 'wc', 'whoami'
        )
    ), '') WHERE id = NEW.id;
END;
