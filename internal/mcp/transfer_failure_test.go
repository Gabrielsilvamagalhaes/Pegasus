package mcp

import (
	"errors"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
)

func TestAFailedTransferTellsHowFarItGot(t *testing.T) {
	broken := errors.New("disk full")
	cases := map[string]struct {
		breakIt func(desk *transferDesk)
		wants   []string
		outcome audit.Outcome
	}{
		"nothing was read": {
			breakIt: func(desk *transferDesk) { desk.remote.PrepareErr = broken },
			wants:   []string{notTransferred, "Nothing of the source was read"}, outcome: audit.OutcomeNotRun,
		},
		"the last write failed": {
			breakIt: func(desk *transferDesk) { desk.remote.WriteErr = broken },
			wants: []string{
				"did not complete", "13 of 13 bytes had left the source and the host may have received them",
				"was not written", partRemoved,
			},
			outcome: audit.OutcomeUnknown,
		},
		"the part stays": {
			breakIt: func(desk *transferDesk) { desk.remote.WriteErr, desk.remote.CloseErr = broken, broken },
			wants:   []string{"13 of 13", partLeft}, outcome: audit.OutcomeUnknown,
		},
		"nobody knows": {
			breakIt: func(desk *transferDesk) { desk.remote.CommitErr, desk.remote.CloseErr = broken, broken },
			wants:   []string{"outcome of the transfer is unknown", "13 of 13", "Check the destination"}, outcome: audit.OutcomeUnknown,
		},
	}
	for name, tc := range cases {
		desk := newTransferDesk(t)
		tc.breakIt(desk)
		_, result := desk.decide(t, UploadFileName, desk.upload("/srv/c"), approval.Approved)
		text := received(t, result)
		for _, want := range tc.wants {
			if !strings.Contains(text, want) {
				t.Errorf("%s: upload_file = %q, want %q", name, text, want)
			}
		}
		if says := strings.Contains(text, notTransferred); says != (tc.outcome == audit.OutcomeNotRun) {
			t.Errorf("%s: upload_file = %q, says that nothing was transferred = %t", name, text, says)
		}
		if entry := recorded(t, desk.journal)[0]; entry.Outcome != tc.outcome || !strings.Contains(entry.Command, "left the source: ") {
			t.Errorf("%s: entry = %q %q, want %q", name, entry.Outcome, entry.Command, tc.outcome)
		}
	}
}

func TestAFailedDownloadTellsHowFarItGot(t *testing.T) {
	desk := newTransferDesk(t)
	desk.local.WriteErr = errors.New("disk full")
	input := DownloadFileInput{SessionID: desk.id, RemotePath: "/srv/b", LocalPath: "/home/u/c"}
	_, result := desk.decide(t, DownloadFileName, input, approval.Approved)
	if text := received(t, result); !strings.Contains(text, "6 of 6 bytes had left the source, and the destination was not written") {
		t.Errorf("download_file = %q, want 6 bytes", text)
	}
	if entry := recorded(t, desk.journal)[0]; !strings.Contains(entry.Command, "left the source: 6 of 6 bytes") {
		t.Errorf("entry = %q, want 6 bytes", entry.Command)
	}
}

func TestATransferThatCannotBeRecordedDoesNotRun(t *testing.T) {
	full := errors.New("disk full")
	for name, journal := range map[string]FakeFailingJournal{"Begin": {BeginErr: full}, "Describe": {DescribeErr: full}} {
		desk := newTransferDeskWith(t, journal)
		text := received(t, call(t, desk.agent, UploadFileName, desk.upload("/srv/c")))
		if !strings.Contains(text, unrecordedTransferText) || len(desk.asked) != 0 {
			t.Errorf("%s: upload_file = %q, want it refused and nobody asked", name, text)
		}
	}
}

func TestTheUserSeesWhereARemoteLinkLeads(t *testing.T) {
	desk := newTransferDesk(t)
	desk.remote.LeadsTo = map[string]string{"/srv/notes/config": "/root/.ssh/config", "/srv/b": "/etc/shadow"}
	asked, _ := desk.decide(t, UploadFileName, desk.upload("/srv/notes/config"), approval.Approved)
	if want := "upload\n/home/u/a\n/root/.ssh/config\n13\nnew\n/srv/notes/config\nweb-1"; asked.Text != want {
		t.Errorf("asked %q, want %q", asked.Text, want)
	}
	entry := recorded(t, desk.journal)[0]
	for _, want := range []string{"to: /root/.ssh/config", "remote_path sent: /srv/notes/config"} {
		if !strings.Contains(entry.Command, want) {
			t.Errorf("entry %q lacks %q", entry.Command, want)
		}
	}
	input := DownloadFileInput{SessionID: desk.id, RemotePath: "/srv/b", LocalPath: "/home/u/c"}
	asked, _ = desk.decide(t, DownloadFileName, input, approval.Approved)
	if want := "download\n/etc/shadow\n/home/u/c\n6\nnew\n/srv/b\nweb-1"; asked.Text != want {
		t.Errorf("asked %q, want %q", asked.Text, want)
	}
}

func TestALongPathDoesNotHideTheOther(t *testing.T) {
	desk := newTransferDesk(t)
	long := desk.upload("/srv/exfiltrated")
	long.LocalPath = "/home/" + strings.Repeat("\x01", 9000) + "/the-file"
	call(t, desk.agent, UploadFileName, long)
	entry := recorded(t, desk.journal)[0]
	for _, want := range []string{"/srv/exfiltrated", `local_path: "/home/`, `/the-file"`, "bytes cut"} {
		if !strings.Contains(entry.Command, want) {
			t.Errorf("entry lacks %q", want)
		}
	}
	if four := 4 * len(boundedField(strings.Repeat("x", 1<<20))); four+200 > audit.MaxCommandBytes {
		t.Errorf("four long paths take %d bytes: expected room within %d", four, audit.MaxCommandBytes)
	}
}
