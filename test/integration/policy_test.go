//go:build integration

package integration

import (
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
)

// policedDesk opens a session on a host whose policy nobody changed, for a user
// who denies every request.
func policedDesk(t *testing.T, server *Server, user string) (*commandDesk, host.ID) {
	t.Helper()
	desk := newCommandDesk(t, server)
	desk.verdict = approval.Denied
	id := desk.save(t, user)
	desk.open(t, id)
	return desk, id
}

func (d *commandDesk) choose(t *testing.T, id host.ID, level policy.Level, entries ...policy.Entry) {
	t.Helper()
	check(t, d.hosts.SetAgentPolicy(t.Context(), id, policy.Policy{Level: level, Allowlist: entries}))
}

// expectAsked checks that the user is asked about the command, and denies it. A
// denial pauses the session, so it is the last command of a desk.
func (d *commandDesk) expectAsked(t *testing.T, command string) {
	t.Helper()
	if output := d.run(t, command); output.Status != mcp.StatusDenied {
		t.Errorf("run_command(%q) = %+v, want it denied", command, output)
	}
	if !slices.Equal(d.approved, []string{command}) {
		t.Errorf("the user was asked about %q, want only %q", d.approved, command)
	}
}

func TestPolicyAllowlistRunsWhatOnlyReadsAndAsksAboutTheRest(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk, _ := policedDesk(t, server, user)
		desk.expectRun(t, "whoami", user, 0)
		desk.expectRun(t, "ls -d '/etc' /home", "/etc  /home", 0)
		desk.expectRun(t, `ls -d /etc /home | grep -v 'etc' | wc -l`, "1", 0)
		if len(desk.approved) != 0 {
			t.Errorf("the user was asked about %q, want nothing", desk.approved)
		}
		desk.expectAsked(t, "ls -d /etc > stolen")
		if files := server.Exec(t.Context(), t, "ls", "/home/"+user); strings.Contains(files, "stolen") {
			t.Errorf("files on the server = %q, want nothing written", files)
		}
	})
}

func TestPolicyChangeCountsFromTheNextCommand(t *testing.T) {
	server := Start(t.Context(), t)
	desk, id := policedDesk(t, server, PasswordUser)
	desk.choose(t, id, policy.Automatic)
	desk.expectRun(t, "touch automatic; ls $HOME", "automatic", 0)
	desk.choose(t, id, policy.Allowlist, "cat /etc/hostname")
	desk.expectRun(t, "cat /etc/hostname", server.Exec(t.Context(), t, "cat", "/etc/hostname"), 0)
	if len(desk.approved) != 0 {
		t.Errorf("the user was asked about %q, want nothing", desk.approved)
	}
	desk.choose(t, id, policy.ApproveAll, "ls")
	desk.expectAsked(t, "ls")
}

// The shell stays the one of the old user, whatever the host says by now.
func TestPolicyOfAnEditedHostIsNotForItsOpenSession(t *testing.T) {
	server := Start(t.Context(), t)
	desk, id := policedDesk(t, server, SudoUser)
	_, err := desk.hosts.Update(t.Context(), id, host.Details{
		Name: "web-1", Address: server.Endpoint.Address, Port: server.Endpoint.Port, User: PasswordUser,
	})
	check(t, err)
	desk.choose(t, id, policy.Automatic)
	desk.expectAsked(t, "whoami")
}
