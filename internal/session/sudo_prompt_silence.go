package session

// A sudo that asks prints nothing more, as any silent command. What follows keeps
// the watch of command_watch.go from ending the call that the user approved while
// Pegasus still looks for the password, and from notifying them twice of one
// prompt. All of it runs under the mutex.

// isLookingIntoSudo holds from the prompt of an approved command until its password
// was typed or left to the user. The keyring may ask them to unlock it, and only a
// call that still waits gets the password.
func (t *commandTerminal) isLookingIntoSudo() bool {
	return t.isSudoAsking() && t.sudo.isApproved && (t.sudo.isOpen || t.sudo.isAnswering)
}

// isToldOfSudo holds while sudo waits for the user and they were notified of that,
// see sudoNews. Of a sudo that nobody approved they were not.
func (t *commandTerminal) isToldOfSudo() bool {
	return t.isSudoAsking() && t.sudo.state != SudoNotAsking && t.sudo.state != SudoNotApproved
}

// restartSilence is for a password that is on its way to sudo, which shows nothing
// of it before the end of the line.
func (t *commandTerminal) restartSilence() {
	t.noteCommandOutput()
	t.wake()
}
