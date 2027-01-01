package update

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
	apiHost       = "api.github.com"
	downloadHost  = "github.com"
	contentDomain = ".githubusercontent.com"
	releasesURL   = "https://" + apiHost + "/repos/" + repository + "/releases"
	latestURL     = releasesURL + "/latest"
	// newsURL asks for the same number of releases whatever version runs.
	newsURL = releasesURL + "?per_page=30"
	// userAgent is the same for everybody: GitHub refuses a request without one.
	userAgent = "Pegasus"
	// maxAnswerSize leaves room for release notes, which GitHub limits to 125,000
	// characters.
	maxAnswerSize  = 1 << 20
	maxRedirects   = 5
	headerPatience = 30 * time.Second
)

// ErrNoRelease means that the repository has no final release yet.
//
//	if errors.Is(err, update.ErrNoRelease) { return nil }
var ErrNoRelease = errors.New("no final release published")

// GitHub reads the releases of Pegasus. It sends nothing about the user.
//
//	github := update.NewGitHub(update.NewTransport())
//	release, err := github.Latest(ctx)
type GitHub struct {
	api      *http.Client
	download *http.Client
}

// NewTransport returns the network access of the application, which follows the
// proxy settings of the system.
//
//	github := update.NewGitHub(update.NewTransport())
func NewTransport() http.RoundTripper {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = headerPatience
	return transport
}

// NewGitHub returns the releases as read through transport.
//
//	github := update.NewGitHub(update.NewTransport())
func NewGitHub(transport http.RoundTripper) *GitHub {
	return &GitHub{
		api:      &http.Client{Transport: transport, CheckRedirect: redirectsWithin(isAPIHost)},
		download: &http.Client{Transport: transport, CheckRedirect: redirectsWithin(isDownloadHost)},
	}
}

func isAPIHost(host string) bool { return host == apiHost }

func isDownloadHost(host string) bool {
	return host == downloadHost || strings.HasSuffix(host, contentDomain)
}

// redirectsWithin follows a redirect only over https to a host that isAllowed.
// Host still has the port, so another port than the usual one is refused too.
func redirectsWithin(isAllowed func(host string) bool) func(*http.Request, []*http.Request) error {
	return func(next *http.Request, followed []*http.Request) error {
		if len(followed) > maxRedirects {
			return fmt.Errorf("stopped after %d redirects", maxRedirects)
		}
		if next.URL.Scheme != "https" || next.URL.User != nil || !isAllowed(next.URL.Host) {
			return fmt.Errorf("refused a redirect to %s://%s: expected https on GitHub", next.URL.Scheme, next.URL.Host)
		}
		return nil
	}
}

// Latest returns the newest final release. GitHub leaves drafts and pre-releases
// out of this address.
//
//	release, err := github.Latest(ctx)
func (g *GitHub) Latest(ctx context.Context) (Release, error) {
	body, err := g.ask(ctx, latestURL)
	if err != nil {
		return Release{}, err
	}
	return readRelease(body)
}

// News returns what the last final releases brought the users, without those that say
// nothing about it.
//
//	news, err := github.News(ctx)
func (g *GitHub) News(ctx context.Context) ([]VersionNews, error) {
	body, err := g.ask(ctx, newsURL)
	if err != nil {
		return nil, err
	}
	return readNews(body)
}

func (g *GitHub) ask(ctx context.Context, address string) ([]byte, error) {
	answer, err := get(ctx, g.api, address, "application/vnd.github+json")
	if err != nil {
		return nil, err
	}
	defer func() { _ = answer.Body.Close() }()
	if answer.StatusCode == http.StatusNotFound {
		return nil, ErrNoRelease
	}
	if answer.StatusCode != http.StatusOK {
		return nil, unexpectedStatus(answer)
	}
	body, err := io.ReadAll(io.LimitReader(answer.Body, maxAnswerSize+1))
	if err != nil {
		return nil, fmt.Errorf("read the answer of GitHub: %w", err)
	}
	if len(body) > maxAnswerSize {
		return nil, fmt.Errorf("%w: an answer over %d bytes", ErrInvalidRelease, maxAnswerSize)
	}
	return body, nil
}

// Open starts the download of the package. The caller closes it.
//
//	body, err := github.Open(ctx, release)
func (g *GitHub) Open(ctx context.Context, release Release) (io.ReadCloser, error) {
	answer, err := get(ctx, g.download, release.URL(), "application/octet-stream")
	if err != nil {
		return nil, err
	}
	if answer.StatusCode != http.StatusOK {
		return nil, errors.Join(unexpectedStatus(answer), answer.Body.Close())
	}
	return answer.Body, nil
}

func get(ctx context.Context, client *http.Client, address, accept string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, fmt.Errorf("prepare the request to GitHub: %w", err)
	}
	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("Accept", accept)
	answer, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("reach GitHub: %w", withoutAddress(err))
	}
	return answer, nil
}

// withoutAddress drops the address from the error: after a redirect it is
// hundreds of characters long and holds the signature of the download.
func withoutAddress(err error) error {
	if failed, isURL := errors.AsType[*url.Error](err); isURL {
		return failed.Err
	}
	return err
}

func unexpectedStatus(answer *http.Response) error {
	return fmt.Errorf("GitHub answered %d, expected %d", answer.StatusCode, http.StatusOK)
}
