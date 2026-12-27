package app

import (
	"context"
	"errors"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// FakeAuthenticationRepository keeps one authentication. Err fails every call.
type FakeAuthenticationRepository struct {
	Saved host.Authentication
	Err   error
}

func (f *FakeAuthenticationRepository) Authentication(context.Context, host.ID) (host.Authentication, error) {
	return f.Saved, f.Err
}

func (f *FakeAuthenticationRepository) SetAuthentication(
	_ context.Context, _ host.ID, authentication host.Authentication,
) error {
	if f.Err == nil {
		f.Saved = authentication
	}
	return f.Err
}

func TestKeyAuthServiceSavesAndReadsTheAuthentication(t *testing.T) {
	service := NewKeyAuthService(&FakeAuthenticationRepository{})
	want := host.Authentication{Method: host.KeyAuth, KeyPath: "/keys/id"}
	if err := service.SetHostAuthentication(t.Context(), "h1", want); err != nil {
		t.Fatalf("SetHostAuthentication() error = %v", err)
	}
	if got, err := service.HostAuthentication(t.Context(), "h1"); err != nil || got != want {
		t.Errorf("HostAuthentication() = %+v, %v; want %+v", got, err, want)
	}
}

func TestKeyAuthServiceCodesItsFailures(t *testing.T) {
	cases := map[ErrorCode]error{
		"keyauth.storage":       errors.New("disk full"),
		"keyauth.path_required": host.Authentication{Method: host.KeyAuth}.Validate(),
	}
	for code, cause := range cases {
		service := NewKeyAuthService(&FakeAuthenticationRepository{Err: cause})
		_, readErr := service.HostAuthentication(t.Context(), "h1")
		for _, err := range []error{readErr, service.SetHostAuthentication(t.Context(), "h1", host.Authentication{})} {
			var coded *CodedError
			if !errors.As(err, &coded) || coded.Code != code {
				t.Errorf("error = %v, want %s", err, code)
			}
		}
	}
}
