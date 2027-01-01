package session

import "context"

// Exec runs a command of Pegasus on the server of the session, beside its shell and out
// of the sight of the user, and returns its standard output as ssh.Executor does. It is
// for questions about the server and for what the user asked for with a button, never
// for a command of the agent.
//
//	output, err := tunnel.Exec(ctx, "uname -s")
func (t Tunnel) Exec(ctx context.Context, command string) (string, error) {
	return t.connection.Exec(ctx, command)
}

// ExecInput is Exec for a command that reads input, such as the password that sudo asks
// for. The input shows in no list of processes, as the command does.
//
//	output, err := tunnel.ExecInput(ctx, "sudo -S -p '' true", password+"\n")
func (t Tunnel) ExecInput(ctx context.Context, command, input string) (string, error) {
	return t.connection.ExecInput(ctx, command, input)
}
