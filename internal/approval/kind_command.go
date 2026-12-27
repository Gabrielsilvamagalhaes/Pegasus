package approval

// CommandKind is a command to run in a session. Its text is the exact command.
const CommandKind Kind = "command"

// HiddenCommand is why the user is asked on a host that lets the agent run commands
// alone: the line can build a command that Pegasus does not see, such as sudo
// (issue #18).
const HiddenCommand Reason = "hidden_command"
