package app

import (
	"context"
	"errors"
	"testing"
)

// FakeClosingSetting keeps the choice in memory and fails to save with Err.
type FakeClosingSetting struct {
	Keeps, WasTold bool
	Err            error
}

func (f *FakeClosingSetting) KeepsRunning() bool { return f.Keeps }

func (f *FakeClosingSetting) SetKeepsRunning(_ context.Context, keepsRunning bool) error {
	if f.Err == nil {
		f.Keeps = keepsRunning
	}
	return f.Err
}

func (f *FakeClosingSetting) TakeFirstTime(context.Context) bool {
	isFirst := !f.WasTold
	f.WasTold = true
	return isFirst
}

// FakeTrayDesktop shows tray icons when it is true.
type FakeTrayDesktop bool

func (f FakeTrayDesktop) ShowsIcons(context.Context) bool { return bool(f) }

func TestTheTrayTakesTheWindowOnlyWhereAnIconBringsItBack(t *testing.T) {
	for _, c := range []struct{ keeps, shows, want bool }{
		{true, true, true}, {true, false, false}, {false, true, false}, {false, false, false},
	} {
		service := NewTrayService(&FakeClosingSetting{Keeps: c.keeps}, FakeTrayDesktop(c.shows), nil)
		if got := service.takesWindow(); got != c.want {
			t.Errorf("keeps = %t, shows = %t: takesWindow() = %t, want %t", c.keeps, c.shows, got, c.want)
		}
		if got := service.TrayState(t.Context()); got != (TrayState{IsAvailable: c.shows, KeepsRunning: c.keeps}) {
			t.Errorf("keeps = %t, shows = %t: TrayState() = %+v", c.keeps, c.shows, got)
		}
	}
}

func TestTheUserIsToldOnceThatPegasusGoesOn(t *testing.T) {
	notifier := &FakeNotifier{Shown: make(chan string, 2)}
	service := NewTrayService(&FakeClosingSetting{}, FakeTrayDesktop(true), notifier)
	service.noteWindowHidden()
	service.noteWindowHidden()
	if len(notifier.Shown) != 1 {
		t.Fatalf("notifications = %d, want 1", len(notifier.Shown))
	}
	if got, want := <-notifier.Shown, hiddenNoticeTitle+": "+hiddenNoticeText; got != want {
		t.Errorf("notification = %q, want %q", got, want)
	}
}

func TestAChoiceThatIsNotSavedIsCoded(t *testing.T) {
	setting := &FakeClosingSetting{Keeps: true}
	service := NewTrayService(setting, FakeTrayDesktop(true), nil)
	if err := service.SetKeepsRunning(t.Context(), false); err != nil || setting.Keeps {
		t.Fatalf("SetKeepsRunning() = %v, saved %t; want false saved", err, setting.Keeps)
	}
	setting.Err = errors.New("disk full")
	var coded *CodedError
	if err := service.SetKeepsRunning(t.Context(), true); !errors.As(err, &coded) || coded.Code != codeTrayNotSaved {
		t.Errorf("SetKeepsRunning() = %v, want code %s", err, codeTrayNotSaved)
	}
}
