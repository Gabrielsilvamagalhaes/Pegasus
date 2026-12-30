package speechmodel

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	modelHost = "huggingface.co"
	// The files themselves are on other servers of theirs, which change over time.
	fileDomain = ".hf.co"
	// userAgent is the same for everybody.
	userAgent    = "Pegasus"
	maxRedirects = 5
	// patience is how long a server may stay silent.
	patience = 30 * time.Second
)

// HuggingFace downloads models from huggingface.co. It sends nothing about the user.
//
//	source := speechmodel.NewHuggingFace(http.DefaultTransport)
//	body, start, err := source.Open(ctx, model, 0)
type HuggingFace struct {
	client   *http.Client
	patience time.Duration
}

// NewHuggingFace returns the source as reached through transport.
//
//	source := speechmodel.NewHuggingFace(http.DefaultTransport)
func NewHuggingFace(transport http.RoundTripper) *HuggingFace {
	return &HuggingFace{
		client: &http.Client{Transport: transport, CheckRedirect: checkRedirect}, patience: patience,
	}
}

// checkRedirect sees the port in Host too, so another one than the usual is refused.
func checkRedirect(next *http.Request, followed []*http.Request) error {
	if len(followed) > maxRedirects {
		return fmt.Errorf("stopped after %d redirects", maxRedirects)
	}
	host := next.URL.Host
	isKnown := host == modelHost || strings.HasSuffix(host, "."+modelHost) || strings.HasSuffix(host, fileDomain)
	if next.URL.Scheme != "https" || next.URL.User != nil || !isKnown {
		return fmt.Errorf("refused a redirect to %s://%s: expected https on Hugging Face", next.URL.Scheme, host)
	}
	return nil
}

// Open starts the download of model at the byte from, or at the first one when the
// server does not go on in the middle: start tells which. The caller closes the body,
// whose reads fail with ErrStalled when nothing arrives for a while.
//
//	body, start, err := source.Open(ctx, model, 212_000_000)
func (h *HuggingFace) Open(ctx context.Context, model Model, from int64) (body io.ReadCloser, start int64, err error) {
	ctx, cancel := context.WithCancelCause(ctx)
	watch := time.AfterFunc(h.patience, func() { cancel(ErrStalled) })
	answer, err := h.get(ctx, model.URL, from)
	if err != nil {
		watch.Stop()
		cancel(nil)
		return nil, 0, err
	}
	watched := &watchedBody{ReadCloser: answer.Body, ctx: ctx, cancel: cancel, watch: watch, patience: h.patience}
	switch answer.StatusCode {
	case http.StatusOK:
		return watched, 0, nil
	case http.StatusPartialContent:
		return watched, from, nil
	}
	return nil, 0, errors.Join(fmt.Errorf("%w: got status %d, expected 200 or 206", ErrRefused, answer.StatusCode), watched.Close())
}

func (h *HuggingFace) get(ctx context.Context, address string, from int64) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, fmt.Errorf("prepare the download: %w", err)
	}
	request.Header.Set("User-Agent", userAgent)
	if from > 0 {
		request.Header.Set("Range", fmt.Sprintf("bytes=%d-", from))
	}
	answer, err := h.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("reach %s: %w", modelHost, causeOf(ctx, withoutAddress(err)))
	}
	return answer, nil
}

// withoutAddress drops the address from the error: after a redirect it holds the
// signature of the download.
func withoutAddress(err error) error {
	if failed, isURL := errors.AsType[*url.Error](err); isURL {
		return failed.Err
	}
	return err
}

// causeOf tells why ctx ended, when that is what err is about.
func causeOf(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	return err
}

// watchedBody ends a download whose server stopped sending.
type watchedBody struct {
	io.ReadCloser
	ctx      context.Context
	cancel   context.CancelCauseFunc
	watch    *time.Timer
	patience time.Duration
}

func (w *watchedBody) Read(chunk []byte) (int, error) {
	w.watch.Reset(w.patience)
	count, err := w.ReadCloser.Read(chunk)
	if err != nil && !errors.Is(err, io.EOF) {
		err = causeOf(w.ctx, err)
	}
	return count, err
}

func (w *watchedBody) Close() error {
	w.watch.Stop()
	defer w.cancel(nil)
	return w.ReadCloser.Close()
}
