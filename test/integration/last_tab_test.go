//go:build integration

package integration

import (
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// openAgain opens the tab of the last time and returns the directory of its first prompt.
func (d *commandDesk) openAgain(t *testing.T, user, directory string) string {
	t.Helper()
	before := len(d.observer.Marks())
	id, err := d.tabs.OpenAgain(t.Context(), d.save(t, user), ssh.WindowSize{Columns: 80, Rows: 24}, session.LastTab{Directory: directory})
	check(t, err)
	d.id = id
	marks := d.marksUpToPrompt(t, before)
	return marks[len(marks)-1].Directory
}

func TestATabOfTheLastTimeStartsInItsDirectory(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		home := newCommandDesk(t, server).openAgain(t, user, "")
		for directory, want := range map[string]string{
			"/tmp/last/a b, 'c' \"d\" é":       "/tmp/last/a b, 'c' \"d\" é",
			"/tmp/last/$(touch /tmp/last/ran)": "/tmp/last/$(touch /tmp/last/ran)",
			"/tmp/last/-P":                     "/tmp/last/-P",
			"/tmp/last/gone":                   home,
			"relative/to/what":                 home,
		} {
			if directory == want {
				server.Exec(t.Context(), t, "mkdir", "-p", directory)
			}
			desk := newCommandDesk(t, server)
			if got := desk.openAgain(t, user, directory); got != want {
				t.Errorf("first prompt in %q for %q, want %q", got, directory, want)
			}
			if screen := desk.observer.Output(); strings.Contains(screen, "__pegasus") || strings.Contains(screen, "cd: ") {
				t.Errorf("screen = %q, want nothing of what Pegasus typed", screen)
			}
		}
		if ran := server.Exec(t.Context(), t, "find", "/tmp/last", "-name", "ran"); ran != "" {
			t.Errorf("found %q, want nothing run from the name of a directory", ran)
		}
	})
}
