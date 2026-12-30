package speechmodel

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
)

// Download brings a model to this computer, checks it and measures how fast it is. It
// goes on where an earlier download ended. It returns at once: Statuses tells the rest.
//
//	err := library.Download("whisper-large-v3-turbo-q5_0")
func (l *Library) Download(id ID) error {
	return l.change(id, func(found *entry) error {
		if l.running.Err() != nil {
			return errClosed
		}
		if found.isBusy() || found.phase == PhaseReady {
			return fmt.Errorf("%w: %s is %s", ErrBusy, id, found.phase)
		}
		ctx, cancel := context.WithCancelCause(l.running)
		found.phase, found.failure, found.cancel = PhaseDownloading, nil, cancel
		model := found.model
		l.working.Go(func() {
			defer cancel(nil)
			l.prepare(ctx, model)
		})
		return nil
	})
}

// Cancel ends the download of a model and forgets what arrived. It does nothing when
// there is none.
//
//	err := library.Cancel("whisper-large-v3-turbo-q5_0")
func (l *Library) Cancel(id ID) error {
	return l.edit(id, func(found *entry) error {
		if found.phase == PhaseDownloading {
			found.cancel(errCanceled)
		}
		return nil
	})
}

func (l *Library) prepare(ctx context.Context, model Model) {
	if err := l.bring(ctx, model); err != nil {
		l.settleFailure(ctx, model, err)
		return
	}
	slog.Info("speech_model_downloaded", "model", model.ID)
	_ = l.change(model.ID, func(found *entry) error {
		found.phase, found.received = PhaseMeasuring, model.Size
		return nil
	})
	l.measure(ctx, model)
}

func (l *Library) bring(ctx context.Context, model Model) error {
	received := l.parts.Folder.Received(model)
	if received > model.Size {
		received = 0
	}
	if err := l.parts.Folder.CheckSpace(model); err != nil {
		return err
	}
	if received < model.Size {
		if err := l.receive(ctx, model, received); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return l.parts.Folder.Finish(model)
}

// receive downloads from the byte from on. A body that ends early without an error is
// a dropped connection too.
func (l *Library) receive(ctx context.Context, model Model, from int64) error {
	body, start, err := l.parts.Source.Open(ctx, model, from)
	if err != nil {
		return err
	}
	defer func() { _ = body.Close() }()
	err = l.parts.Folder.Append(model, start, body, l.progressOf(model))
	received := l.parts.Folder.Received(model)
	if err == nil && received < model.Size {
		err = errors.New("the connection closed")
	}
	if err != nil {
		return &DroppedError{Received: received, Reason: err}
	}
	return nil
}

// progressOf tells of a download once for each percent.
func (l *Library) progressOf(model Model) func(received int64) {
	told := int64(-1)
	return func(received int64) {
		percent := received * 100 / model.Size
		if percent == told {
			return
		}
		told = percent
		_ = l.change(model.ID, func(found *entry) error {
			found.received = min(received, model.Size)
			return nil
		})
	}
}

func (l *Library) settleFailure(ctx context.Context, model Model, err error) {
	isCanceled := errors.Is(context.Cause(ctx), errCanceled)
	if isCanceled {
		err = l.parts.Folder.Remove(model)
	} else if ctx.Err() != nil {
		// Pegasus quits: the next start finds what arrived.
		return
	}
	if err != nil {
		slog.Warn("speech_model_not_downloaded", "model", model.ID, "error", err.Error())
	}
	_ = l.change(model.ID, func(found *entry) error {
		l.look(found)
		found.failure = err
		return nil
	})
}

// measure lets the model be used also when its speed cannot be told: the next phrase
// then says what is wrong.
func (l *Library) measure(ctx context.Context, model Model) {
	phraseTime, err := l.parts.Gauge.PhraseTime(ctx, l.parts.Folder.Path(model))
	if err != nil {
		slog.Warn("speech_model_not_measured", "model", model.ID, "error", err.Error())
	} else if err := l.parts.Records.SaveTime(ctx, model.ID, phraseTime); err != nil {
		slog.Warn("speech_model_speed_not_saved", "model", model.ID, "error", err.Error())
	}
	_ = l.change(model.ID, func(found *entry) error {
		found.phase, found.phraseTime = PhaseReady, phraseTime
		return nil
	})
}
