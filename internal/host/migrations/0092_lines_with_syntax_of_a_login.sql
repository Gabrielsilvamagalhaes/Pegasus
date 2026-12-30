-- An allowlist entry can have quotes and backslashes by now, and the trigger of
-- 0015_lines_of_a_login.sql took such a list for one that cannot be split and emptied
-- it. This one drops the lines of the old login as before and keeps the names of the
-- default list beside them. No entry has a control character, so char(31) is free to
-- stand for the line ends while json_quote escapes the rest.
DROP TRIGGER hosts_other_login_loses_allowed_lines;
CREATE TRIGGER hosts_other_login_loses_allowed_lines AFTER UPDATE OF address, port, user ON hosts
WHEN NEW.policy_allowlist IS NOT NULL AND (
    NEW.address IS NOT OLD.address OR NEW.port IS NOT OLD.port OR NEW.user IS NOT OLD.user
)
BEGIN
    UPDATE hosts SET policy_allowlist = coalesce((
        WITH split(entries) AS (
            SELECT '[' || replace(
                json_quote(replace(NEW.policy_allowlist, char(10), char(31))), '\u001f', '","'
            ) || ']'
        )
        SELECT group_concat(value, char(10) ORDER BY key)
        FROM json_each((SELECT CASE WHEN json_valid(entries) THEN entries ELSE '[]' END FROM split))
        WHERE value IN (
            'date', 'df', 'du', 'free', 'grep', 'head', 'hostname', 'id', 'ls', 'pwd', 'sort',
            'ss', 'systemctl', 'tail', 'uname', 'uniq', 'uptime', 'wc', 'whoami'
        )
    ), '') WHERE id = NEW.id;
END;
