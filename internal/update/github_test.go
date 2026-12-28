package update

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

// FakeGitHubServer answers from Pages, by address, and records what was asked. An
// address without a page is not found.
type FakeGitHubServer struct {
	Pages    map[string]*http.Response
	Requests []*http.Request
	Err      error
}

func (f *FakeGitHubServer) RoundTrip(request *http.Request) (*http.Response, error) {
	f.Requests = append(f.Requests, request)
	if f.Err != nil {
		return nil, f.Err
	}
	answer, isKnown := f.Pages[request.URL.String()]
	if !isKnown {
		answer = page(http.StatusNotFound, "{}")
	}
	answer.Request = request
	return answer, nil
}

func page(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}
}

func redirect(to string) *http.Response {
	answer := page(http.StatusFound, "")
	answer.Header.Set("Location", to)
	return answer
}

func TestTheLatestReleaseIsAskedForWithoutUserData(t *testing.T) {
	want := releaseWith(t, "0.2.0", "package")
	server := &FakeGitHubServer{Pages: map[string]*http.Response{latestURL: page(200, string(encoded(t, publish(want))))}}
	got, err := NewGitHub(server).Latest(t.Context())
	if err != nil || got != want {
		t.Fatalf("Latest() = %+v, %v, want %+v", got, err, want)
	}
	sent := server.Requests[0]
	if len(server.Requests) != 1 || sent.Method != http.MethodGet || sent.URL.RawQuery != "" || sent.Body != nil {
		t.Errorf("request = %+v, want one plain GET", sent)
	}
	if len(sent.Header) != 2 || sent.UserAgent() != "Pegasus" {
		t.Errorf("headers = %v, want the user agent and Accept alone", sent.Header)
	}
}

func TestLatestTellsNoReleaseFromAFailure(t *testing.T) {
	if _, err := NewGitHub(&FakeGitHubServer{}).Latest(t.Context()); !errors.Is(err, ErrNoRelease) {
		t.Errorf("Latest() without releases: error = %v, want ErrNoRelease", err)
	}
	for name, server := range map[string]*FakeGitHubServer{
		"rate limit": {Pages: map[string]*http.Response{latestURL: page(403, "{}")}},
		"offline":    {Err: errors.New("no route to host")},
		"too long":   {Pages: map[string]*http.Response{latestURL: page(200, strings.Repeat(" ", maxAnswerSize+1))}},
		"elsewhere":  {Pages: map[string]*http.Response{latestURL: redirect("https://example.test/")}},
	} {
		_, err := NewGitHub(server).Latest(t.Context())
		if err == nil || errors.Is(err, ErrNoRelease) || strings.Contains(err.Error(), latestURL) {
			t.Errorf("%s: Latest() error = %v, want one without the address", name, err)
		}
	}
}

func TestAPackageIsFollowedOnlyWithinGitHub(t *testing.T) {
	release := releaseWith(t, "0.2.0", "package")
	const signed = "https://release-assets.githubusercontent.com/x?sig=abc"
	for target, isFollowed := range map[string]bool{
		signed: true,
		"http://release-assets.githubusercontent.com/x":      false,
		"https://release-assets.githubusercontent.com:444/x": false,
		"https://me@release-assets.githubusercontent.com/x":  false,
		"https://githubusercontent.com.example.test/x":       false,
		"https://evilgithubusercontent.com/x":                false,
		"file:///etc/passwd":                                 false,
	} {
		server := &FakeGitHubServer{Pages: map[string]*http.Response{
			release.URL(): redirect(target), target: page(200, "package"),
		}}
		body, err := NewGitHub(server).Open(t.Context(), release)
		if (err == nil) != isFollowed {
			t.Errorf("Open() by way of %s: error = %v, want followed = %t", target, err, isFollowed)
		}
		if err != nil {
			continue
		}
		if content, _ := io.ReadAll(body); string(content) != "package" || body.Close() != nil {
			t.Errorf("content = %q", content)
		}
	}
}

func TestRedirectsEnd(t *testing.T) {
	release := releaseWith(t, "0.2.0", "package")
	server := &FakeGitHubServer{Pages: map[string]*http.Response{release.URL(): redirect(release.URL())}}
	if _, err := NewGitHub(server).Open(t.Context(), release); err == nil || len(server.Requests) > maxRedirects+1 {
		t.Errorf("Open() error = %v after %d requests", err, len(server.Requests))
	}
}

func TestAMissingPackageIsAFailure(t *testing.T) {
	if _, err := NewGitHub(&FakeGitHubServer{}).Open(t.Context(), releaseWith(t, "0.2.0", "x")); err == nil {
		t.Error("Open() of a missing package succeeded")
	}
}
