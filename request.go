package shelterluv

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// How long to wait before trying again when Shelterluv names no wait of its
// own: this much longer after each try. No wait is longer than maxWait,
// whoever named it.
const (
	backOff = 5 * time.Second
	maxWait = 2 * time.Minute
)

// answer is what Shelterluv sent back to one request.
type answer struct {
	status int
	header http.Header
	body   []byte
}

func (a *answer) failure() *APIError {
	return &APIError{Status: a.status, Body: a.body, Header: a.header}
}

// fetch asks for path, an escaped path relative to the base URL, and hands
// back the answer when it is a 2xx. A 429 or a passing 5xx is waited out and
// asked again, up to the client's number of retries; the answer that
// outlasts them, like any other that is not a 2xx, comes back as an
// *APIError.
func (c *Client) fetch(ctx context.Context, path string, query url.Values) (*answer, error) {
	target := c.base.JoinPath(path)
	target.RawQuery = query.Encode()

	started := time.Now()
	for retries := 0; ; {
		got, err := c.ask(ctx, target)
		if err != nil {
			return nil, err
		}
		if retriable(got.status) && retries < c.maxRetries {
			retries++
			wait := waitFor(got.header, retries)
			c.logger.LogAttrs(ctx, slog.LevelWarn, "waiting to ask Shelterluv again",
				slog.Int("status", got.status), slog.Duration("wait", wait),
				slog.Int("retry", retries), slog.Int("max_retries", c.maxRetries))
			if err := c.sleep(ctx, wait); err != nil {
				return nil, err
			}
			continue
		}

		c.logger.LogAttrs(ctx, slog.LevelDebug, "asked Shelterluv",
			slog.String("method", http.MethodGet), slog.String("path", target.RequestURI()),
			slog.Int("status", got.status), slog.Duration("duration", time.Since(started)))
		if got.status < 200 || got.status > 299 {
			return nil, got.failure()
		}
		return got, nil
	}
}

// ask sends one request and reads the whole of its answer, whatever the
// status.
func (c *Client) ask(ctx context.Context, target *url.URL) (*answer, error) {
	// The read timeout is a watchdog on the request's own context: it is set
	// back each time something arrives, and ends the request when nothing
	// has for too long. It works the same through any http.Client, which
	// net/http's own timeouts do not: none of them bounds a stalled body.
	asking, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	var watchdog *time.Timer
	if c.readTimeout > 0 {
		watchdog = time.AfterFunc(c.readTimeout, func() { cancel(readTimeoutError(c.readTimeout)) })
		defer watchdog.Stop()
	}

	request, err := http.NewRequestWithContext(asking, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("shelterluv: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+c.key)
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", c.userAgent)

	response, err := c.http.Do(request)
	if err != nil {
		return nil, unanswered(ctx, asking, target, err)
	}
	defer response.Body.Close()
	if watchdog != nil {
		watchdog.Reset(c.readTimeout)
	}
	body, err := io.ReadAll(&watched{body: response.Body, watchdog: watchdog, patience: c.readTimeout})
	if err != nil {
		return nil, unanswered(ctx, asking, target, err)
	}
	return &answer{status: response.StatusCode, header: response.Header, body: body}, nil
}

// unanswered says why a request got no answer: the caller's context ended,
// which is the caller's own doing and is handed back as such, or Shelterluv
// could not be reached or went quiet, which is a *ConnectionError.
func unanswered(ctx, asking context.Context, target *url.URL, err error) error {
	if ctx.Err() != nil {
		return abandoned(ctx)
	}
	if cause := context.Cause(asking); cause != nil {
		err = cause
	} else if wrapped, ok := errors.AsType[*url.Error](err); ok {
		// Its text repeats the whole address, which the host says well enough.
		err = wrapped.Err
	}
	return &ConnectionError{Host: target.Host, Err: err}
}

func abandoned(ctx context.Context) error {
	return fmt.Errorf("shelterluv: stopped before Shelterluv answered: %w", ctx.Err())
}

// watched reads a body and sets the read timeout's watchdog back whenever
// some of it arrives.
type watched struct {
	body     io.Reader
	watchdog *time.Timer
	patience time.Duration
}

func (w *watched) Read(p []byte) (int, error) {
	n, err := w.body.Read(p)
	if n > 0 && w.watchdog != nil {
		w.watchdog.Reset(w.patience)
	}
	return n, err
}

// readTimeoutError is the cause of a request ended by the read timeout.
type readTimeoutError time.Duration

func (e readTimeoutError) Error() string {
	return fmt.Sprintf("nothing arrived for %s", time.Duration(e))
}

// Timeout marks the error as a timeout, as net.Error does.
func (readTimeoutError) Timeout() bool { return true }

func retriable(status int) bool {
	switch status {
	case http.StatusTooManyRequests, http.StatusInternalServerError, http.StatusBadGateway,
		http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

// waitFor is how long to wait before the given retry: the seconds Shelterluv
// named in Retry-After, or else a back-off that grows with each retry.
func waitFor(header http.Header, retry int) time.Duration {
	seconds, err := strconv.Atoi(strings.TrimSpace(header.Get("Retry-After")))
	if err != nil {
		return min(time.Duration(retry)*backOff, maxWait)
	}
	return time.Duration(min(max(seconds, 1), int(maxWait/time.Second))) * time.Second
}

func sleep(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return abandoned(ctx)
	case <-timer.C:
		return nil
	}
}
