package shelterluv

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// things is a path that stands for any endpoint.
const things = "api/v1/things"

func TestGetSendsTheKeyAndAnswersTheBody(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things", ok(object{"ok": true}))

	body, err := shelterluv.client().Get(t.Context(), things, nil)
	if err != nil {
		t.Fatal(err)
	}

	equal(t, string(body), `{"ok":true}`)
	request := shelterluv.lastRequest()
	equal(t, request.Method, http.MethodGet)
	equal(t, request.Header.Get("Authorization"), "Bearer sl-key")
	equal(t, request.Header.Get("Accept"), "application/json")
	equal(t, request.Header.Get("User-Agent"), "shelterluv-go/"+Version)
}

func TestGetEncodesItsQuery(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things?limit=2&q=a+b", ok([]any{}))

	if _, err := shelterluv.client().Get(t.Context(), things, url.Values{"limit": {"2"}, "q": {"a b"}}); err != nil {
		t.Fatal(err)
	}
}

func TestPathsAreJoinedOntoTheBaseWithOrWithoutSlashes(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things/7", ok(object{}))

	for _, base := range []string{shelterluv.server.URL, shelterluv.server.URL + "/"} {
		for _, path := range []string{"api/v1/things/7", "/api/v1/things/7"} {
			if _, err := shelterluv.client(WithBaseURL(base)).Get(t.Context(), path, nil); err != nil {
				t.Errorf("%s joined to %s: %v", path, base, err)
			}
		}
	}
	same(t, shelterluv.asked(), []string{"/api/v1/things/7", "/api/v1/things/7", "/api/v1/things/7", "/api/v1/things/7"})
}

func TestABaseURLWithAPathKeepsIt(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/shelterluv/api/v1/things", ok(object{}))

	client := shelterluv.client(WithBaseURL(shelterluv.server.URL + "/shelterluv"))
	if _, err := client.Get(t.Context(), things, nil); err != nil {
		t.Fatal(err)
	}
}

func TestAnEmptyAnswerIsAnEmptyBody(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things", status(http.StatusNoContent, ""))

	body, err := shelterluv.client().Get(t.Context(), things, nil)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, len(body), 0)
}

func TestGetHandsBackAFailureReportedInsideA200(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things", ok(object{"success": 0, "error_message": "Nope"}))

	body, err := shelterluv.client().Get(t.Context(), things, nil)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, string(body), `{"error_message":"Nope","success":0}`)
}

func TestWaitsAsLongAsRetryAfterSaysWhenRateLimitedThenSucceeds(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things",
		status(http.StatusTooManyRequests, "").with("Retry-After", "7"), ok(object{"ok": true}))

	body, err := shelterluv.client().Get(t.Context(), things, nil)
	if err != nil {
		t.Fatal(err)
	}

	equal(t, string(body), `{"ok":true}`)
	same(t, shelterluv.sleeps, []time.Duration{7 * time.Second})
}

func TestBacksOffFurtherEachTimeWithoutRetryAfter(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things",
		status(http.StatusServiceUnavailable, ""), status(http.StatusBadGateway, ""), ok(object{}))

	if _, err := shelterluv.client().Get(t.Context(), things, nil); err != nil {
		t.Fatal(err)
	}
	same(t, shelterluv.sleeps, []time.Duration{5 * time.Second, 10 * time.Second})
}

func TestNeverWaitsLongerThanTheCapOrLessThanASecond(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things",
		status(http.StatusTooManyRequests, "").with("Retry-After", "86400"),
		status(http.StatusTooManyRequests, "").with("Retry-After", "0"),
		status(http.StatusTooManyRequests, "").with("Retry-After", "-5"),
		ok(object{}))

	if _, err := shelterluv.client().Get(t.Context(), things, nil); err != nil {
		t.Fatal(err)
	}
	same(t, shelterluv.sleeps, []time.Duration{2 * time.Minute, time.Second, time.Second})
}

func TestARetryAfterThatIsNoNumberOfSecondsFallsBackToTheBackOff(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things",
		status(http.StatusTooManyRequests, "").with("Retry-After", "Fri, 01 Jan 2027 00:00:00 GMT"), ok(object{}))

	if _, err := shelterluv.client().Get(t.Context(), things, nil); err != nil {
		t.Fatal(err)
	}
	same(t, shelterluv.sleeps, []time.Duration{5 * time.Second})
}

func TestGivesUpOnRateLimitingAfterTheRetries(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things", status(http.StatusTooManyRequests, "").with("Retry-After", "1"))

	_, err := shelterluv.client(WithMaxRetries(2)).Get(t.Context(), things, nil)

	if !errors.Is(err, ErrRateLimited) || !errors.Is(err, ErrClient) {
		t.Fatalf("got %v, want a rate limit", err)
	}
	failed, _ := errors.AsType[*APIError](err)
	equal(t, failed.Status, 429)
	equal(t, failed.Header.Get("Retry-After"), "1")
	same(t, shelterluv.sleeps, []time.Duration{time.Second, time.Second})
	equal(t, len(shelterluv.asked()), 3)
}

func TestRetriesFourTimesUnlessToldOtherwise(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things", status(http.StatusServiceUnavailable, ""))

	if _, err := shelterluv.client().Get(t.Context(), things, nil); !errors.Is(err, ErrServer) {
		t.Fatalf("got %v, want a server failure", err)
	}
	equal(t, len(shelterluv.asked()), 5)

	if _, err := shelterluv.client(WithMaxRetries(0)).Get(t.Context(), things, nil); !errors.Is(err, ErrServer) {
		t.Fatalf("got %v, want a server failure", err)
	}
	equal(t, len(shelterluv.asked()), 6)
}

func TestAServerFailureThatLastsIsAServerError(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things", status(http.StatusInternalServerError, "boom"))

	_, err := shelterluv.client(WithMaxRetries(2)).Get(t.Context(), things, nil)

	if !errors.Is(err, ErrServer) || errors.Is(err, ErrClient) {
		t.Fatalf("got %v, want a server failure", err)
	}
	failed, _ := errors.AsType[*APIError](err)
	equal(t, failed.Status, 500)
	equal(t, string(failed.Body), "boom")
	equal(t, err.Error(), "Shelterluv responded with HTTP 500: boom")
}

func TestAServerFailureThatWillNotPassIsNotRetried(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things", status(http.StatusNotImplemented, ""))

	if _, err := shelterluv.client().Get(t.Context(), things, nil); !errors.Is(err, ErrServer) {
		t.Fatalf("got %v, want a server failure", err)
	}
	equal(t, len(shelterluv.asked()), 1)
}

func TestARejectedKeyIsAnAuthenticationErrorAndIsNotRetried(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things", status(http.StatusUnauthorized, object{"message": "Unauthenticated."}))

	_, err := shelterluv.client().Get(t.Context(), things, nil)

	if !errors.Is(err, ErrAuthentication) {
		t.Fatalf("got %v, want an authentication error", err)
	}
	equal(t, err.Error(), "Shelterluv responded with HTTP 401: Unauthenticated.")
	equal(t, len(shelterluv.sleeps), 0)
	equal(t, len(shelterluv.asked()), 1)
}

func TestEachStatusHasItsKind(t *testing.T) {
	kinds := []error{ErrAuthentication, ErrAuthorization, ErrNotFound, ErrValidation, ErrRateLimited, ErrClient,
		ErrServer, ErrUnsuccessful}
	for code, want := range map[int][]error{
		401: {ErrAuthentication, ErrClient},
		403: {ErrAuthorization, ErrClient},
		404: {ErrNotFound, ErrClient},
		422: {ErrValidation, ErrClient},
		429: {ErrRateLimited, ErrClient},
		418: {ErrClient},
		500: {ErrServer},
		599: {ErrServer},
		302: {},
	} {
		shelterluv := newFake(t)
		shelterluv.on("/api/v1/things", status(code, object{"message": "no"}))

		_, err := shelterluv.client(WithMaxRetries(0)).Get(t.Context(), things, nil)

		failed, isAPIError := errors.AsType[*APIError](err)
		if !isAPIError {
			t.Errorf("%d: got %v, want an *APIError", code, err)
			continue
		}
		equal(t, failed.Status, code)
		for _, kind := range kinds {
			if got, wanted := errors.Is(err, kind), containsError(want, kind); got != wanted {
				t.Errorf("%d: errors.Is(err, %q) is %v", code, kind, got)
			}
		}
		if errors.Is(err, ErrNoAPIKey) || errors.Is(err, context.Canceled) {
			t.Errorf("%d: matches an error that is not its kind", code)
		}
	}
}

func containsError(list []error, target error) bool {
	for _, each := range list {
		if each == target {
			return true
		}
	}
	return false
}

func TestAValidationFailureCarriesTheBodyAndTheMessage(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things",
		status(http.StatusUnprocessableEntity, object{"success": 0, "error_message": "The selected status type is invalid."}))

	_, err := shelterluv.client().Get(t.Context(), things, nil)

	failed, _ := errors.AsType[*APIError](err)
	if failed == nil || !errors.Is(err, ErrValidation) {
		t.Fatalf("got %v, want a validation error", err)
	}
	equal(t, string(failed.Body), `{"error_message":"The selected status type is invalid.","success":0}`)
	equal(t, failed.Message(), "The selected status type is invalid.")
}

func TestARejectedKeyReadsShelterluvsErrorMessage(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things",
		status(http.StatusUnauthorized, object{"success": 0, "error_message": "Invalid API key"}))

	_, err := shelterluv.client().Get(t.Context(), things, nil)

	if err == nil {
		t.Fatal("no error")
	}
	equal(t, err.Error(), "Shelterluv responded with HTTP 401: Invalid API key")
}

func TestAnErrorThatIsNotJSONStillReportsTheStatusAndWhatWasSaid(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things", status(http.StatusNotFound, "<html>Not Found</html>"))

	_, err := shelterluv.client().Get(t.Context(), things, nil)

	failed, _ := errors.AsType[*APIError](err)
	if failed == nil || !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v, want a 404", err)
	}
	equal(t, err.Error(), "Shelterluv responded with HTTP 404: <html>Not Found</html>")
	equal(t, failed.Header.Get("Content-Type"), "application/json")
}

func TestAnErrorWithNothingSaidReportsTheStatusAlone(t *testing.T) {
	for _, body := range []string{"", "[]", "{}", `{"success":0}`} {
		shelterluv := newFake(t)
		shelterluv.on("/api/v1/things", status(http.StatusNotFound, body))

		_, err := shelterluv.client().Get(t.Context(), things, nil)

		if err == nil {
			t.Fatalf("no error for %q", body)
		}
		equal(t, err.Error(), "Shelterluv responded with HTTP 404")
	}
}

func TestALongMessageIsCut(t *testing.T) {
	failed := &APIError{Status: 500, Body: []byte(strings.Repeat("é", 300))}

	equal(t, failed.Message(), strings.Repeat("é", 200))
}

func TestErrorsNeverHoldTheKey(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things", status(http.StatusUnauthorized, ""))
	client, err := New("s3cret", WithBaseURL(shelterluv.server.URL))
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.Get(t.Context(), things, nil)
	if !errors.Is(err, ErrAuthentication) || strings.Contains(err.Error(), "s3cret") {
		t.Errorf("got %v", err)
	}

	shelterluv.server.Close()
	_, err = client.Get(t.Context(), things, nil)
	if err == nil || strings.Contains(err.Error(), "s3cret") {
		t.Errorf("got %v", err)
	}
}

func TestARedirectIsAnsweredNotFollowed(t *testing.T) {
	elsewhere := newFake(t)
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things", status(http.StatusFound, "").with("Location", elsewhere.server.URL+"/api/v1/things"))

	_, err := shelterluv.client().Get(t.Context(), things, nil)

	failed, _ := errors.AsType[*APIError](err)
	if failed == nil {
		t.Fatalf("got %v, want an *APIError", err)
	}
	equal(t, failed.Status, 302)
	equal(t, len(elsewhere.asked()), 0)
}

func TestARefusedConnectionIsAConnectionErrorNamingTheHost(t *testing.T) {
	shelterluv := newFake(t)
	client := shelterluv.client()
	shelterluv.server.Close()

	_, err := client.Get(t.Context(), things, nil)

	unreached, isConnectionError := errors.AsType[*ConnectionError](err)
	if !isConnectionError {
		t.Fatalf("got %v, want a *ConnectionError", err)
	}
	host := strings.TrimPrefix(shelterluv.server.URL, "http://")
	equal(t, unreached.Host, host)
	if !strings.HasPrefix(err.Error(), "could not reach Shelterluv ("+host+"): ") {
		t.Errorf("got %q", err)
	}
	if unreached.Timeout() {
		t.Error("a refused connection was called a timeout")
	}
	if _, isAPIError := errors.AsType[*APIError](err); isAPIError {
		t.Error("a refused connection was called an answer")
	}
}

// slow is a Shelterluv that says part of what handler has it say and then
// nothing, until the request is given up.
func slow(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler(w, r)
		select {
		case <-r.Context().Done():
		case <-time.After(10 * time.Second):
		}
	}))
	t.Cleanup(server.Close)
	client, err := New("sl-key", WithBaseURL(server.URL), WithReadTimeout(50*time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestAnAnswerThatDoesNotStartIsATimeout(t *testing.T) {
	client := slow(t, func(http.ResponseWriter, *http.Request) {})

	_, err := client.Get(t.Context(), things, nil)

	unreached, isConnectionError := errors.AsType[*ConnectionError](err)
	if !isConnectionError || !unreached.Timeout() {
		t.Fatalf("got %v, want a timeout", err)
	}
	if !strings.HasSuffix(err.Error(), "nothing arrived for 50ms") {
		t.Errorf("got %q", err)
	}
}

func TestAnAnswerThatStopsHalfwayIsATimeout(t *testing.T) {
	client := slow(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"animals": [`))
		w.(http.Flusher).Flush()
	})

	_, err := client.Get(t.Context(), things, nil)

	if unreached, isConnectionError := errors.AsType[*ConnectionError](err); !isConnectionError || !unreached.Timeout() {
		t.Fatalf("got %v, want a timeout", err)
	}
}

func TestAnAnswerThatKeepsArrivingIsNotCutShort(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		// Longer in all than the read timeout, but never as long between
		// two pieces.
		for range 5 {
			_, _ = w.Write([]byte("[]\n"))
			w.(http.Flusher).Flush()
			time.Sleep(80 * time.Millisecond)
		}
	}))
	t.Cleanup(server.Close)
	client, err := New("sl-key", WithBaseURL(server.URL), WithReadTimeout(250*time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}

	body, err := client.Get(t.Context(), things, nil)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, string(body), strings.Repeat("[]\n", 5))
}

func TestAContextThatHasEndedStopsTheRequest(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things", ok(object{}))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := shelterluv.client().Get(ctx, things, nil)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
	if _, isConnectionError := errors.AsType[*ConnectionError](err); isConnectionError {
		t.Error("the caller's own cancellation was called a connection error")
	}
}

func TestAContextThatEndsWhileShelterluvIsSlowStopsTheRequest(t *testing.T) {
	client := slow(t, func(http.ResponseWriter, *http.Request) {})
	client.readTimeout = time.Minute
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Millisecond)
	defer cancel()

	_, err := client.Get(ctx, things, nil)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want context.DeadlineExceeded", err)
	}
}

func TestAContextThatEndsDuringAWaitEndsTheWait(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/things", status(http.StatusTooManyRequests, "").with("Retry-After", "60"))
	client := shelterluv.client()
	client.sleep = sleep
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Millisecond)
	defer cancel()

	started := time.Now()
	_, err := client.Get(ctx, things, nil)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want context.DeadlineExceeded", err)
	}
	if waited := time.Since(started); waited > 5*time.Second {
		t.Errorf("waited %s for a context that ended after 30ms", waited)
	}
	equal(t, len(shelterluv.asked()), 1)
}

func TestAWaitLastsAsLongAsItWasToldTo(t *testing.T) {
	started := time.Now()
	if err := sleep(t.Context(), 20*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if waited := time.Since(started); waited < 20*time.Millisecond {
		t.Errorf("waited %s of 20ms", waited)
	}
}
