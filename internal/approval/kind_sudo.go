package approval

// SudoKind is a command that can run as another user, on a host whose login is not
// root. Its text is the exact command. No answer to it is kept (issue #18).
const SudoKind Kind = "sudo"

// SudoNotAlone is why the user types the sudo password themselves, also when one is
// saved: the line has more in it than one plain sudo (issue #21).
const SudoNotAlone Reason = "sudo_not_alone"

// SudoNotAloneTicketLeft is SudoNotAlone while SudoTicketLeft holds too: the user has to
// know both (issues #21 and #22).
const SudoNotAloneTicketLeft Reason = "sudo_not_alone_ticket_left"
