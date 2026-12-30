package app

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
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
	Model    dictation.VoiceModel
	Err      error
	Asked    []string
	IsClosed bool
}

func (f *FakeSpeechModels) Statuses() []speechmodel.Status { return f.List }

func (f *FakeSpeechModels) InUse() (dictation.VoiceModel, error) {
	if f.Model.Path == "" {
		return f.Model, speechmodel.ErrNotDownloaded
	}
	return f.Model, nil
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

// FakeSpeechEngines has only whisper.cpp, which IsWhisperSlow or not.
type FakeSpeechEngines struct{ IsWhisperSlow bool }

func (f FakeSpeechEngines) Traits(name dictation.EngineName) dictation.Traits {
	return dictation.Traits{IsInstalled: name == dictation.WhisperCpp, Languages: []dictation.Language{"pt"}}
}

func (f FakeSpeechEngines) IsSlow(dictation.EngineName) bool { return f.IsWhisperSlow }

// FakeHostNames has one host, unless Err.
type FakeHostNames struct{ Err error }

func (f FakeHostNames) List(context.Context) ([]host.Host, error) {
	if f.Err != nil {
		return nil, f.Err
	}
	return []host.Host{{Details: host.Details{Name: "prod-01"}}}, nil
}

func TestTheStateHasTheModelsThatCanRun(t *testing.T) {
	models := &FakeSpeechModels{List: []speechmodel.Status{{
		Model: speechmodel.Model{ID: "turbo", Name: "Turbo", Version: "q5_0", Engine: dictation.WhisperCpp, Size: 574}, Phase: speechmodel.PhasePartial,
		Received: 212, PhraseTime: 1900 * time.Millisecond, IsInUse: true, Failure: &speechmodel.DroppedError{Received: 212_000_000, Reason: errors.New("reset")},
	}, {Model: speechmodel.Model{ID: "nano", Engine: dictation.TranscribeCpp}}}}
	state := NewDictationService(models, &FakeVoice{}, FakeSpeechEngines{IsWhisperSlow: true}, FakeHostNames{}).DictationState()
	if !state.IsInstalled || state.LongestSeconds != 120 || len(state.Models) != 1 {
		t.Fatalf("state = %+v, want the model of the engine that is here", state)
	}
	failure := state.Models[0].Failure
	state.Models[0].Failure = nil
	want := SpeechModelState{
		ID: "turbo", Name: "Turbo", Version: "q5_0", Phase: speechmodel.PhasePartial,
		Engine: dictation.WhisperCpp, Languages: []dictation.Language{"pt"}, IsSlow: true,
		SizeBytes: 574, ReceivedBytes: 212, PhraseMilliseconds: 1900, IsInUse: true,
	}
	if !reflect.DeepEqual(state.Models[0], want) {
		t.Errorf("model = %+v, want %+v", state.Models[0], want)
	}
	if failure == nil || failure.Code != "dictation.dropped" || failure.Params["received"] != "212" {
		t.Errorf("failure = %+v, want the coded drop", failure)
	}
}

func TestEachButtonReachesItsModel(t *testing.T) {
	models := &FakeSpeechModels{}
	service := NewDictationService(models, &FakeVoice{}, FakeSpeechEngines{}, FakeHostNames{})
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

var turboModel = dictation.VoiceModel{Engine: dictation.WhisperCpp, Path: "/turbo.bin"}

func TestADictationKnowsTheHostsAndTheModel(t *testing.T) {
	models, voice := &FakeSpeechModels{Model: turboModel}, &FakeVoice{Text: "git pull"}
	for _, hosts := range []FakeHostNames{{}, {Err: errors.New("locked")}} {
		text, err := NewDictationService(models, voice, FakeSpeechEngines{}, hosts).FinishDictation(t.Context(), "pt")
		if err != nil || text != "git pull" {
			t.Errorf("FinishDictation() = %q, %v", text, err)
		}
	}
	first := voice.Requests[0]
	if first.Model != turboModel || first.Language != "pt" || !slices.Equal(first.Names, []string{"prod-01"}) {
		t.Errorf("request = %+v", first)
	}
	if len(voice.Requests[1].Names) != 0 {
		t.Errorf("names without a database = %v, want none", voice.Requests[1].Names)
	}
}

func TestADictationWithoutAModelEndsTheRecording(t *testing.T) {
	voice := &FakeVoice{}
	_, err := NewDictationService(&FakeSpeechModels{}, voice, FakeSpeechEngines{}, FakeHostNames{}).FinishDictation(t.Context(), "pt")
	if coded, isCoded := errors.AsType[*CodedError](err); !isCoded || coded.Code != codeDictationNoModel || voice.Canceled != 1 {
		t.Errorf("FinishDictation() = %v after %d cancels", err, voice.Canceled)
	}
}

func TestTheTextSoFarLeavesTheRecordingOn(t *testing.T) {
	models, voice := &FakeSpeechModels{Model: turboModel}, &FakeVoice{Text: "git"}
	service := NewDictationService(models, voice, FakeSpeechEngines{}, FakeHostNames{})
	if text, err := service.DictationSoFar(t.Context(), "pt"); err != nil || text != "git" || voice.Requests[0].Model != turboModel {
		t.Errorf("DictationSoFar() = %q, %v with %+v", text, err, voice.Requests)
	}
	models.Model = dictation.VoiceModel{}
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
		err := NewDictationService(&FakeSpeechModels{}, &FakeVoice{Err: reason}, FakeSpeechEngines{}, FakeHostNames{}).StartDictation()
		if coded, isCoded := errors.AsType[*CodedError](err); !isCoded || coded.Code != want {
			t.Errorf("StartDictation() with %v = %v, want code %s", reason, err, want)
		}
	}
}

func TestQuittingEndsTheRecordingAndTheDownloads(t *testing.T) {
	models, voice := &FakeSpeechModels{}, &FakeVoice{}
	if err := NewDictationService(models, voice, FakeSpeechEngines{}, FakeHostNames{}).ServiceShutdown(); err != nil {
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
	if state := service.DictationState(); state.IsInstalled || len(state.Models) != 0 {
		t.Errorf("state = %+v, want no engine and no model", state)
	}
}
