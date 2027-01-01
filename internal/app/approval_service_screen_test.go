package app

import (
	"reflect"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/termscreen"
)

func TestTheFrontendGetsTheScreenOfARequest(t *testing.T) {
	events := newFakeApprovalScreen()
	queue := newAnnouncedApprovals(events.emit)
	service := NewApprovalService(queue, nil, nil)
	verdicts := make(chan approval.Verdict, 1)
	go func() {
		decision, _ := queue.Ask(t.Context(), approval.Request{Kind: approval.InputKind, SessionID: "s", Screen: &session.AskedScreen{}})
		verdicts <- decision.Verdict
	}()
	asked := <-events.Asked
	if !asked.HasScreen {
		t.Error("the event does not tell of the screen")
	}
	if _, err := service.ApprovalScreen(asked.ID); err != nil {
		t.Errorf("ApprovalScreen() error = %v", err)
	}
	expectCode(t, service.ApproveScreen(asked.ID, 3), codeApprovalScreenMoved)
	if err := service.ApproveScreen(asked.ID, 0); err != nil || <-verdicts != approval.Approved {
		t.Errorf("ApproveScreen() error = %v, want it approved", err)
	}
	_, err := service.ApprovalScreen(asked.ID)
	expectCode(t, err, codeApprovalNotPending)
}

func TestWhatTheFrontendGetsOfAPicture(t *testing.T) {
	screen := termscreen.New(20, 3)
	defer screen.Close()
	if err := screen.Write([]byte("one\r\n\x1b[7mtwo\x1b[0m\x1b[1;2H")); err != nil {
		t.Fatal(err)
	}
	picture, err := screen.Look()
	if err != nil {
		t.Fatal(err)
	}
	got := screenToApprove(session.ScreenLook{Picture: picture, IsLive: true, Version: 4})
	want := ScreenToApprove{
		Columns: 20, Rows: picture.Spans(), CursorRow: 1, CursorColumn: 2, CursorText: "one",
		Marked: []string{"two"}, IsLive: true, Version: 4,
	}
	if !reflect.DeepEqual(got, want) || len(got.Rows) != 3 {
		t.Errorf("screenToApprove() = %+v, want %+v", got, want)
	}
}
