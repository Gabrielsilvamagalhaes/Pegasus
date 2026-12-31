package agentchange

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/linediff"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault/vaulttest"
)

const (
	target    = "/etc/nginx/nginx.conf"
	sessionID = session.ID("s1")
)

// FakeServer is one server in memory. BeforeWrite, when set, runs once between a look and
// a write.
type FakeServer struct {
	content     map[string]string
	modes       map[string]fs.FileMode
	writeErr    error
	beforeWrite func()
	// mutex is for the undo of a batch, which does several files at once.
	mutex sync.Mutex
}

func (f *FakeServer) Look(_ context.Context, _ session.ID, path string) (files.Sight, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.look(path), nil
}

func (f *FakeServer) look(path string) files.Sight {
	content, exists := f.content[path]
	if !exists {
		return files.Sight{Version: files.NoFile}
	}
	return files.Sight{
		Exists: true, Version: files.VersionOf([]byte(content)), Size: int64(len(content)), Content: []byte(content),
	}
}

func (f *FakeServer) arrive(path string, expected files.Version) error {
	if f.beforeWrite != nil {
		f.beforeWrite()
		f.beforeWrite = nil
	}
	if f.writeErr != nil {
		return f.writeErr
	}
	if now := f.look(path); now.Version != expected {
		return files.ErrChanged
	}
	return nil
}

func (f *FakeServer) Save(_ context.Context, _ session.ID, path, text string, expected files.Version) (files.Version, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if err := f.arrive(path, expected); err != nil {
		return "", err
	}
	f.content[path] = text
	return files.VersionOf([]byte(text)), nil
}

func (f *FakeServer) Recreate(_ context.Context, _ session.ID, path string, content []byte, mode fs.FileMode) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if err := f.arrive(path, files.NoFile); err != nil {
		return files.ErrExists
	}
	f.content[path], f.modes[path] = string(content), mode
	return nil
}

func (f *FakeServer) Remove(_ context.Context, _ session.ID, path string, expected files.Version) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if err := f.arrive(path, expected); err != nil {
		return err
	}
	delete(f.content, path)
	return nil
}

// FakeClock stands still until it is moved.
type FakeClock struct{ now time.Time }

func (f *FakeClock) Now() time.Time { return f.now }

// desk is a history with everything around it.
type desk struct {
	*History
	server  *FakeServer
	secrets *vaulttest.FakeSecretStore
	clock   *FakeClock
	path    string
}

func newDesk(t *testing.T) *desk {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pegasus.db")
	database := sqlitedb.New(path, Migrations())
	t.Cleanup(func() { _ = database.Close() })
	made := &desk{
		server:  &FakeServer{content: map[string]string{}, modes: map[string]fs.FileMode{}},
		secrets: vaulttest.NewFakeSecretStore(), clock: &FakeClock{now: time.UnixMilli(1_800_000_000_000)}, path: path,
	}
	made.History = NewHistory(database, made.secrets, made.server).WithClock(made.clock)
	return made
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// agentWrites has an agent replace the file, or create it when there is none.
func (d *desk) agentWrites(t *testing.T, text string) ID {
	t.Helper()
	before := NoFile()
	if content, exists := d.server.content[target]; exists {
		before = VersionOf([]byte(content), 0o600)
	}
	id, err := d.Begin(t.Context(), Attempt{
		Tool: Edited, Approval: ByUser, HostName: "web-1", Path: target,
		Login:  Login{HostID: "h1", Address: "10.0.0.1", Port: 22, User: "deploy"},
		Before: before, After: VersionOf([]byte(text), 0o600),
	})
	must(t, err)
	d.server.content[target] = text
	return id
}

func (d *desk) only(t *testing.T) Change {
	t.Helper()
	changes, err := d.List(t.Context())
	must(t, err)
	if len(changes) != 1 {
		t.Fatalf("List() has %d changes, want 1", len(changes))
	}
	return changes[0]
}

func (d *desk) expectFile(t *testing.T, want string) {
	t.Helper()
	if got, exists := d.server.content[target]; !exists || got != want {
		t.Errorf("the file has %q (there: %t), want %q", got, exists, want)
	}
}

func TestUndoAndRedoGoBetweenTheTwoVersions(t *testing.T) {
	d := newDesk(t)
	d.server.content[target] = "listen 80;\n"
	id := d.agentWrites(t, "listen 443;\nssl on;\n")

	change := d.only(t)
	if change.ID != id || !change.HasLines || change.LinesAdded != 2 || change.LinesRemoved != 1 || change.IsUndone() || !change.CanTurn() {
		t.Errorf("the change is %+v", change)
	}
	if change.Before.Content != nil || change.After.Content != nil {
		t.Error("List() returned contents")
	}
	if change.Login.User != "deploy" || change.HostName != "web-1" || !change.At.Equal(d.clock.now) || change.Before.Mode != 0o600 {
		t.Errorf("the change is %+v", change)
	}

	outcome, err := d.Undo(t.Context(), id, sessionID, "")
	if err != nil || outcome.Changed != nil {
		t.Fatalf("Undo() = %+v, %v", outcome, err)
	}
	d.expectFile(t, "listen 80;\n")
	if change = d.only(t); !change.IsUndone() || !change.CanTurn() {
		t.Errorf("after the undo the change is %+v", change)
	}
	if _, err = d.Redo(t.Context(), id, sessionID, ""); err != nil {
		t.Fatal(err)
	}
	d.expectFile(t, "listen 443;\nssl on;\n")
	if d.only(t).IsUndone() {
		t.Error("the change is still undone after Redo()")
	}
}

func TestUndoRemovesAFileThatTheAgentCreatedAndRedoBringsItBack(t *testing.T) {
	d := newDesk(t)
	id := d.agentWrites(t, "new\n")
	_, err := d.Undo(t.Context(), id, sessionID, "")
	must(t, err)
	if _, exists := d.server.content[target]; exists {
		t.Error("the created file is still there")
	}
	_, err = d.Redo(t.Context(), id, sessionID, "")
	must(t, err)
	d.expectFile(t, "new\n")
	if d.server.modes[target] != 0o600 {
		t.Errorf("mode = %v, want the one the agent's file had", d.server.modes[target])
	}
}

func TestUndoAsksBeforeItLosesALaterChange(t *testing.T) {
	d := newDesk(t)
	d.server.content[target] = "a\n"
	id := d.agentWrites(t, "b\n")
	d.server.content[target] = "b\nmine\n"

	outcome, err := d.Undo(t.Context(), id, sessionID, "")
	must(t, err)
	if outcome.Changed == nil || !outcome.Changed.Exists || outcome.Changed.Effect.Diff.Removed != 2 || outcome.Changed.Effect.Diff.Added != 1 {
		t.Fatalf("Undo() = %+v, want the interference", outcome.Changed)
	}
	d.expectFile(t, "b\nmine\n")
	if d.only(t).IsUndone() {
		t.Error("the change counts as undone")
	}
	// Agreeing to lose one version is not agreeing to lose the next.
	d.server.content[target] = "b\nmine again\n"
	again, err := d.Undo(t.Context(), id, sessionID, outcome.Changed.Version)
	must(t, err)
	if again.Changed == nil {
		t.Fatal("Undo() replaced a version that the user did not see")
	}
	_, err = d.Undo(t.Context(), id, sessionID, again.Changed.Version)
	must(t, err)
	d.expectFile(t, "a\n")
}

func TestUndoOfAFileThatIsGoneAsksAndCreatesIt(t *testing.T) {
	d := newDesk(t)
	d.server.content[target] = "a\n"
	id := d.agentWrites(t, "b\n")
	delete(d.server.content, target)
	outcome, err := d.Undo(t.Context(), id, sessionID, "")
	must(t, err)
	if outcome.Changed == nil || outcome.Changed.Exists || outcome.Changed.Version != files.NoFile {
		t.Fatalf("Undo() = %+v, want that the file is gone", outcome.Changed)
	}
	_, err = d.Undo(t.Context(), id, sessionID, files.NoFile)
	must(t, err)
	d.expectFile(t, "a\n")
	if d.server.modes[target] != 0o600 {
		t.Errorf("mode = %v, want the earlier one", d.server.modes[target])
	}
}

func TestAChangeBetweenTheLookAndTheWriteIsSeen(t *testing.T) {
	d := newDesk(t)
	d.server.content[target] = "a\n"
	id := d.agentWrites(t, "b\n")
	d.server.beforeWrite = func() { d.server.content[target] = "mine\n" }
	outcome, err := d.Undo(t.Context(), id, sessionID, "")
	if err != nil || outcome.Changed == nil {
		t.Errorf("Undo() = %+v, %v; want the interference", outcome, err)
	}
	d.expectFile(t, "mine\n")
}

func TestUndoOfWhatIsUndoneAlreadyWritesNothing(t *testing.T) {
	d := newDesk(t)
	d.server.content[target] = "a\n"
	id := d.agentWrites(t, "b\n")
	d.server.content[target], d.server.writeErr = "a\n", errors.New("no write expected")
	if _, err := d.Undo(t.Context(), id, sessionID, ""); err != nil {
		t.Errorf("Undo() error = %v", err)
	}
	if !d.only(t).IsUndone() {
		t.Error("the change does not count as undone")
	}
}

func TestAFailedUndoLeavesTheChangeAsItWas(t *testing.T) {
	d := newDesk(t)
	d.server.content[target] = "a\n"
	id := d.agentWrites(t, "b\n")
	d.server.writeErr = files.ErrNotWritable
	if _, err := d.Undo(t.Context(), id, sessionID, ""); !errors.Is(err, files.ErrNotWritable) {
		t.Errorf("Undo() error = %v, want ErrNotWritable", err)
	}
	if d.only(t).IsUndone() {
		t.Error("the change counts as undone")
	}
}

func TestContentsAreOnTheDiskOnlyEncrypted(t *testing.T) {
	d := newDesk(t)
	d.server.content[target] = "password=earlier-hunter2\n"
	d.agentWrites(t, "password=later-hunter2\n")
	for _, name := range []string{d.path, d.path + "-wal"} {
		content, err := os.ReadFile(name)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
		if bytes.Contains(content, []byte("hunter2")) {
			t.Errorf("%s has the content of a file", filepath.Base(name))
		}
	}
	if len(d.secrets.Values()) != 1 {
		t.Errorf("the keyring has %d entries, want the key", len(d.secrets.Values()))
	}
}

func TestWithoutAKeyringNothingIsKeptAndTheChangeIsListed(t *testing.T) {
	d := newDesk(t)
	d.secrets.FailWith(vault.ErrUnavailable)
	d.server.content[target] = "a\n"
	id := d.agentWrites(t, "b\n")
	if change := d.only(t); change.Missing != NoKeyring || change.CanTurn() || change.LinesAdded != 1 {
		t.Errorf("the change is %+v", change)
	}
	if _, err := d.Undo(t.Context(), id, sessionID, ""); !errors.Is(err, ErrNotKept) {
		t.Errorf("Undo() error = %v, want ErrNotKept", err)
	}
	if compared, err := d.Difference(t.Context(), id); err != nil || compared.Outcome != linediff.NotKept {
		t.Errorf("Difference() = %+v, %v", compared, err)
	}
	d.expectFile(t, "b\n")
}

func TestAFileCreatedWithoutAKeyringCanStillBeRemoved(t *testing.T) {
	d := newDesk(t)
	d.secrets.FailWith(vault.ErrLocked)
	id := d.agentWrites(t, "b\n")
	if !d.only(t).CanTurn() {
		t.Error("the created file cannot be removed")
	}
	_, err := d.Undo(t.Context(), id, sessionID, "")
	must(t, err)
	if d.only(t).CanTurn() {
		t.Error("the change can be made again without its content")
	}
}

func TestChangesExpireAndMakeRoom(t *testing.T) {
	d := newDesk(t)
	first := d.agentWrites(t, "1")
	d.clock.now = d.clock.now.Add(KeptFor - time.Millisecond)
	second := d.agentWrites(t, "2")
	if changes, _ := d.List(t.Context()); len(changes) != 2 || changes[0].ID != second {
		t.Fatalf("List() = %+v, want both, newest first", changes)
	}
	d.clock.now = d.clock.now.Add(time.Millisecond)
	if d.only(t).ID != second {
		t.Error("the older change is still there after 7 days")
	}
	if _, err := d.Difference(t.Context(), first); !errors.Is(err, ErrUnknownChange) {
		t.Errorf("Difference() error = %v, want ErrUnknownChange", err)
	}
	third := d.agentWrites(t, "33")
	must(t, d.kept.makeRoom(t.Context(), time.Time{}, 60))
	if d.only(t).ID != third {
		t.Error("the newest change made room instead of the oldest")
	}
}

func TestDeleteAllForgetsTheKeyToo(t *testing.T) {
	d := newDesk(t)
	d.agentWrites(t, "a\n")
	must(t, d.DeleteAll(t.Context()))
	if changes, err := d.List(t.Context()); err != nil || len(changes) != 0 {
		t.Errorf("List() = %v, %v; want nothing", changes, err)
	}
	if len(d.secrets.Values()) != 0 {
		t.Error("the key is still in the keyring")
	}
	id := d.agentWrites(t, "b\n")
	if compared, err := d.Difference(t.Context(), id); err != nil || compared.Diff.Added != 1 {
		t.Errorf("Difference() after DeleteAll() = %+v, %v", compared, err)
	}
}

func TestDiscardForgetsAChangeThatWasNotMade(t *testing.T) {
	d := newDesk(t)
	id := d.agentWrites(t, "a\n")
	must(t, d.Discard(t.Context(), id))
	if changes, err := d.List(t.Context()); err != nil || len(changes) != 0 {
		t.Errorf("List() = %v, %v; want nothing", changes, err)
	}
}

func TestALostKeyIsAFailureTheUserCanRead(t *testing.T) {
	d := newDesk(t)
	d.server.content[target] = "a\n"
	id := d.agentWrites(t, "b\n")
	must(t, d.secrets.Delete(t.Context(), keyRef))
	d.seal.cipher = nil
	_, err := d.Undo(t.Context(), id, sessionID, "")
	var failure *Failure
	if !errors.As(err, &failure) || failure.FailureCode() != "agentchanges.unreadable" {
		t.Errorf("Undo() error = %v, want agentchanges.unreadable", err)
	}
}

func ExampleCompare() {
	comparison := Compare(NoFile(), VersionOf([]byte("listen 443;\n"), 0o644))
	fmt.Println(comparison.Outcome, comparison.Diff.Added)
	// Output: lines 1
}
