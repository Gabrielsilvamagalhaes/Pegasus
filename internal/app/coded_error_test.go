package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// FakeChangedKeyError stands for the coded error of a feature other than the
// terminal, as a core package would declare it.
type FakeChangedKeyError struct{}

func (FakeChangedKeyError) Error() string { return "key changed" }

func (FakeChangedKeyError) FailureCode() string { return "hostkeys.changed" }

func (FakeChangedKeyError) FailureParams() map[string]string {
	return map[string]string{"known": "SHA256:old", "presented": "SHA256:new"}
}

func openFailingWith(t *testing.T, cause error) *CodedError {
	t.Helper()
	_, err := NewTerminalService(&FakeTerminalSessions{Err: cause}, nil).OpenWithPassword(t.Context(), passwordLogin())
	var coded *CodedError
	if !errors.As(err, &coded) {
		t.Fatalf("OpenWithPassword() error = %v, want a *CodedError", err)
	}
	return coded
}

func TestCodeOfAnotherFeatureCrossesTheTerminalService(t *testing.T) {
	// The verifier's error arrives wrapped in a sentinel the terminal knows.
	coded := openFailingWith(t, fmt.Errorf("log in: %w: %w", ssh.ErrHostKeyRejected, FakeChangedKeyError{}))
	if coded.Code != "hostkeys.changed" {
		t.Errorf("code = %q, want %q", coded.Code, "hostkeys.changed")
	}
	if coded.Params["known"] != "SHA256:old" || coded.Params["presented"] != "SHA256:new" {
		t.Errorf("params = %v, want both fingerprints", coded.Params)
	}
}

func TestCodedErrorCrossesTheTerminalServiceIntact(t *testing.T) {
	original := &CodedError{Code: "vault.locked", Detail: "keyring locked"}
	if got := openFailingWith(t, fmt.Errorf("get credential: %w", original)); got != original {
		t.Errorf("error = %+v, want the original %+v", got, original)
	}
}

func TestCodedErrorReachesFrontendAsCodeDetailAndParams(t *testing.T) {
	encoded, err := json.Marshal(&CodedError{
		Code: "hostkeys.changed", Detail: "refused", Params: map[string]string{"known": "SHA256:old"},
	})
	want := `{"code":"hostkeys.changed","detail":"refused","params":{"known":"SHA256:old"}}`
	if err != nil || string(encoded) != want {
		t.Errorf("json = %s, %v, want %s", encoded, err, want)
	}
}
