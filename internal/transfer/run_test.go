package transfer_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel/sftpchanneltest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer/transfertest"
)

func TestAFailedRunSaysHowFarItGot(t *testing.T) {
	broken := errors.New("broken")
	cases := map[string]struct {
		verifyErr error
		remote    *transfertest.FakeFiles
		read      int64
		is, isNot error
	}{
		"nothing was created":    {remote: &transfertest.FakeFiles{PrepareErr: broken}, is: broken, isNot: transfer.ErrCommit},
		"the last write failed":  {remote: &transfertest.FakeFiles{WriteErr: broken}, read: 3, is: broken, isNot: transfer.ErrPartLeft},
		"the part is left":       {remote: &transfertest.FakeFiles{WriteErr: broken, CloseErr: broken}, read: 3, is: transfer.ErrPartLeft, isNot: transfer.ErrCommit},
		"the source changed":     {verifyErr: transfer.ErrChanged, remote: &transfertest.FakeFiles{}, read: 3, is: transfer.ErrChanged, isNot: transfer.ErrCommit},
		"it was not put there":   {remote: &transfertest.FakeFiles{CommitErr: broken}, read: 3, is: broken, isNot: transfer.ErrCommit},
		"nobody knows if it was": {remote: &transfertest.FakeFiles{CommitErr: broken, CloseErr: broken}, read: 3, is: transfer.ErrCommit, isNot: transfer.ErrPartLeft},
	}
	for name, tc := range cases {
		local := transfertest.NewFakeFiles(map[string]string{"/l": "abc"})
		local.VerifyErr = tc.verifyErr
		plan, err := transfer.Open(t.Context(),
			transfer.Request{Direction: transfer.Upload, LocalPath: "/l", RemotePath: "/r"}, local, tc.remote)
		must(t, err)
		read, err := plan.Run(t.Context())
		if _, exists := tc.remote.Content("/r"); read != tc.read || !errors.Is(err, tc.is) || errors.Is(err, tc.isNot) || exists {
			t.Errorf("%s: Run() = %d, %v, destination exists = %t; want %d and %v", name, read, err, exists, tc.read, tc.is)
		}
	}
}

func TestAnEndedContextIsNamedByItsCause(t *testing.T) {
	reason := errors.New("the user took over")
	local, remote := transfertest.NewFakeFiles(map[string]string{"/l": "abc"}), transfertest.NewFakeFiles(nil)
	ctx, stop := context.WithCancelCause(t.Context())
	stop(reason)
	if read, err := openFake(t, transfer.Upload, local, remote).Run(ctx); read != 0 || !errors.Is(err, reason) {
		t.Errorf("Run() = %d, %v; want nothing read and the cause", read, err)
	}
}

func TestAContextThatEndsAfterTheLastByteKeepsTheFileOut(t *testing.T) {
	local, remote := transfertest.NewFakeFiles(map[string]string{"/l": "abc"}), transfertest.NewFakeFiles(nil)
	ctx, stop := context.WithCancel(t.Context())
	local.OnRead = func(number int) {
		if number == 2 {
			stop()
		}
	}
	read, err := openFake(t, transfer.Upload, local, remote).Run(ctx)
	if _, exists := remote.Content("/r"); read != 3 || !errors.Is(err, context.Canceled) || exists {
		t.Errorf("Run() = %d, %v, destination exists = %t; want 3, cancelled and nothing", read, err, exists)
	}
}

func TestACopyThatIsNotConfirmedLeavesNothing(t *testing.T) {
	refused := errors.New("the user stopped sharing the tab")
	for _, answer := range []error{nil, refused} {
		directory := temporary(t)
		from := write(t, filepath.Join(directory, "from"), "abc")
		plan, err := transfer.Open(t.Context(), transfer.Request{
			Direction: transfer.Upload, LocalPath: from, RemotePath: filepath.Join(directory, "to"),
		}, localDisk(), connect(t, &sftpchanneltest.FakeSFTPServer{}))
		must(t, err)
		partsThen := 0
		plan.Confirm = func(context.Context) error { partsThen = len(names(t, directory)); return answer }
		read, err := plan.Run(t.Context())
		must(t, plan.Close())
		if left := names(t, directory); read != 3 || !errors.Is(err, answer) || partsThen != 2 || (len(left) == 2) != (answer == nil) {
			t.Errorf("Run() = %d, %v with %q left; want 3 bytes, %v and only the confirmed file", read, err, left, answer)
		}
	}
}

// The server has every byte when it fails the last write (issue #24).
func TestAnUploadThatFailsAtItsEndCountsWhatItSent(t *testing.T) {
	directory := temporary(t)
	content := make([]byte, 600<<10)
	from := filepath.Join(directory, "from")
	must(t, os.WriteFile(from, content, 0o600))
	var writes atomic.Int64
	remote := connect(t, &sftpchanneltest.FakeSFTPServer{OnRequest: func(kind sftpchanneltest.Request, _ string) error {
		if kind == sftpchanneltest.Write && writes.Add(1) == int64(len(content)/(32<<10))+1 {
			return errors.New("disk full")
		}
		return nil
	}})
	plan, err := transfer.Open(t.Context(),
		transfer.Request{Direction: transfer.Upload, LocalPath: from, RemotePath: filepath.Join(directory, "to")}, localDisk(), remote)
	must(t, err)
	read, err := plan.Run(t.Context())
	must(t, plan.Close())
	if read != int64(len(content)) || err == nil || errors.Is(err, transfer.ErrPartLeft) || errors.Is(err, transfer.ErrCommit) {
		t.Errorf("Run() = %d, %v; want %d bytes sent and the part removed", read, err, len(content))
	}
	if left := names(t, directory); len(left) != 1 {
		t.Errorf("files = %q, want the source alone", left)
	}
}

func TestAPartTheServerDoesNotRemoveIsTold(t *testing.T) {
	directory := temporary(t)
	from := write(t, filepath.Join(directory, "from"), "abc")
	remote := connect(t, &sftpchanneltest.FakeSFTPServer{OnRequest: func(kind sftpchanneltest.Request, _ string) error {
		// The library tries to remove a directory after a file it could not.
		if kind == sftpchanneltest.Write || kind == sftpchanneltest.Remove || kind == sftpchanneltest.Rmdir {
			return errors.New("no")
		}
		return nil
	}})
	plan, err := transfer.Open(t.Context(),
		transfer.Request{Direction: transfer.Upload, LocalPath: from, RemotePath: filepath.Join(directory, "to")}, localDisk(), remote)
	must(t, err)
	if _, err := plan.Run(t.Context()); !errors.Is(err, transfer.ErrPartLeft) {
		t.Errorf("Run() error = %v, want ErrPartLeft", err)
	}
}
