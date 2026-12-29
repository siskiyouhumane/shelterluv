package shelterluv

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"
)

// DefaultBaseURL is where Shelterluv serves its API. The versioned path of
// an endpoint ("api/v1/animals") is added per request.
const DefaultBaseURL = "https://new.shelterluv.com"

// What a client is made with unless an Option says otherwise.
const (
	DefaultMaxRetries  = 4
	DefaultOpenTimeout = 15 * time.Second
	DefaultReadTimeout = 60 * time.Second
)

// ErrNoAPIKey is what New answers when the key is blank.
var ErrNoAPIKey = errors.New("shelterluv: an API key is needed (Shelterluv makes them under Configuration, Integrations, API Keys)")

// A Client reads the Shelterluv API with one API key. Keys are made in
// Shelterluv under Configuration, Integrations, API Keys, and each is scoped
// to the feeds it may read. The API is read-only, and so is the client.
//
// A Client keeps its connections open for reuse and may be used from several
// goroutines at once: make one and keep it.
type Client struct {
	key         string
	base        *url.URL
	http        *http.Client
	maxRetries  int
	readTimeout time.Duration
	userAgent   string
	logger      *slog.Logger

	// sleep waits out a rate limit or a failing server. Tests replace it so
	// that they need not wait.
	sleep func(context.Context, time.Duration) error
}

// An Option changes one setting of a client being made by New.
type Option func(*settings)

type settings struct {
	baseURL     string
	maxRetries  int
	openTimeout time.Duration
	readTimeout time.Duration
	userAgent   string
	logger      *slog.Logger
	httpClient  *http.Client
}

// WithBaseURL sets where the API is, in place of DefaultBaseURL. A path in
// it is kept, so the API can be reached through a proxy that serves it under
// one.
func WithBaseURL(baseURL string) Option {
	return func(s *settings) { s.baseURL = baseURL }
}

// WithMaxRetries sets how many times a request is sent again after a 429 or
// a passing 5xx, in place of DefaultMaxRetries. Zero never retries.
func WithMaxRetries(retries int) Option {
	return func(s *settings) { s.maxRetries = retries }
}

// WithOpenTimeout sets how long connecting to Shelterluv may take, in place
// of DefaultOpenTimeout. Zero leaves it to the operating system. It has no
// effect together with WithHTTPClient, whose client connects as it pleases.
func WithOpenTimeout(timeout time.Duration) Option {
	return func(s *settings) { s.openTimeout = timeout }
}

// WithReadTimeout sets how long the client waits for Shelterluv to send
// something, in place of DefaultReadTimeout: first the start of its answer,
// then each further piece of it. A long answer that keeps arriving is not
// cut short. Zero waits for ever, or until the context ends.
func WithReadTimeout(timeout time.Duration) Option {
	return func(s *settings) { s.readTimeout = timeout }
}

// WithUserAgent sets the User-Agent header, in place of "shelterluv-go/"
// followed by Version.
func WithUserAgent(userAgent string) Option {
	return func(s *settings) { s.userAgent = userAgent }
}

// WithLogger has the client log to logger: a line at debug level for each
// request, with its path, status and duration, and a line at warn level each
// time it waits to try one again. Neither the key nor anything Shelterluv
// answered is logged.
func WithLogger(logger *slog.Logger) Option {
	return func(s *settings) { s.logger = logger }
}

// WithHTTPClient has requests sent through client, in place of the one New
// makes: for a proxy, say, or a transport of the caller's own. The one New
// makes does not follow redirects, so that the key goes to no host but the
// one it was meant for; one given here does as it was made to.
func WithHTTPClient(client *http.Client) Option {
	return func(s *settings) { s.httpClient = client }
}

// New makes a client for the API key. It answers ErrNoAPIKey for a blank
// key, and an error for a setting that can't be used.
func New(apiKey string, options ...Option) (*Client, error) {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil, ErrNoAPIKey
	}
	if strings.ContainsFunc(apiKey, unicode.IsControl) {
		return nil, errors.New("shelterluv: the API key holds a character that can't be sent in a header")
	}

	s := settings{
		baseURL:     DefaultBaseURL,
		maxRetries:  DefaultMaxRetries,
		openTimeout: DefaultOpenTimeout,
		readTimeout: DefaultReadTimeout,
		userAgent:   "shelterluv-go/" + Version,
	}
	for _, option := range options {
		option(&s)
	}

	base, err := url.Parse(s.baseURL)
	if err != nil || base.Host == "" || (base.Scheme != "https" && base.Scheme != "http") {
		return nil, fmt.Errorf("shelterluv: the base URL must be an http or https address, which %q is not", s.baseURL)
	}
	base.RawQuery, base.Fragment = "", ""
	if base.Path == "" {
		base.Path = "/"
	}
	if s.maxRetries < 0 {
		return nil, fmt.Errorf("shelterluv: the number of retries can't be negative (%d)", s.maxRetries)
	}
	if s.httpClient == nil {
		s.httpClient = newHTTPClient(s.openTimeout)
	}
	if s.logger == nil {
		s.logger = slog.New(slog.DiscardHandler)
	}

	return &Client{
		key:         apiKey,
		base:        base,
		http:        s.httpClient,
		maxRetries:  s.maxRetries,
		readTimeout: s.readTimeout,
		userAgent:   s.userAgent,
		logger:      s.logger,
		sleep:       sleep,
	}, nil
}

func newHTTPClient(openTimeout time.Duration) *http.Client {
	dialer := &net.Dialer{Timeout: openTimeout, KeepAlive: 30 * time.Second}
	return &http.Client{
		Transport: &http.Transport{
			Proxy:               http.ProxyFromEnvironment,
			DialContext:         dialer.DialContext,
			ForceAttemptHTTP2:   true,
			TLSHandshakeTimeout: openTimeout,
			IdleConnTimeout:     90 * time.Second,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

// Get asks for an endpoint this library does not know yet, and answers the
// body Shelterluv sent, which is JSON unless Shelterluv is unwell. The path
// is relative to the base URL ("api/v1/people") and already escaped; query
// may be nil. Failures are the errors every other method answers, but a body
// that reports a failure inside a 200 is handed back as it came.
func (c *Client) Get(ctx context.Context, path string, query url.Values) ([]byte, error) {
	got, err := c.fetch(ctx, path, query)
	if err != nil {
		return nil, err
	}
	return got.body, nil
}
