package speechmodel

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/dictation"
)

// Phase is what a model on this computer is at.
//
//	if status.Phase == speechmodel.PhaseReady { offerDictation() }
type Phase string

// Phases of a model.
const (
	PhaseAbsent Phase = "absent"
	// PhasePartial means that a download ended early and can go on.
	PhasePartial     Phase = "partial"
	PhaseDownloading Phase = "downloading"
	// PhaseMeasuring means that the model is here and its speed is being measured.
	PhaseMeasuring Phase = "measuring"
	PhaseReady     Phase = "ready"
)

// Status is what there is to show about one model.
//
//	for _, status := range library.Statuses() { show(status) }
type Status struct {
	Model Model
	Phase Phase
	// Received is how many bytes of it arrived.
	Received int64
	// PhraseTime is how long a short phrase takes here, or 0 when that is not known.
	PhraseTime time.Duration
	IsInUse    bool
	// Failure is why the last step failed, or nil.
	Failure error
}

// Source sends models. *HuggingFace implements it.
//
//	var source speechmodel.Source = speechmodel.NewHuggingFace(transport)
type Source interface {
	Open(ctx context.Context, model Model, from int64) (body io.ReadCloser, start int64, err error)
}

// SpeedGauge measures how long a short phrase takes with a model. dictation.Engines
// implements it.
//
//	var gauge speechmodel.SpeedGauge = engines
type SpeedGauge interface {
	PhraseTime(ctx context.Context, model dictation.VoiceModel) (time.Duration, error)
}

// Parts are what a Library works with.
//
//	parts := speechmodel.Parts{Folder: folder, Source: source, Records: records, Gauge: engines}
type Parts struct {
	Folder  *Folder
	Source  Source
	Records *Records
	Gauge   SpeedGauge
}

// Library is the models of a catalog and what is here of them. It is safe for
// concurrent use.
//
//	library := speechmodel.NewLibrary(ctx, speechmodel.Catalog(), parts)
//	library.OnChanged(announce)
//	defer library.Close()
type Library struct {
	parts Parts
	// onChanged is set before there is anything to tell.
	onChanged func()

	running context.Context
	stop    context.CancelFunc
	working sync.WaitGroup

	// announcing keeps the listener in the order of the changes.
	announcing sync.Mutex
	mutex      sync.Mutex
	entries    []*entry
}

// entry is a model of the library. The mutex of the library guards it.
type entry struct {
	model      Model
	phase      Phase
	received   int64
	phraseTime time.Duration
	isChosen   bool
	failure    error
	// cancel ends the download in progress.
	cancel context.CancelCauseFunc
}

// NewLibrary returns the models of catalog as they are on this computer.
//
//	library := speechmodel.NewLibrary(ctx, speechmodel.Catalog(), parts)
func NewLibrary(ctx context.Context, catalog []Model, parts Parts) *Library {
	known, err := parts.Records.Read(ctx)
	if err != nil {
		slog.Error("speech_models_unreadable", "error", err.Error())
	}
	running, stop := context.WithCancel(context.Background())
	library := &Library{parts: parts, onChanged: func() {}, running: running, stop: stop}
	for _, model := range catalog {
		record := known[model.ID]
		found := &entry{model: model, phraseTime: record.PhraseTime, isChosen: record.IsChosen}
		library.look(found)
		library.entries = append(library.entries, found)
	}
	return library
}

// look reads the phase of an idle model from its files.
func (l *Library) look(found *entry) {
	found.phase, found.received = PhaseAbsent, l.parts.Folder.Received(found.model)
	if found.received > 0 {
		found.phase = PhasePartial
	}
	if l.parts.Folder.IsReady(found.model) {
		found.phase, found.received = PhaseReady, found.model.Size
	}
}

// OnChanged has listener told after every change of Statuses. Call it before the
// first download.
//
//	library.OnChanged(func() { show(library.Statuses()) })
func (l *Library) OnChanged(listener func()) { l.onChanged = listener }

// Statuses returns every model, in the order of the catalog.
//
//	statuses := library.Statuses()
func (l *Library) Statuses() []Status {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	inUse := l.inUse()
	statuses := make([]Status, 0, len(l.entries))
	for _, found := range l.entries {
		statuses = append(statuses, Status{
			Model: found.model, Phase: found.phase, Received: found.received,
			PhraseTime: found.phraseTime, IsInUse: found == inUse, Failure: found.failure,
		})
	}
	return statuses
}

// inUse returns the ready model that the user chose, or else the first ready one, or nil.
func (l *Library) inUse() *entry {
	var first *entry
	for _, found := range l.entries {
		if found.phase != PhaseReady {
			continue
		}
		if found.isChosen {
			return found
		}
		if first == nil {
			first = found
		}
	}
	return first
}

// InUse returns the model to write speech down with. The error is ErrNotDownloaded when
// there is none.
//
//	model, err := library.InUse()
func (l *Library) InUse() (dictation.VoiceModel, error) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	found := l.inUse()
	if found == nil {
		return dictation.VoiceModel{}, ErrNotDownloaded
	}
	return l.voiceModel(found.model), nil
}

func (l *Library) voiceModel(model Model) dictation.VoiceModel {
	return dictation.VoiceModel{Engine: model.Engine, Path: l.parts.Folder.Path(model)}
}

// Choose makes a downloaded model the one in use.
//
//	err := library.Choose(ctx, "whisper-large-v3-turbo-q5_0")
func (l *Library) Choose(ctx context.Context, id ID) error {
	return l.change(id, func(chosen *entry) error {
		if chosen.phase != PhaseReady {
			return fmt.Errorf("%w: %s is %s", ErrNotDownloaded, id, chosen.phase)
		}
		if err := l.parts.Records.Choose(ctx, id); err != nil {
			return err
		}
		for _, found := range l.entries {
			found.isChosen = found == chosen
		}
		return nil
	})
}

// Remove deletes a model from this computer. It can be downloaded again.
//
//	err := library.Remove("whisper-large-v3-turbo-q5_0")
func (l *Library) Remove(id ID) error {
	return l.change(id, func(found *entry) error {
		if found.isBusy() {
			return fmt.Errorf("%w: %s is %s", ErrBusy, id, found.phase)
		}
		err := l.parts.Folder.Remove(found.model)
		found.failure = nil
		l.look(found)
		return err
	})
}

func (e *entry) isBusy() bool { return e.phase == PhaseDownloading || e.phase == PhaseMeasuring }

// change lets edit alter the model with id and tells the listener, unless edit fails.
// It runs with the mutex held.
func (l *Library) change(id ID, edit func(found *entry) error) error {
	l.announcing.Lock()
	defer l.announcing.Unlock()
	if err := l.edit(id, edit); err != nil {
		return err
	}
	l.onChanged()
	return nil
}

func (l *Library) edit(id ID, edit func(found *entry) error) error {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	for _, found := range l.entries {
		if found.model.ID == id {
			return edit(found)
		}
	}
	return fmt.Errorf("%w: got %q, expected one of the catalog", ErrUnknownModel, id)
}

// Close ends the downloads and waits for them. What arrived is kept.
//
//	defer library.Close()
func (l *Library) Close() {
	l.mutex.Lock()
	l.stop()
	l.mutex.Unlock()
	l.working.Wait()
}

var errClosed = errors.New("the library is closed")
