package approval

// Notifier shows the user a system notification, for when they look elsewhere.
// It returns at once and a failure is only logged: the request is on screen
// either way. Neither text may name an address, a login user, a command or a
// secret, because notifications stay on the lock screen and in the history of
// the desktop. *app.DesktopNotifier implements it.
//
//	notifier.Notify("Pegasus", "The agent is waiting for your approval")
type Notifier interface {
	Notify(title, body string)
}
