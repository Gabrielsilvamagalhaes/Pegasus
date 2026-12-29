-- The commands that the user added to the suggestions of a host, or took over from the
-- ones that ran. added_order grows with each and says which one is the latest. It is
-- NULL for a command that only ran, which "Forget commands you ran" removes.
ALTER TABLE used_commands ADD COLUMN added_order INTEGER;
