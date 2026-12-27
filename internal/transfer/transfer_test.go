package transfer_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer/transfertest"
)

func openFake(t *testing.T, direction transfer.Direction, local, remote transfer.Files) *transfer.Plan {
	t.Helper()
	plan, err := transfer.Open(t.Context(),
		transfer.Request{Direction: direction, LocalPath: "/l", RemotePath: "/r"}, local, remote)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() { _ = plan.Close() })
	return plan
}

func TestAPlanCopiesEitherWay(t *testing.T) {
	cases := []struct {
		direction transfer.Direction
		from, to  string
	}{{transfer.Upload, "/l", "/r"}, {transfer.Download, "/r", "/l"}}
	for _, tc := range cases {
		local, remote := transfertest.NewFakeFiles(nil), transfertest.NewFakeFiles(nil)
		from, to := local, remote
		if tc.direction == transfer.Download {
			from, to = remote, local
		}
		*from = *transfertest.NewFakeFiles(map[string]string{tc.from: "abc"})
		written, err := openFake(t, tc.direction, local, remote).Run(t.Context())
		if got, _ := to.Content(tc.to); err != nil || written != 3 || got != "abc" {
			t.Errorf("%s: Run() = %d, %v; destination %q", tc.direction, written, err, got)
		}
	}
}

func TestAPlanStopsAtTheSizeThatWasShown(t *testing.T) {
	local := transfertest.NewFakeFiles(map[string]string{"/l": "abc"})
	local.Grows = "more"
	remote := transfertest.NewFakeFiles(nil)
	_, err := openFake(t, transfer.Upload, local, remote).Run(t.Context())
	if _, exists := remote.Content("/r"); !errors.Is(err, transfer.ErrChanged) || exists {
		t.Errorf("Run() error = %v, destination exists = %t; want ErrChanged and nothing", err, exists)
	}
}

func TestACancelledPlanWritesNothing(t *testing.T) {
	local, remote := transfertest.NewFakeFiles(map[string]string{"/l": "abc"}), transfertest.NewFakeFiles(nil)
	plan := openFake(t, transfer.Upload, local, remote)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := plan.Run(ctx)
	if _, exists := remote.Content("/r"); !errors.Is(err, context.Canceled) || exists {
		t.Errorf("Run() error = %v, destination exists = %t; want cancelled and nothing", err, exists)
	}
}

func TestOpenSaysWhichSideFailed(t *testing.T) {
	broken := &transfertest.FakeFiles{SourceErr: transfer.ErrUnusable, DestinationErr: transfer.ErrDirectory}
	fine := transfertest.NewFakeFiles(map[string]string{"/l": "a", "/r": "a"})
	cases := []struct {
		direction     transfer.Direction
		local, remote transfer.Files
		isLocal       bool
	}{
		{transfer.Upload, broken, fine, true}, {transfer.Upload, fine, broken, false},
		{transfer.Download, broken, fine, true}, {transfer.Download, fine, broken, false},
	}
	for _, tc := range cases {
		_, err := transfer.Open(t.Context(),
			transfer.Request{Direction: tc.direction, LocalPath: "/l", RemotePath: "/r"}, tc.local, tc.remote)
		var failed *transfer.PathError
		if !errors.As(err, &failed) || failed.Local != tc.isLocal {
			t.Errorf("%s: Open() error = %v, want local = %t", tc.direction, err, tc.isLocal)
		}
	}
}
