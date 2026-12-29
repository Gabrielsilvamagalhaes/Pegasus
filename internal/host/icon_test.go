package host_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"path/filepath"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

func pngOf(t *testing.T, side int) string {
	t.Helper()
	var content bytes.Buffer
	if err := png.Encode(&content, image.NewGray(image.Rect(0, 0, side, side))); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(content.Bytes())
}

func TestIconValidate(t *testing.T) {
	cases := map[string]struct {
		icon    host.Icon
		isValid bool
	}{
		"automatic":           {host.Icon{Kind: host.AutomaticIcon}, true},
		"system":              {host.Icon{Kind: host.SystemIcon, Name: "debian"}, true},
		"system without name": {host.Icon{Kind: host.SystemIcon}, false},
		"symbol":              {host.Icon{Kind: host.SymbolIcon, Name: "globe", Tint: "teal"}, true},
		"symbol without tint": {host.Icon{Kind: host.SymbolIcon, Name: "globe"}, false},
		"image":               {host.Icon{Kind: host.ImageIcon, Image: pngOf(t, 64)}, true},
		"large image":         {host.Icon{Kind: host.ImageIcon, Image: pngOf(t, 129)}, false},
		"svg image":           {host.Icon{Kind: host.ImageIcon, Image: "data:image/svg+xml;base64,PHN2Zz4="}, false},
		"broken image":        {host.Icon{Kind: host.ImageIcon, Image: "data:image/png;base64,!"}, false},
		"other kind":          {host.Icon{Kind: "photo"}, false},
	}
	for name, test := range cases {
		err := test.icon.Validate()
		if isValid := err == nil; isValid != test.isValid || !isValid && !errors.Is(err, host.ErrInvalidIcon) {
			t.Errorf("%s: Validate() = %v, want valid %t", name, err, test.isValid)
		}
	}
}

func onlyIcon(t *testing.T, repository *host.Repository) host.ShownIcon {
	t.Helper()
	icons, err := repository.Icons(context.Background())
	if err != nil || len(icons) != 1 {
		t.Fatalf("Icons() = %+v, %v; want one", icons, err)
	}
	return icons[0]
}

func TestIconAndSystemAreKeptApart(t *testing.T) {
	ctx, repository := context.Background(), openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	saved := create(t, repository, "web-1")
	if got := onlyIcon(t, repository); got.Icon.Kind != host.AutomaticIcon || got.System != "" {
		t.Errorf("icon of a new host = %+v, want automatic", got)
	}
	icon := host.Icon{Kind: host.SymbolIcon, Name: "globe", Tint: "teal"}
	if err := repository.SetSystem(ctx, saved.ID, saved.Address, saved.Port, "ubuntu"); err != nil {
		t.Fatalf("SetSystem() error = %v", err)
	}
	if err := repository.SetIcon(ctx, saved.ID, icon); err != nil {
		t.Fatalf("SetIcon() error = %v", err)
	}
	if got := onlyIcon(t, repository); got.Icon != icon || got.System != "ubuntu" {
		t.Errorf("icon = %+v, want %+v on ubuntu", got, icon)
	}
	saved.Address = "203.0.113.99"
	if _, err := repository.Update(ctx, saved.ID, saved.Details); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if system, err := repository.System(ctx, saved.ID); system != "" || err != nil {
		t.Errorf("System() at another address = %q, %v; want none", system, err)
	}
	if got := onlyIcon(t, repository); got.Icon != icon {
		t.Errorf("icon at another address = %+v, want %+v", got.Icon, icon)
	}
}

func TestIconOfAMissingHostAndOfAnotherAddress(t *testing.T) {
	ctx, repository := context.Background(), openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	saved := create(t, repository, "web-1")
	for name, err := range map[string]error{
		"SetIcon of a missing host": repository.SetIcon(ctx, "gone", host.Icon{Kind: host.AutomaticIcon}),
		"SetSystem of another port": repository.SetSystem(ctx, saved.ID, saved.Address, saved.Port+1, "ubuntu"),
	} {
		if !errors.Is(err, host.ErrNotFound) {
			t.Errorf("%s error = %v, want ErrNotFound", name, err)
		}
	}
	if err := repository.SetIcon(ctx, saved.ID, host.Icon{Kind: "photo"}); !errors.Is(err, host.ErrInvalidIcon) {
		t.Errorf("SetIcon() of another kind error = %v, want ErrInvalidIcon", err)
	}
	if err := repository.Delete(ctx, saved.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
}

func TestIconsReportAStorageFailure(t *testing.T) {
	ctx, repository := context.Background(), openRepository(t, "relative.db")
	_, listErr := repository.Icons(ctx)
	_, systemErr := repository.System(ctx, "x")
	setErr := repository.SetIcon(ctx, "x", host.Icon{Kind: host.AutomaticIcon})
	for _, err := range []error{listErr, systemErr, setErr, repository.SetSystem(ctx, "x", "a", 22, "ubuntu")} {
		if err == nil {
			t.Error("error = nil, want the database failure")
		}
	}
}
