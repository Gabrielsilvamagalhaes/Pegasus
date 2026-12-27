package approval

// AttachKind is a tab of the user that an agent asks to share. Its text is the name
// of the host, and its session is the tab the question is shown in. Which tab is
// shared is up to the user, see session.TabOffer. It is asked about every time.
const AttachKind Kind = "attach"

// needsAgentTerminal tells whether a request is about a terminal the agent already
// has, so that there is nothing to ask once the user controls it. The user always
// controls the one an agent asks for.
func (k Kind) needsAgentTerminal() bool { return k != AttachKind }
