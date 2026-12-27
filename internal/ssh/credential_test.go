package ssh

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestPasswordNeverFormatsItsValue(t *testing.T) {
	holder := struct{ Password Password }{"s3cret"}
	var logged bytes.Buffer
	slog.New(slog.NewJSONHandler(&logged, nil)).Info("event", "password", holder.Password, "holder", holder)
	slog.New(slog.NewTextHandler(&logged, nil)).Info("event", "password", holder.Password, "holder", holder)
	encoded, err := json.Marshal(holder)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	printed := []string{
		fmt.Sprintf("%v", holder), fmt.Sprintf("%+v", holder), fmt.Sprintf("%#v", holder), logged.String(), string(encoded),
	}
	for _, text := range printed {
		if strings.Contains(text, "s3cret") {
			t.Errorf("formatted text contains the password: %s", text)
		}
	}
}

func TestPasswordAnswersOnlyALoneHiddenPrompt(t *testing.T) {
	cases := map[string]struct {
		questions []string
		echos     []bool
		answers   int
		err       error
	}{
		"hidden prompt": {[]string{"Password:"}, []bool{false}, 1, nil},
		"no questions":  {nil, nil, 0, nil},
		"visible":       {[]string{"One-time code:"}, []bool{true}, 0, errUnsupportedChallenge},
		"two questions": {[]string{"Password:", "Code:"}, []bool{false, false}, 0, errUnsupportedChallenge},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			answers, err := (&passwordOffer{password: "s3cret"}).answerChallenge("", "", tc.questions, tc.echos)
			if len(answers) != tc.answers || !errors.Is(err, tc.err) {
				t.Errorf("answerChallenge() = %d answers, %v, want %d, %v", len(answers), err, tc.answers, tc.err)
			}
		})
	}
}
