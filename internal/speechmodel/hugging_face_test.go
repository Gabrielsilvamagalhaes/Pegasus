package speechmodel

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// FakeTransport answers each host with a function of its own.
type FakeTransport map[string]func(*http.Request) *http.Response

func (f FakeTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	answer, isKnown := f[request.URL.Host]
	if !isKnown {
		return nil, errors.New("unexpected host " + request.URL.Host)
	}
	return answer(request), nil
}

func answerOf(status int, body io.Reader) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(body)}
}

func redirectTo(address string) func(*http.Request) *http.Response {
	return func(*http.Request) *http.Response {
		answer := answerOf(http.StatusFound, strings.NewReader(""))
		answer.Header.Set("Location", address)
		return answer
	}
}

var remote = Model{URL: "https://huggingface.co/m.bin"}

func TestADownloadGoesOnOnlyWhereTheServerDoes(t *testing.T) {
	for _, c := range []struct {
		status      int
		from, start int64
		wantsRange  string
	}{
		{http.StatusOK, 0, 0, ""}, {http.StatusPartialContent, 7, 7, "bytes=7-"}, {http.StatusOK, 7, 0, "bytes=7-"},
	} {
		source := NewHuggingFace(FakeTransport{
			modelHost: redirectTo("https://us.aws.cdn.hf.co/x?sig=1"),
			"us.aws.cdn.hf.co": func(request *http.Request) *http.Response {
				if got := request.Header.Get("Range"); got != c.wantsRange {
					t.Errorf("Range = %q, want %q", got, c.wantsRange)
				}
				return answerOf(c.status, strings.NewReader("body"))
			},
		})
		body, start, err := source.Open(t.Context(), remote, c.from)
		if err != nil || start != c.start {
			t.Fatalf("Open(%d) = start %d, %v; want %d", c.from, start, err, c.start)
		}
		if text, err := io.ReadAll(body); err != nil || string(text) != "body" || body.Close() != nil {
			t.Errorf("body = %q, %v", text, err)
		}
	}
}

func TestARedirectAwayFromHuggingFaceIsRefused(t *testing.T) {
	for _, address := range []string{
		"http://cdn.hf.co/x", "https://example.com/x", "https://hf.co.example.com/x", "https://cdn.hf.co:8443/x", "https://me@cdn.hf.co/x",
	} {
		_, _, err := NewHuggingFace(FakeTransport{modelHost: redirectTo(address)}).Open(t.Context(), remote, 0)
		if err == nil || !strings.Contains(err.Error(), "refused a redirect") {
			t.Errorf("Open() with a redirect to %s = %v, want it refused", address, err)
		}
	}
}

func TestAnotherAnswerThanTheModelIsAnError(t *testing.T) {
	source := NewHuggingFace(FakeTransport{modelHost: func(*http.Request) *http.Response {
		return answerOf(http.StatusNotFound, strings.NewReader(""))
	}})
	if _, _, err := source.Open(t.Context(), remote, 0); !errors.Is(err, ErrRefused) {
		t.Errorf("Open() = %v, want ErrRefused", err)
	}
}

// silentBody sends nothing until the request ends.
type silentBody struct{ ctx context.Context }

func (s silentBody) Read([]byte) (int, error) {
	<-s.ctx.Done()
	return 0, s.ctx.Err()
}

func TestAServerThatStopsSendingIsGivenUp(t *testing.T) {
	source := NewHuggingFace(FakeTransport{modelHost: func(request *http.Request) *http.Response {
		return answerOf(http.StatusOK, silentBody{request.Context()})
	}})
	source.patience = 20 * time.Millisecond
	body, _, err := source.Open(t.Context(), remote, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = body.Close() }()
	if _, err := io.ReadAll(body); !errors.Is(err, ErrStalled) {
		t.Errorf("ReadAll() = %v, want ErrStalled", err)
	}
}
