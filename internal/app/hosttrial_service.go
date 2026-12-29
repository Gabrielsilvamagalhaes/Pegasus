package app

import (
	"context"
	"errors"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// Failure codes of a connection test, translated under errors in
// locales/en/hosttrial.json. What the server or the key says keeps the code it
// has when a session is opened.
const (
	codeTrialPasswordMissing   ErrorCode = "hosttrial.password_missing"
	codeTrialPassphraseMissing ErrorCode = "hosttrial.passphrase_missing"
)

// hostTrials is the part of session.HostTrials this service uses.
type hostTrials interface {
	Try(ctx context.Context, candidate session.HostCandidate) error
}

// HostTrialService lets the user test a host in the form, before saving it.
//
//	service := NewHostTrialService(session.NewHostTrials(dialer, hosts, files, secrets))
type HostTrialService struct {
	trials hostTrials
}

// NewHostTrialService returns the service over trials.
//
//	application.NewService(NewHostTrialService(deps.hostTrials))
func NewHostTrialService(trials hostTrials) *HostTrialService {
	return &HostTrialService{trials: trials}
}

// TryHost logs in to the candidate and leaves. The frontend stops it by
// cancelling the call.
//
//	err := service.TryHost(ctx, candidate)
func (h *HostTrialService) TryHost(ctx context.Context, candidate session.HostCandidate) error {
	if err := h.trials.Try(ctx, candidate); err != nil {
		return codeError(err, trialFailureCode)
	}
	return nil
}

func trialFailureCode(err error) ErrorCode {
	switch {
	case errors.Is(err, session.ErrNoTrialPassword):
		return codeTrialPasswordMissing
	case errors.Is(err, session.ErrNoTrialPassphrase):
		return codeTrialPassphraseMissing
	default:
		return terminalFailureCode(err)
	}
}
