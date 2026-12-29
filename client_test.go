package shelterluv

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestAClientNeedsAKey(t *testing.T) {
	for _, key := range []string{"", " ", "\n"} {
		if _, err := New(key); !errors.Is(err, ErrNoAPIKey) {
			t.Errorf("New(%q) answered %v, want ErrNoAPIKey", key, err)
		}
	}
}

func TestAKeyThatCannotGoInAHeaderIsRefusedWithoutBeingRepeated(t *testing.T) {
	_, err := New("s3cret\nX-Injected: yes")
	if err == nil {
		t.Fatal("the key was taken")
	}
	if strings.Contains(err.Error(), "s3cret") {
		t.Errorf("the error repeats the key: %v", err)
	}
}

func TestAKeyIsSentWithoutTheSpaceAroundIt(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things", ok(object{}))
	client, err := New(" sl-key\n", WithBaseURL(shelterluv.server.URL))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := client.Get(t.Context(), "api/v1/things", nil); err != nil {
		t.Fatal(err)
	}
	equal(t, shelterluv.lastRequest().Header.Get("Authorization"), "Bearer sl-key")
}

func TestSettingsThatCannotBeUsedAreRefused(t *testing.T) {
	for name, option := range map[string]Option{
		"a base URL with no scheme":     WithBaseURL("new.shelterluv.com"),
		"a base URL of another scheme":  WithBaseURL("ftp://new.shelterluv.com"),
		"a base URL that is no address": WithBaseURL("https://"),
		"a negative number of retries":  WithMaxRetries(-1),
	} {
		if _, err := New("sl-key", option); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestAClientAsksTheRealAPIUnlessToldOtherwise(t *testing.T) {
	client, err := New("sl-key")
	if err != nil {
		t.Fatal(err)
	}
	equal(t, client.base.String(), "https://new.shelterluv.com/")
	equal(t, client.maxRetries, 4)
	equal(t, client.readTimeout, DefaultReadTimeout)
	equal(t, client.userAgent, "shelterluv-go/"+Version)
}

func TestOptionsSayWhereAndAsWhomToAsk(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things", ok(object{}))
	client, err := New("cfg-key", WithBaseURL(shelterluv.server.URL), WithUserAgent("app/1"))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := client.Get(t.Context(), "api/v1/things", nil); err != nil {
		t.Fatal(err)
	}
	request := shelterluv.lastRequest()
	equal(t, request.Header.Get("Authorization"), "Bearer cfg-key")
	equal(t, request.Header.Get("User-Agent"), "app/1")
}

func TestTheOpenTimeoutBoundsConnecting(t *testing.T) {
	client, err := New("sl-key", WithOpenTimeout(3*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	equal(t, client.http.Transport.(*http.Transport).TLSHandshakeTimeout, 3*time.Second)

	usual, err := New("sl-key")
	if err != nil {
		t.Fatal(err)
	}
	equal(t, usual.http.Transport.(*http.Transport).TLSHandshakeTimeout, DefaultOpenTimeout)
}

// roundTripper is an http.RoundTripper made of a function.
type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRequestsGoThroughAnHTTPClientOfTheCallers(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things", ok(object{}))
	passed := 0
	through := &http.Client{Transport: roundTripper(func(r *http.Request) (*http.Response, error) {
		passed++
		return http.DefaultTransport.RoundTrip(r)
	})}

	if _, err := shelterluv.client(WithHTTPClient(through)).Get(t.Context(), "api/v1/things", nil); err != nil {
		t.Fatal(err)
	}
	equal(t, passed, 1)
}

func TestALoggerSeesEachRequestAndEachRetryButNeverTheKeyOrABody(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/people?offset=2",
		status(http.StatusTooManyRequests, "slow down").with("Retry-After", "3"),
		ok(object{"people": []object{{"Lastname": "Adopter", "Email": "pat@example.com"}}}))
	var log bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&log, &slog.HandlerOptions{Level: slog.LevelDebug}))
	client, err := New("s3cret", WithBaseURL(shelterluv.server.URL), WithLogger(logger))
	if err != nil {
		t.Fatal(err)
	}
	client.sleep = func(context.Context, time.Duration) error { return nil }

	if _, err := client.Get(t.Context(), "api/v1/people", url.Values{"offset": {"2"}}); err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(strings.TrimSpace(log.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("logged %d lines, want 2:\n%s", len(lines), log.String())
	}
	for i, pattern := range []string{
		`level=WARN msg="waiting to ask Shelterluv again" status=429 wait=3s retry=1 max_retries=4$`,
		`level=DEBUG msg="asked Shelterluv" method=GET path="/api/v1/people\?offset=2" status=200 duration=\S+$`,
	} {
		if !regexp.MustCompile(pattern).MatchString(lines[i]) {
			t.Errorf("line %d is %q, want it to match %s", i+1, lines[i], pattern)
		}
	}
	for _, private := range []string{"s3cret", "Adopter", "pat@example.com", "slow down"} {
		if strings.Contains(log.String(), private) {
			t.Errorf("the log holds %q:\n%s", private, log.String())
		}
	}
}

func TestWithoutALoggerNothingIsLogged(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things", ok(object{}))
	var log bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(previous)

	if _, err := shelterluv.client().Get(t.Context(), "api/v1/things", nil); err != nil {
		t.Fatal(err)
	}
	equal(t, log.String(), "")
}
