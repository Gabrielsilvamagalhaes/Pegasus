package approval

// CommandKind is a command to run in a session. Its text is the exact command.
const CommandKind Kind = "command"

// HiddenCommand is why the user is asked on a host that lets the agent run commands
// alone: the line can build a command that Pegasus does not see, such as sudo
// (issue #18).
const HiddenCommand Reason = "hidden_command"

// SudoTicketLeft is why the user is asked about every command of a session, whatever
// the policy of the host: sudo may run something there without the password, since
// Pegasus could not have it forget the last one (issue #22).
const SudoTicketLeft Reason = "sudo_ticket_left"
