package app

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/dictation"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/speechmodel"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

// FakeSpeechModels has the models of List and fails with Err.
type FakeSpeechModels struct {
	List     []speechmodel.Status
	Path     string
	Err      error
	Asked    []string
	IsClosed bool
}

func (f *FakeSpeechModels) Statuses() []speechmodel.Status { return f.List }

func (f *FakeSpeechModels) PathInUse() (string, error) {
	if f.Path == "" {
		return "", speechmodel.ErrNotDownloaded
	}
	return f.Path, nil
}

func (f *FakeSpeechModels) note(what string, id speechmodel.ID) error {
	f.Asked = append(f.Asked, what+" "+string(id))
	return f.Err
}

func (f *FakeSpeechModels) Download(id speechmodel.ID) error { return f.note("download", id) }
func (f *FakeSpeechModels) Cancel(id speechmodel.ID) error   { return f.note("cancel", id) }
func (f *FakeSpeechModels) Remove(id speechmodel.ID) error   { return f.note("remove", id) }
func (f *FakeSpeechModels) Choose(_ context.Context, id speechmodel.ID) error {
	return f.note("use", id)
}
func (f *FakeSpeechModels) Close() { f.IsClosed = true }

// FakeVoice says Text, or fails with Err.
type FakeVoice struct {
	Text     string
	Err      error
	Requests []dictation.Request
	Canceled int
}

func (f *FakeVoice) Start() error { return f.Err }

func (f *FakeVoice) Finish(_ context.Context, request dictation.Request) (string, error) {
	f.Requests = append(f.Requests, request)
	return f.Text, f.Err
}

func (f *FakeVoice) SoFar(ctx context.Context, request dictation.Request) (string, error) {
	return f.Finish(ctx, request)
}

func (f *FakeVoice) Cancel() { f.Canceled++ }

// FakeSpeechEngine is installed, with or without a graphics card.
type FakeSpeechEngine struct {
	HasCard bool
	Probes  int
}

func (f *FakeSpeechEngine) IsInstalled() bool { return true }

func (f *FakeSpeechEngine) HasGraphicsCard(context.Context) bool {
	f.Probes++
	return f.HasCard
}

// FakeHostNames has one host, unless Err.
type FakeHostNames struct{ Err error }

func (f FakeHostNames) List(context.Context) ([]host.Host, error) {
	if f.Err != nil {
		return nil, f.Err
	}
	return []host.Host{{Details: host.Details{Name: "prod-01"}}}, nil
}

func TestTheStateHasEveryModel(t *testing.T) {
	models := &FakeSpeechModels{List: []speechmodel.Status{{
		Model: speechmodel.Model{ID: "turbo", Name: "Turbo", Version: "q5_0", Size: 574}, Phase: speechmodel.PhasePartial,
		Received: 212, PhraseTime: 1900 * time.Millisecond, IsInUse: true, Failure: &speechmodel.DroppedError{Received: 212_000_000, Reason: errors.New("reset")},
	}}}
	engine := &FakeSpeechEngine{HasCard: true}
	service := NewDictationService(models, &FakeVoice{}, engine, FakeHostNames{})
	service.DictationState()
	state := service.DictationState()
	if !state.IsInstalled || !state.HasGraphicsCard || engine.Probes != 1 || state.LongestSeconds != 120 || len(state.Languages) == 0 {
		t.Errorf("state = %+v after %d probes, want a graphics card found with one", state, engine.Probes)
	}
	failure := state.Models[0].Failure
	state.Models[0].Failure = nil
	want := SpeechModelState{
		ID: "turbo", Name: "Turbo", Version: "q5_0", Phase: speechmodel.PhasePartial,
		SizeBytes: 574, ReceivedBytes: 212, PhraseMilliseconds: 1900, IsInUse: true,
	}
	if state.Models[0] != want {
		t.Errorf("model = %+v, want %+v", state.Models[0], want)
	}
	if failure == nil || failure.Code != "dictation.dropped" || failure.Params["received"] != "212" {
		t.Errorf("failure = %+v, want the coded drop", failure)
	}
}

func TestEachButtonReachesItsModel(t *testing.T) {
	models := &FakeSpeechModels{}
	service := NewDictationService(models, &FakeVoice{}, &FakeSpeechEngine{}, FakeHostNames{})
	calls := func() []error {
		return []error{
			service.DownloadSpeechModel("a"), service.CancelSpeechModelDownload("b"),
			service.RemoveSpeechModel("c"), service.UseSpeechModel(t.Context(), "d"),
		}
	}
	if err := errors.Join(calls()...); err != nil {
		t.Fatalf("calls = %v", err)
	}
	if want := []string{"download a", "cancel b", "remove c", "use d"}; !slices.Equal(models.Asked, want) {
		t.Errorf("asked = %v, want %v", models.Asked, want)
	}
	models.Err = speechmodel.ErrBusy
	for _, err := range calls() {
		if coded, isCoded := errors.AsType[*CodedError](err); !isCoded || coded.Code != codeDictationFailure {
			t.Errorf("a refused call = %v, want code %s", err, codeDictationFailure)
		}
	}
}

func TestADictationKnowsTheHostsAndTheModel(t *testing.T) {
	models, voice := &FakeSpeechModels{Path: "/turbo.bin"}, &FakeVoice{Text: "git pull"}
	for _, hosts := range []FakeHostNames{{}, {Err: errors.New("locked")}} {
		text, err := NewDictationService(models, voice, &FakeSpeechEngine{}, hosts).FinishDictation(t.Context(), "pt")
		if err != nil || text != "git pull" {
			t.Errorf("FinishDictation() = %q, %v", text, err)
		}
	}
	first := voice.Requests[0]
	if first.ModelPath != "/turbo.bin" || first.Language != "pt" || !slices.Equal(first.Names, []string{"prod-01"}) {
		t.Errorf("request = %+v", first)
	}
	if len(voice.Requests[1].Names) != 0 {
		t.Errorf("names without a database = %v, want none", voice.Requests[1].Names)
	}
}

func TestADictationWithoutAModelEndsTheRecording(t *testing.T) {
	voice := &FakeVoice{}
	_, err := NewDictationService(&FakeSpeechModels{}, voice, &FakeSpeechEngine{}, FakeHostNames{}).FinishDictation(t.Context(), "pt")
	if coded, isCoded := errors.AsType[*CodedError](err); !isCoded || coded.Code != codeDictationNoModel || voice.Canceled != 1 {
		t.Errorf("FinishDictation() = %v after %d cancels", err, voice.Canceled)
	}
}

func TestTheTextSoFarLeavesTheRecordingOn(t *testing.T) {
	models, voice := &FakeSpeechModels{Path: "/turbo.bin"}, &FakeVoice{Text: "git"}
	service := NewDictationService(models, voice, &FakeSpeechEngine{}, FakeHostNames{})
	if text, err := service.DictationSoFar(t.Context(), "pt"); err != nil || text != "git" || voice.Requests[0].ModelPath != "/turbo.bin" {
		t.Errorf("DictationSoFar() = %q, %v with %+v", text, err, voice.Requests)
	}
	models.Path = ""
	_, err := service.DictationSoFar(t.Context(), "pt")
	if coded, isCoded := errors.AsType[*CodedError](err); !isCoded || coded.Code != codeDictationNoModel || voice.Canceled != 0 {
		t.Errorf("DictationSoFar() without a model = %v after %d cancels", err, voice.Canceled)
	}
}

func TestDictationFailuresAreCoded(t *testing.T) {
	for reason, want := range map[error]ErrorCode{
		dictation.ErrNoMicrophone: codeDictationNoMicrophone, dictation.ErrNoRecorder: codeDictationNoRecorder,
		dictation.ErrHeardNothing: codeDictationHeardNothing, dictation.ErrCanceled: codeDictationCanceled,
		dictation.ErrNoEngine: codeDictationNoEngine, speechmodel.ErrMismatch: codeDictationMismatch,
		errors.New("odd"): codeDictationFailure,
	} {
		err := NewDictationService(&FakeSpeechModels{}, &FakeVoice{Err: reason}, &FakeSpeechEngine{}, FakeHostNames{}).StartDictation()
		if coded, isCoded := errors.AsType[*CodedError](err); !isCoded || coded.Code != want {
			t.Errorf("StartDictation() with %v = %v, want code %s", reason, err, want)
		}
	}
}

func TestQuittingEndsTheRecordingAndTheDownloads(t *testing.T) {
	models, voice := &FakeSpeechModels{}, &FakeVoice{}
	if err := NewDictationService(models, voice, &FakeSpeechEngine{}, FakeHostNames{}).ServiceShutdown(); err != nil {
		t.Fatal(err)
	}
	if voice.Canceled != 1 || !models.IsClosed {
		t.Errorf("canceled %d times, closed %t; want both ended", voice.Canceled, models.IsClosed)
	}
}

func TestTheDictationIsComposedWithoutAnEngine(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	database := sqlitedb.New(filepath.Join(t.TempDir(), "a.db"), speechmodel.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	service := composeDictation(FakeHostNames{}, database, "/nowhere/bin/pegasus", (&FakeEmitter{}).emit)
	t.Cleanup(func() { _ = service.ServiceShutdown() })
	if state := service.DictationState(); state.IsInstalled || state.HasGraphicsCard || len(state.Models) != 1 {
		t.Errorf("state = %+v, want one model and no engine", state)
	}
}
