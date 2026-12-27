package vault

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/zalando/go-keyring"
)

// FakeKeyringLibrary stands in for go-keyring, so no test reaches the real
// keyring. While Dialog is set, every call waits for it to be closed.
type FakeKeyringLibrary struct {
	Err    error
	Dialog chan struct{}

	mutex   sync.Mutex
	entries map[string]string
}

func (f *FakeKeyringLibrary) answer() error {
	if f.Dialog != nil {
		<-f.Dialog
	}
	return f.Err
}

func (f *FakeKeyringLibrary) Get(service, user string) (string, error) {
	if err := f.answer(); err != nil {
		return "", err
	}
	f.mutex.Lock()
	defer f.mutex.Unlock()
	found, ok := f.entries[service+"/"+user]
	if !ok {
		return "", keyring.ErrNotFound
	}
	return found, nil
}

func (f *FakeKeyringLibrary) Set(service, user, password string) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if f.entries == nil {
		f.entries = map[string]string{}
	}
	f.entries[service+"/"+user] = password
	return f.Err
}

func (f *FakeKeyringLibrary) Delete(service, user string) error {
	if _, err := f.Get(service, user); err != nil {
		return err
	}
	f.mutex.Lock()
	defer f.mutex.Unlock()
	delete(f.entries, service+"/"+user)
	return nil
}

func TestKeyringSavesReadsAndDeletes(t *testing.T) {
	library := &FakeKeyringLibrary{}
	store := newKeyring(library, time.Minute)
	for _, secret := range []Secret{"old", "new"} {
		if err := store.Save(t.Context(), "ref-1", secret); err != nil {
			t.Fatalf("Save() error = %v", err)
		}
	}
	if secret, err := store.Read(t.Context(), "ref-1"); err != nil || string(secret) != "new" {
		t.Errorf("Read() returned another secret than the last one, error %v", err)
	}
	if library.entries["pegasus/ref-1"] != "new" {
		t.Error("the entry is not under the service pegasus and its reference")
	}
	if err := store.Delete(t.Context(), "ref-1"); err != nil {
		t.Errorf("Delete() error = %v", err)
	}
	_, readErr := store.Read(t.Context(), "ref-1")
	for _, err := range []error{readErr, store.Delete(t.Context(), "ref-1")} {
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("error = %v, want ErrNotFound", err)
		}
	}
}

func TestKeyringProblemsAreTellable(t *testing.T) {
	cases := map[string]error{
		"The name org.freedesktop.secrets was not provided by any .service files": ErrUnavailable,
		"dbus: DBUS_SESSION_BUS_ADDRESS not set":                                  ErrUnavailable,
		"failed to unlock correct collection '/org/freedesktop/secrets/login'":    ErrLocked,
		"org.freedesktop.Secret.Error.IsLocked":                                   ErrLocked,
	}
	for answer, want := range cases {
		library := &FakeKeyringLibrary{Err: errors.New(answer)}
		if err := newKeyring(library, time.Minute).Save(t.Context(), "ref-1", "s3cret"); !errors.Is(err, want) {
			t.Errorf("Save() error = %v, want %v", err, want)
		}
		if len(library.entries) != 0 {
			t.Errorf("Save() wrote an entry although the keyring said %q", answer)
		}
	}
}

func TestAnUnansweredUnlockDialogBlocksNobody(t *testing.T) {
	library := &FakeKeyringLibrary{Dialog: make(chan struct{})}
	store := newKeyring(library, 20*time.Millisecond)
	if err := store.Save(t.Context(), "ref-1", "s3cret"); !errors.Is(err, ErrLocked) {
		t.Fatalf("Save() error = %v, want ErrLocked", err)
	}
	store.limit = time.Minute
	if _, err := store.Read(t.Context(), "ref-1"); !errors.Is(err, ErrLocked) {
		t.Errorf("Read() behind the dialog error = %v, want ErrLocked at once", err)
	}
	close(library.Dialog)
	// Taking the turn waits for the abandoned call to finish.
	store.turn <- struct{}{}
	<-store.turn
	if _, err := store.Read(t.Context(), "ref-1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Read() error = %v, want ErrNotFound: Save() reported that nothing was saved", err)
	}
}

func TestCancellingACallIsNotAKeyringProblem(t *testing.T) {
	library := &FakeKeyringLibrary{Dialog: make(chan struct{})}
	defer close(library.Dialog)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := newKeyring(library, time.Minute).Read(ctx, "ref-1")
	if !errors.Is(err, context.Canceled) || errors.Is(err, ErrLocked) {
		t.Errorf("Read() error = %v, want context.Canceled alone", err)
	}
}
