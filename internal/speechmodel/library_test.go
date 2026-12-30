package speechmodel_test

import (
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/dictation"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/speechmodel"
)

func TestADownloadedModelIsMeasuredAndUsed(t *testing.T) {
	s := newShelf(t, &FakeSource{Content: published})
	if _, err := s.InUse(); !errors.Is(err, speechmodel.ErrNotDownloaded) {
		t.Errorf("InUse() before = %v, want ErrNotDownloaded", err)
	}
	s.download("one")
	status := s.await("one", speechmodel.PhaseReady)
	if status.PhraseTime != 1900*time.Millisecond || !status.IsInUse || status.Received != status.Model.Size {
		t.Errorf("status = %+v, want it measured, in use and whole", status)
	}
	model, err := s.InUse()
	if want := (dictation.VoiceModel{Engine: dictation.TranscribeCpp, Path: s.folder.Path(modelOf("one"))}); err != nil || model != want {
		t.Errorf("InUse() = %+v, %v; want %+v", model, err, want)
	}
	if got, err := os.ReadFile(model.Path); err != nil || !slices.Equal(got, published) {
		t.Errorf("the file has %d bytes, %v; want the published ones", len(got), err)
	}
	s.restart()
	if got := s.status("one"); got.Phase != speechmodel.PhaseReady || got.PhraseTime != 1900*time.Millisecond {
		t.Errorf("status after a restart = %+v, want it ready and its speed known", got)
	}
}

func TestADroppedDownloadGoesOnWhereItEnded(t *testing.T) {
	for _, startsOver := range []bool{false, true} {
		source := &FakeSource{Content: published[:200], Err: errUnplugged, StartsOver: startsOver}
		s := newShelf(t, source)
		s.download("one")
		status := s.await("one", speechmodel.PhasePartial)
		var dropped *speechmodel.DroppedError
		if !errors.As(status.Failure, &dropped) || dropped.Received != 200 || !errors.Is(dropped, errUnplugged) {
			t.Fatalf("failure = %v, want a drop after 200 bytes", status.Failure)
		}
		s.restart()
		if got := s.status("one"); got.Phase != speechmodel.PhasePartial || got.Received != 200 {
			t.Errorf("status after a restart = %+v, want 200 bytes of it", got)
		}
		source.Content, source.Err = published, nil
		s.download("one")
		s.await("one", speechmodel.PhaseReady)
		if !slices.Equal(source.Froms, []int64{0, 200}) {
			t.Errorf("downloads began at %v, want 0 and 200", source.Froms)
		}
	}
}

func TestABodyThatEndsEarlyIsADroppedDownload(t *testing.T) {
	s := newShelf(t, &FakeSource{Content: published[:10]})
	s.download("one")
	var dropped *speechmodel.DroppedError
	if status := s.await("one", speechmodel.PhasePartial); !errors.As(status.Failure, &dropped) {
		t.Errorf("failure = %v, want a DroppedError", status.Failure)
	}
}

func TestAnotherFileThanThePublishedOneIsNotKept(t *testing.T) {
	other := slices.Clone(published)
	other[0]++
	for name, content := range map[string][]byte{"other": other, "longer": append(slices.Clone(published), 1)} {
		s := newShelf(t, &FakeSource{Content: content})
		s.download("one")
		status := s.await("one", speechmodel.PhaseAbsent)
		if !errors.Is(status.Failure, speechmodel.ErrMismatch) || s.folder.Received(status.Model) != 0 {
			t.Errorf("%s: status = %+v, want ErrMismatch and nothing kept", name, status)
		}
	}
}

func TestACanceledDownloadLeavesNothing(t *testing.T) {
	s := newShelf(t, &FakeSource{Content: published[:200], Hold: make(chan struct{})})
	s.download("one")
	for s.status("one").Received != 200 {
		time.Sleep(time.Millisecond)
	}
	if err := s.Download("one"); !errors.Is(err, speechmodel.ErrBusy) {
		t.Errorf("a second Download() = %v, want ErrBusy", err)
	}
	if err := s.Remove("one"); !errors.Is(err, speechmodel.ErrBusy) {
		t.Errorf("Remove() during a download = %v, want ErrBusy", err)
	}
	if err := s.Cancel("one"); err != nil {
		t.Fatalf("Cancel() = %v", err)
	}
	if status := s.await("one", speechmodel.PhaseAbsent); status.Failure != nil || status.Received != 0 {
		t.Errorf("status = %+v, want no failure and nothing kept", status)
	}
}

func TestClosingKeepsWhatArrived(t *testing.T) {
	s := newShelf(t, &FakeSource{Content: published[:200], Hold: make(chan struct{})})
	s.download("one")
	for s.folder.Received(modelOf("one")) != 200 {
		time.Sleep(time.Millisecond)
	}
	s.Close()
	if err := s.Download("two"); err == nil {
		t.Error("Download() after Close() = nil, want an error")
	}
	s.restart()
	if got := s.status("one"); got.Phase != speechmodel.PhasePartial || got.Received != 200 {
		t.Errorf("status after a restart = %+v, want 200 bytes of it", got)
	}
}

func TestTheChosenModelIsInUseAcrossRestarts(t *testing.T) {
	s := newShelf(t, &FakeSource{Content: published})
	if err := s.Choose(t.Context(), "two"); !errors.Is(err, speechmodel.ErrNotDownloaded) {
		t.Errorf("Choose() before the download = %v, want ErrNotDownloaded", err)
	}
	for _, id := range []speechmodel.ID{"one", "two"} {
		s.download(id)
		s.await(id, speechmodel.PhaseReady)
	}
	if !s.status("one").IsInUse {
		t.Error("the first model is not in use before any choice")
	}
	if err := s.Choose(t.Context(), "two"); err != nil {
		t.Fatalf("Choose() = %v", err)
	}
	s.restart()
	if !s.status("two").IsInUse || s.status("one").IsInUse {
		t.Error("after a restart the chosen model is not the one in use")
	}
	if err := s.Remove("two"); err != nil {
		t.Fatalf("Remove() = %v", err)
	}
	if s.status("two").Phase != speechmodel.PhaseAbsent || !s.status("one").IsInUse {
		t.Errorf("statuses = %+v, want the other model in use", s.Statuses())
	}
}

func TestAModelWithoutAMeasuredSpeedCanBeUsed(t *testing.T) {
	s := newShelf(t, &FakeSource{Content: published})
	s.gauge = FakeGauge{Err: errUnplugged}
	s.restart()
	s.download("one")
	if status := s.await("one", speechmodel.PhaseReady); status.PhraseTime != 0 || !status.IsInUse {
		t.Errorf("status = %+v, want it in use with no speed", status)
	}
}

func TestEveryChangeIsTold(t *testing.T) {
	s := newShelf(t, &FakeSource{Content: published})
	seen := make(chan speechmodel.Phase, 1000)
	s.OnChanged(func() { seen <- s.status("one").Phase })
	s.download("one")
	s.await("one", speechmodel.PhaseReady)
	s.Close()
	close(seen)
	phases := []speechmodel.Phase{}
	for phase := range seen {
		phases = append(phases, phase)
	}
	want := []speechmodel.Phase{speechmodel.PhaseDownloading, speechmodel.PhaseMeasuring, speechmodel.PhaseReady}
	if got := slices.Compact(phases); !slices.Equal(got, want) {
		t.Errorf("phases = %v, want %v", got, want)
	}
}

func TestAnUnknownModelIsRefused(t *testing.T) {
	s := newShelf(t, &FakeSource{})
	for name, err := range map[string]error{
		"Download": s.Download("x"), "Cancel": s.Cancel("x"), "Remove": s.Remove("x"), "Choose": s.Choose(t.Context(), "x"),
	} {
		if !errors.Is(err, speechmodel.ErrUnknownModel) {
			t.Errorf("%s(x) = %v, want ErrUnknownModel", name, err)
		}
	}
}
