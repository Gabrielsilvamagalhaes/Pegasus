package app

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/dictation"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/speechmodel"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/update"
)

const (
	// dictationChanged says that DictationState would answer something else. It has no
	// data, as "update:changed".
	dictationChanged = "dictation:changed"
	// dictationLevel carries how loud the voice is, from 0 to 1.
	dictationLevel = "dictation:level"
)

func registerDictationEvents() {
	application.RegisterEvent[application.Void](dictationChanged)
	application.RegisterEvent[float64](dictationLevel)
}

// DictationState is what the interface shows about dictation.
//
//	DictationState{IsInstalled: true, HasGraphicsCard: true, LongestSeconds: 120}
type DictationState struct {
	// IsInstalled tells whether this build came with whisper.cpp.
	IsInstalled bool `json:"isInstalled"`
	// HasGraphicsCard is false where the processor has to do it all, which is slow.
	HasGraphicsCard bool                 `json:"hasGraphicsCard"`
	Languages       []dictation.Language `json:"languages"`
	// LongestSeconds is how long Pegasus listens at most.
	LongestSeconds int                `json:"longestSeconds"`
	Models         []SpeechModelState `json:"models"`
}

// SpeechModelState is one model that can be downloaded.
//
//	SpeechModelState{Name: "Whisper large-v3-turbo", Phase: speechmodel.PhaseReady, IsInUse: true}
type SpeechModelState struct {
	ID            speechmodel.ID    `json:"id"`
	Name          string            `json:"name"`
	Version       string            `json:"version"`
	Phase         speechmodel.Phase `json:"phase"`
	SizeBytes     int64             `json:"sizeBytes"`
	ReceivedBytes int64             `json:"receivedBytes"`
	// PhraseMilliseconds is how long a short phrase takes here, or 0 when unknown.
	PhraseMilliseconds int64       `json:"phraseMilliseconds"`
	IsInUse            bool        `json:"isInUse"`
	Failure            *CodedError `json:"failure"`
}

// speechModels is the part of speechmodel.Library this service uses.
type speechModels interface {
	Statuses() []speechmodel.Status
	PathInUse() (string, error)
	Download(id speechmodel.ID) error
	Cancel(id speechmodel.ID) error
	Remove(id speechmodel.ID) error
	Choose(ctx context.Context, id speechmodel.ID) error
	Close()
}

// voiceDictation is the part of dictation.Dictation this service uses.
type voiceDictation interface {
	Start() error
	SoFar(ctx context.Context, request dictation.Request) (string, error)
	Finish(ctx context.Context, request dictation.Request) (string, error)
	Cancel()
}

// speechEngine is the part of dictation.Whisper this service uses.
type speechEngine interface {
	IsInstalled() bool
	HasGraphicsCard(ctx context.Context) bool
}

// hostNames lists the hosts whose names the user may say.
type hostNames interface {
	List(ctx context.Context) ([]host.Host, error)
}

// DictationService lets the user speak to the chat. Only the interface calls it: no
// tool of the agent reaches the microphone.
//
//	service := NewDictationService(library, voice, whisper, deps.hosts)
type DictationService struct {
	models speechModels
	voice  voiceDictation
	engine speechEngine
	hosts  hostNames
	// hasGraphicsCard starts the engine once.
	hasGraphicsCard func() bool
}

// NewDictationService returns the service.
//
//	application.NewService(NewDictationService(library, voice, whisper, deps.hosts))
func NewDictationService(models speechModels, voice voiceDictation, engine speechEngine, hosts hostNames) *DictationService {
	return &DictationService{
		models: models, voice: voice, engine: engine, hosts: hosts,
		hasGraphicsCard: sync.OnceValue(func() bool { return engine.HasGraphicsCard(context.Background()) }),
	}
}

// composeDictation keeps the models beside the database. executable is the path of this
// process, and emit is (*application.EventManager).Emit, whose data is untyped.
func composeDictation(
	hosts hostNames, database speechmodel.Database, executable string, emit func(name string, data ...any) bool,
) *DictationService {
	whisper := dictation.FindWhisper(executable)
	models := speechmodel.NewLibrary(context.Background(), speechmodel.Catalog(), speechmodel.Parts{
		Folder:  speechmodel.NewFolder(filepath.Join(filepath.Dir(sqlitedb.DefaultPath()), "models")),
		Source:  speechmodel.NewHuggingFace(update.NewTransport()),
		Records: speechmodel.NewRecords(database), Gauge: whisper,
	})
	models.OnChanged(func() { emit(dictationChanged) })
	voice := dictation.New(dictation.SystemMicrophone{}, whisper, func(level float64) { emit(dictationLevel, level) })
	return NewDictationService(models, voice, whisper, hosts)
}

// ServiceShutdown ends the downloads and the recording. Wails calls it.
//
//	err := service.ServiceShutdown()
func (d *DictationService) ServiceShutdown() error {
	d.voice.Cancel()
	d.models.Close()
	return nil
}

// DictationState returns what there is to show now. A "dictation:changed" event follows
// every change of a model.
//
//	state := service.DictationState()
func (d *DictationService) DictationState() DictationState {
	state := DictationState{
		IsInstalled: d.engine.IsInstalled(), Languages: dictation.Languages(),
		LongestSeconds: int(dictation.LongestRecording.Seconds()),
	}
	state.HasGraphicsCard = state.IsInstalled && d.hasGraphicsCard()
	for _, status := range d.models.Statuses() {
		state.Models = append(state.Models, speechModelState(status))
	}
	return state
}

func speechModelState(status speechmodel.Status) SpeechModelState {
	state := SpeechModelState{
		ID: status.Model.ID, Name: status.Model.Name, Version: status.Model.Version, Phase: status.Phase,
		SizeBytes: status.Model.Size, ReceivedBytes: status.Received,
		PhraseMilliseconds: status.PhraseTime.Milliseconds(), IsInUse: status.IsInUse,
	}
	if status.Failure != nil {
		state.Failure = codeError(status.Failure, dictationFailureCode)
	}
	return state
}

// DownloadSpeechModel starts or goes on with a download. It returns at once, and
// DictationState tells how it goes.
//
//	err := service.DownloadSpeechModel("whisper-large-v3-turbo-q5_0")
func (d *DictationService) DownloadSpeechModel(id speechmodel.ID) error {
	return codedDictationError(d.models.Download(id))
}

// CancelSpeechModelDownload stops a download and forgets what arrived.
//
//	err := service.CancelSpeechModelDownload("whisper-large-v3-turbo-q5_0")
func (d *DictationService) CancelSpeechModelDownload(id speechmodel.ID) error {
	return codedDictationError(d.models.Cancel(id))
}

// RemoveSpeechModel deletes a model from this computer.
//
//	err := service.RemoveSpeechModel("whisper-large-v3-turbo-q5_0")
func (d *DictationService) RemoveSpeechModel(id speechmodel.ID) error {
	return codedDictationError(d.models.Remove(id))
}

// UseSpeechModel makes a downloaded model the one that writes speech down.
//
//	err := service.UseSpeechModel(ctx, "whisper-large-v3-turbo-q5_0")
func (d *DictationService) UseSpeechModel(ctx context.Context, id speechmodel.ID) error {
	return codedDictationError(d.models.Choose(ctx, id))
}

// StartDictation listens to the microphone. "dictation:level" events follow.
//
//	err := service.StartDictation()
func (d *DictationService) StartDictation() error {
	return codedDictationError(d.voice.Start())
}

// FinishDictation stops to listen and returns what was said in language. It sends
// nothing to the agent.
//
//	text, err := service.FinishDictation(ctx, "pt")
func (d *DictationService) FinishDictation(ctx context.Context, language dictation.Language) (string, error) {
	request, err := d.dictationRequest(ctx, language)
	if err != nil {
		d.voice.Cancel()
		return "", codedDictationError(err)
	}
	text, err := d.voice.Finish(ctx, request)
	return text, codedDictationError(err)
}

// DictationSoFar returns what was said until now and goes on listening. The last words
// may be others the next time.
//
//	text, err := service.DictationSoFar(ctx, "pt")
func (d *DictationService) DictationSoFar(ctx context.Context, language dictation.Language) (string, error) {
	request, err := d.dictationRequest(ctx, language)
	if err != nil {
		return "", codedDictationError(err)
	}
	text, err := d.voice.SoFar(ctx, request)
	return text, codedDictationError(err)
}

func (d *DictationService) dictationRequest(ctx context.Context, language dictation.Language) (dictation.Request, error) {
	path, err := d.models.PathInUse()
	if err != nil {
		return dictation.Request{}, err
	}
	return dictation.Request{ModelPath: path, Language: language, Names: d.spokenNames(ctx)}, nil
}

// spokenNames helps to write the names of the hosts. Without them the rest still works.
func (d *DictationService) spokenNames(ctx context.Context) []string {
	saved, err := d.hosts.List(ctx)
	if err != nil {
		slog.Warn("dictation_host_names_unread", "error", err.Error())
	}
	names := make([]string, 0, len(saved))
	for _, known := range saved {
		names = append(names, known.Name)
	}
	return names
}

// CancelDictation drops what was said, also while it is being written down.
//
//	service.CancelDictation()
func (d *DictationService) CancelDictation() { d.voice.Cancel() }

func codedDictationError(err error) error {
	if err == nil {
		return nil
	}
	return codeError(err, dictationFailureCode)
}

// Failures of the dictation, translated under errors in locales/en/dictation.json. A
// dropped download and a full disk bring their own codes.
const (
	codeDictationNoMicrophone ErrorCode = "dictation.no_microphone"
	codeDictationNoRecorder   ErrorCode = "dictation.no_recorder"
	codeDictationHeardNothing ErrorCode = "dictation.heard_nothing"
	codeDictationCanceled     ErrorCode = "dictation.canceled"
	codeDictationNoEngine     ErrorCode = "dictation.no_engine"
	codeDictationNoModel      ErrorCode = "dictation.no_model"
	codeDictationMismatch     ErrorCode = "dictation.model_mismatch"
	codeDictationFailure      ErrorCode = "dictation.unknown"
)

func dictationFailureCode(err error) ErrorCode {
	for _, known := range []struct {
		reason error
		code   ErrorCode
	}{
		{dictation.ErrNoMicrophone, codeDictationNoMicrophone},
		{dictation.ErrNoRecorder, codeDictationNoRecorder},
		{dictation.ErrHeardNothing, codeDictationHeardNothing},
		{dictation.ErrCanceled, codeDictationCanceled},
		{dictation.ErrNoEngine, codeDictationNoEngine},
		{speechmodel.ErrNotDownloaded, codeDictationNoModel},
		{speechmodel.ErrMismatch, codeDictationMismatch},
	} {
		if errors.Is(err, known.reason) {
			return known.code
		}
	}
	return codeDictationFailure
}
