package transfer_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

func openUpload(t *testing.T, from, to string) *transfer.Plan {
	t.Helper()
	request := transfer.Request{Direction: transfer.Upload, LocalPath: from, RemotePath: to}
	plan, err := transfer.Open(t.Context(), request, localDisk(), serveSFTP(t))
	must(t, err)
	t.Cleanup(func() { _ = plan.Close() })
	return plan
}

func TestBothVersionsOfAnUploadCanBeSeenBeforeIt(t *testing.T) {
	directory := temporary(t)
	from, to := write(t, filepath.Join(directory, "from"), "after\n"), write(t, filepath.Join(directory, "to"), "before\n")
	must(t, os.Chmod(to, 0o640))
	plan := openUpload(t, from, to)
	before, err := plan.Before(t.Context(), 7)
	must(t, err)
	if !before.Exists || string(before.Content) != "before\n" || before.Mode.Perm() != 0o640 {
		t.Errorf("Before() = %+v", before)
	}
	after, err := plan.After(t.Context(), 7)
	must(t, err)
	if string(after.Content) != "after\n" {
		t.Errorf("After() = %+v", after)
	}
	plan.Confirm = func(context.Context) error {
		written, err := plan.Written()
		if written.Size != 6 || written.Mode.Perm() != 0o640 || written.ModifiedAt.IsZero() {
			t.Errorf("Written() = %+v, %v", written, err)
		}
		return err
	}
	if copied, err := plan.Run(t.Context()); err != nil || copied != 6 || content(t, to) != "after\n" {
		t.Errorf("Run() after the snapshots = %d, %v", copied, err)
	}
}

func TestASnapshotTellsWhyItHasNoContent(t *testing.T) {
	directory := temporary(t)
	from, to := write(t, filepath.Join(directory, "from"), "after"), filepath.Join(directory, "to")
	plan := openUpload(t, from, to)
	if before, err := plan.Before(t.Context(), 9); err != nil || before.Exists {
		t.Errorf("Before() a new file = %+v, %v", before, err)
	}
	write(t, to, "0123456789")
	if before, err := plan.Before(t.Context(), 9); err != nil || !before.Exists || before.Size != 10 || before.Content != nil {
		t.Errorf("Before() over the limit = %+v, %v", before, err)
	}
	if after, err := plan.After(t.Context(), 4); err != nil || after.Size != 5 || after.Content != nil {
		t.Errorf("After() over the limit = %+v, %v", after, err)
	}
	if _, err := plan.Written(); err == nil {
		t.Error("Written() before anything was written succeeded")
	}
}

func TestASourceThatChangedIsNotShownAsWhatIsCopied(t *testing.T) {
	directory := temporary(t)
	from := write(t, filepath.Join(directory, "from"), "after")
	plan := openUpload(t, from, filepath.Join(directory, "to"))
	write(t, from, "other")
	if _, err := plan.After(t.Context(), 9); !errors.Is(err, transfer.ErrChanged) {
		t.Errorf("After() error = %v, want ErrChanged", err)
	}
}

func TestADownloadHasNoSnapshots(t *testing.T) {
	directory := temporary(t)
	from := write(t, filepath.Join(directory, "from"), "x")
	request := transfer.Request{Direction: transfer.Download, RemotePath: from, LocalPath: filepath.Join(directory, "to")}
	plan, err := transfer.Open(t.Context(), request, localDisk(), serveSFTP(t))
	must(t, err)
	t.Cleanup(func() { _ = plan.Close() })
	_, before := plan.Before(t.Context(), 9)
	_, after := plan.After(t.Context(), 9)
	if _, written := plan.Written(); before == nil || after == nil || written == nil {
		t.Error("a download has a snapshot")
	}
}

func TestAnEditWritesWhatRewriteMadeOfTheFile(t *testing.T) {
	directory := temporary(t)
	target := write(t, filepath.Join(directory, "app.conf"), "a\n")
	must(t, os.Chmod(target, 0o600))
	double := func(before transfer.Snapshot) ([]byte, error) { return append(before.Content, before.Content...), nil }
	plan, err := transfer.OpenEdit(t.Context(), target, serveSFTP(t), 9, double)
	must(t, err)
	after, err := plan.After(t.Context(), 9)
	must(t, err)
	if string(after.Content) != "a\na\n" || plan.Direction != transfer.Edit || !plan.Direction.ToServer() {
		t.Errorf("After() = %+v of a %s", after, plan.Direction)
	}
	_, err = plan.Run(t.Context())
	must(t, errors.Join(err, plan.Close()))
	info, err := os.Stat(target)
	must(t, err)
	if content(t, target) != "a\na\n" || info.Mode().Perm() != 0o600 {
		t.Errorf("the file has %q and mode %v", content(t, target), info.Mode())
	}
}

func TestAnEditThatIsRefusedReturnsTheReason(t *testing.T) {
	directory, reason := temporary(t), errors.New("no such text")
	refuse := func(transfer.Snapshot) ([]byte, error) { return nil, reason }
	if _, err := transfer.OpenEdit(t.Context(), filepath.Join(directory, "new"), serveSFTP(t), 9, refuse); !errors.Is(err, reason) {
		t.Errorf("OpenEdit() error = %v, want %v", err, reason)
	}
	var failed *transfer.PathError
	if _, err := transfer.OpenEdit(t.Context(), directory, serveSFTP(t), 9, refuse); !errors.As(err, &failed) || failed.Local {
		t.Errorf("OpenEdit() of a directory error = %v, want a remote PathError", err)
	}
	if left := names(t, directory); len(left) != 0 {
		t.Errorf("left %q behind", left)
	}
}
