package vault

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestSecretNeverShowsItself(t *testing.T) {
	type holder struct{ Secret Secret }
	held := holder{Secret: "s3cret"}
	var logged bytes.Buffer
	slog.New(slog.NewJSONHandler(&logged, nil)).Info("event", "secret", held.Secret, "holder", held)
	encoded, err := json.Marshal(held)
	if err != nil {
		t.Fatal(err)
	}
	shown := fmt.Sprintf("%v %+v %#v %s %q", held, held, held, held.Secret, held.Secret)
	for _, text := range []string{shown, string(encoded), logged.String()} {
		if strings.Contains(text, "s3cret") {
			t.Errorf("the secret shows in %s", text)
		}
	}
}

func TestSecretDecodesWhatTheFrontendSends(t *testing.T) {
	var secret Secret
	if err := json.Unmarshal([]byte(`"s3cret"`), &secret); err != nil || string(secret) != "s3cret" {
		t.Errorf("Unmarshal() lost the value, error %v", err)
	}
}
