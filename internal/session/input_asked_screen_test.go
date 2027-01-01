package session

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// processes is a list such as that of htop, which hides the cursor and marks a line.
func processes(marked, share string) string {
	return "\x1b[?25l\x1b[H1 init 0.0\x1b[K\r\n\x1b[7m" + marked + " www " + share + " nginx\x1b[K\x1b[0m\r\n"
}

// newLiveTerminal runs a list that draws itself again every second and a half. It belongs in a
// bubble of synctest.
func newLiveTerminal(t *testing.T) *askingTerminal {
	t.Helper()
	asking := newAskingTerminal(t)
	t.Cleanup(asking.shown.drawn.turnOff)
	asking.server.answer = menuShown
	asking.shows(takesScreen + processes("812", "1.0"))
	for _, share := range []string{"2.0", "3.0"} {
		time.Sleep(1500 * time.Millisecond)
		asking.shows(processes("812", share))
	}
	time.Sleep(time.Second)
	return asking
}

const menuShown = settingsMark + "\n-icanon -echo;\n"

func TestTheQuestionAboutALiveProgramStays(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		live := newLiveTerminal(t)
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		seen := live.look(t)
		asked, outdated := newAskedScreen(seen), make(chan bool, 1)
		go func() { outdated <- live.awaitOtherScreen(ctx, "one", seen, asked) }()
		live.shows(processes("812", "99.0"))
		time.Sleep(time.Second)
		if look := asked.Look(); !look.IsLive || look.Version != 1 || look.Picture.RowText(2) != "812 www 99.0 nginx" {
			t.Errorf("Look() = version %d, live %t, %q; want the new figure alone", look.Version, look.IsLive, look.Picture.RowText(2))
		}
		live.shows(processes("813", "1.0"))
		time.Sleep(time.Second)
		if err := asked.Approve(1); !errors.Is(err, ErrScreenChanged) {
			t.Errorf("Approve() error = %v for another line, want ErrScreenChanged", err)
		}
		if err := asked.Approve(2); err != nil {
			t.Errorf("Approve() error = %v", err)
		}
		live.prints("D;0", live.run.id)
		if !<-outdated {
			t.Error("the question outlived the command")
		}
	})
}

func TestAnApprovalHoldsForTheMarkedLine(t *testing.T) {
	for name, tc := range map[string]struct {
		after string
		want  error
		typed string
	}{
		"another figure": {processes("812", "50.0"), nil, "\x1b[20~"},
		"another line":   {processes("813", "3.0"), ErrScreenChanged, ""},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				live := newLiveTerminal(t)
				seen := live.look(t)
				live.shows(tc.after)
				if err := live.types(t.Context(), AgentInput{Keys: "f9"}, seen); !errors.Is(err, tc.want) {
					t.Errorf("error = %v, want %v", err, tc.want)
				}
				live.expectTyped(t, tc.typed)
			})
		})
	}
}

func TestAnyChangeOfAProgramThatWaitsOutdatesTheQuestion(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		asking := newAskingTerminal(t)
		t.Cleanup(asking.shown.drawn.turnOff)
		asking.shows(takesScreen + "Delete one file?\r\n\x1b[7m<Yes>\x1b[0m")
		time.Sleep(time.Second)
		seen, outdated := asking.look(t), make(chan bool, 1)
		go func() { outdated <- asking.awaitOtherScreen(t.Context(), "one", seen, newAskedScreen(seen)) }()
		asking.shows("\x1b[HDelete all files?")
		if !<-outdated {
			t.Error("the question stayed beside another screen")
		}
	})
}

func TestAClockWithoutAPauseCanBeAnswered(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		asking := newAskingTerminal(t)
		t.Cleanup(asking.shown.drawn.turnOff)
		asking.shows(takesScreen)
		ctx, stop := context.WithCancel(t.Context())
		drawing := sync.WaitGroup{}
		drawing.Go(func() {
			for ctx.Err() == nil {
				asking.shows("\x1b[H" + time.Now().Format(time.StampMilli) + "\x1b[?25l")
				time.Sleep(100 * time.Millisecond)
			}
		})
		if seen, err := asking.seeStillInputScreen(t.Context(), "one"); err != nil || !seen.isLive {
			t.Errorf("seeStillInputScreen() = live %t, %v; want a live screen", seen.isLive, err)
		}
		stop()
		drawing.Wait()
	})
}

func TestWhoAsksForNobodyTypesAtTheScreenThatWasSeen(t *testing.T) {
	asking := newAskingTerminal(t)
	t.Cleanup(asking.shown.drawn.turnOff)
	if newAskedScreen(asking.look(t)) != nil {
		t.Error("a screen of lines goes on beside its question")
	}
	asking.shows(takesScreen + "vim")
	seen := asking.look(t)
	view := InputView{Asked: newAskedScreen(seen), seen: seen}
	if got := view.approvedScreen(); !got.isSame(seen) {
		t.Errorf("approvedScreen() = %+v, want what was seen", got)
	}
}

func TestACallReturnsOnceTheProgramDrewItsScreen(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		asking := newAskingTerminal(t)
		t.Cleanup(asking.shown.drawn.turnOff)
		started := time.Now()
		go asking.shows(takesScreen + "vim")
		if err := asking.awaitResult(t.Context(), asking.run); err != nil || time.Since(started) != firstDrawing {
			t.Errorf("awaitResult() = %v after %s, want nil after %s", err, time.Since(started), firstDrawing)
		}
		if err := asking.types(t.Context(), AgentInput{Keys: "down"}, asking.look(t)); err != nil {
			t.Fatal(err)
		}
		started = time.Now()
		go func() { time.Sleep(200 * time.Millisecond); asking.shows("\x1b[2;1H") }()
		if err := asking.awaitReaction(t.Context(), asking.run); err != nil || time.Since(started) > 2*time.Second {
			t.Errorf("awaitReaction() = %v after %s, want it once the screen stands still", err, time.Since(started))
		}
	})
}

func TestAShortTextInAPagerIsWaitedFor(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		asking := newAskingTerminal(t)
		t.Cleanup(asking.shown.drawn.turnOff)
		go func() {
			asking.shows(takesScreen + "text" + leavesScreen)
			time.Sleep(3 * time.Second)
			asking.prints("D;0", asking.run.id)
		}()
		started := time.Now()
		if err := asking.awaitResult(t.Context(), asking.run); err != nil || time.Since(started) != 3*time.Second {
			t.Errorf("awaitResult() = %v after %s, want it to wait for the end", err, time.Since(started))
		}
	})
}
