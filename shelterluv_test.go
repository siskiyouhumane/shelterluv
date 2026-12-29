package shelterluv

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"
)

// object is a JSON object written out in a test.
type object = map[string]any

// A fake stands in for Shelterluv. A test says what it answers to which
// address; it keeps what it was asked, and fails the test when asked for an
// address the test did not expect.
type fake struct {
	t      *testing.T
	server *httptest.Server

	mu       sync.Mutex
	replies  map[string][]reply
	requests []*http.Request
	sleeps   []time.Duration
}

type reply struct {
	status int
	body   string
	header map[string]string
}

func newFake(t *testing.T) *fake {
	t.Helper()
	f := &fake{t: t, replies: map[string][]reply{}}
	f.server = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.server.Close)
	return f
}

// on queues the replies to an address: a path with its query, in the order
// url.Values encodes one, or a path alone, which stands for any query. The
// last reply is given to every request after it.
func (f *fake) on(address string, replies ...reply) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.replies[address] = append(f.replies[address], replies...)
}

func (f *fake) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.requests = append(f.requests, r.Clone(context.Background()))
	address := r.URL.RequestURI()
	if _, known := f.replies[address]; !known {
		address = r.URL.EscapedPath()
	}
	queue := f.replies[address]
	if len(queue) > 1 {
		f.replies[address] = queue[1:]
	}
	f.mu.Unlock()

	if len(queue) == 0 {
		f.t.Errorf("Shelterluv was asked for %s, which the test did not expect", r.URL.RequestURI())
		http.Error(w, "unexpected", http.StatusTeapot)
		return
	}
	answer := queue[0]
	for name, value := range answer.header {
		w.Header().Set(name, value)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(answer.status)
	_, _ = w.Write([]byte(answer.body))
}

// client is a client of the fake, with the key "sl-key". It notes how long
// it was told to wait and does not wait.
func (f *fake) client(options ...Option) *Client {
	f.t.Helper()
	client, err := New("sl-key", append([]Option{WithBaseURL(f.server.URL)}, options...)...)
	if err != nil {
		f.t.Fatal(err)
	}
	client.sleep = func(_ context.Context, wait time.Duration) error {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.sleeps = append(f.sleeps, wait)
		return nil
	}
	return client
}

// asked lists the addresses the fake was asked for, in order.
func (f *fake) asked() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var addresses []string
	for _, request := range f.requests {
		addresses = append(addresses, request.URL.RequestURI())
	}
	return addresses
}

func (f *fake) lastRequest() *http.Request {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.requests) == 0 {
		f.t.Fatal("Shelterluv was not asked anything")
	}
	return f.requests[len(f.requests)-1]
}

// ok is a 200 with value as its JSON body.
func ok(value any) reply { return status(http.StatusOK, value) }

// status is an answer with value as its JSON body, or as its body outright
// when it is a string.
func status(code int, value any) reply {
	if text, isText := value.(string); isText {
		return reply{status: code, body: text}
	}
	body, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return reply{status: code, body: string(body)}
}

func (r reply) with(name, value string) reply {
	r.header = map[string]string{name: value}
	return r
}

func equal[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func same[T comparable](t *testing.T, got, want []T) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
