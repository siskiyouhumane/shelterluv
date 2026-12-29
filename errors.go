package shelterluv

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode"
)

// The kinds of failure Shelterluv answers with. Each matches, through
// errors.Is, an *APIError of its kind; errors.As gives the *APIError itself,
// with the status, body and headers.
var (
	// ErrAuthentication is a 401: the API key is missing, wrong or revoked.
	ErrAuthentication = errors.New("shelterluv: the API key was refused")

	// ErrAuthorization is a 403: the key is good but lacks the scope for the
	// feed. Keys are scoped per feed (animals, people, events, vaccines,
	// partners).
	ErrAuthorization = errors.New("shelterluv: the API key lacks the scope for this feed")

	// ErrNotFound is a 404: Shelterluv knows no such record.
	ErrNotFound = errors.New("shelterluv: no such record")

	// ErrValidation is a 422: a parameter was rejected.
	ErrValidation = errors.New("shelterluv: a parameter was rejected")

	// ErrRateLimited is a 429 that outlasted every retry. Shelterluv allows
	// a key 300 requests a minute.
	ErrRateLimited = errors.New("shelterluv: rate limited through every retry")

	// ErrClient is any 4xx, the five above included: the request was wrong,
	// and sending it again won't help.
	ErrClient = errors.New("shelterluv: the request was refused")

	// ErrServer is a 5xx, which for a 500, 502, 503 or 504 means one that
	// outlasted every retry.
	ErrServer = errors.New("shelterluv: Shelterluv failed")

	// ErrUnsuccessful is a failure Shelterluv reported inside a 200, as
	// {"success": 0, "error_message": ...}, or a 200 whose body is not what
	// the endpoint answers.
	ErrUnsuccessful = errors.New("shelterluv: a failure reported inside a successful answer")
)

// An APIError is an answer from Shelterluv that is not a success.
type APIError struct {
	// Status is the HTTP status. It is 200 for a failure reported inside a
	// successful answer.
	Status int

	// Body is the body as it came: JSON as a rule, but an HTML page from
	// whatever stands in front of Shelterluv is possible.
	Body []byte

	// Header holds the answer's headers.
	Header http.Header

	// Scope names the scope the key lacks ("people"), on a 403 from a feed.
	// Shelterluv answers a feed outside the key's scope with an empty 403
	// that says nothing about why; this says it.
	Scope string
}

func (e *APIError) Error() string {
	text := fmt.Sprintf("Shelterluv responded with HTTP %d", e.Status)
	if message := e.Message(); message != "" {
		text += ": " + message
	}
	return text
}

// Message is the explanation, if there is one: which scope the key lacks,
// or else what Shelterluv said about the failure, cut to 200 characters.
func (e *APIError) Message() string {
	if e.Scope != "" {
		return fmt.Sprintf("the API key has no %s scope. Grant it in Shelterluv under Configuration, Integrations, API Keys.",
			capitalize(e.Scope))
	}

	text := string(e.Body)
	if json.Valid(e.Body) {
		// JSON with no message in it, such as the [] of a 404, explains
		// nothing and is left out.
		text = ""
		var said map[string]any
		_ = json.Unmarshal(e.Body, &said)
		for _, field := range []string{"error_message", "message", "error"} {
			if words, ok := said[field].(string); ok && words != "" {
				text = words
				break
			}
		}
	}
	text = strings.TrimSpace(text)
	if runes := []rune(text); len(runes) > 200 {
		text = string(runes[:200])
	}
	return text
}

// Is reports whether target is the sentinel for this error's kind, so that
// errors.Is(err, ErrNotFound) is true of a 404.
func (e *APIError) Is(target error) bool {
	switch target {
	case ErrAuthentication:
		return e.Status == http.StatusUnauthorized
	case ErrAuthorization:
		return e.Status == http.StatusForbidden
	case ErrNotFound:
		return e.Status == http.StatusNotFound
	case ErrValidation:
		return e.Status == http.StatusUnprocessableEntity
	case ErrRateLimited:
		return e.Status == http.StatusTooManyRequests
	case ErrClient:
		return e.Status >= 400 && e.Status <= 499
	case ErrServer:
		return e.Status >= 500
	case ErrUnsuccessful:
		return e.Status >= 200 && e.Status <= 299
	}
	return false
}

// A ConnectionError is a request that got no answer: DNS, TLS, a refused or
// dropped connection, or a timeout. The request is not sent again.
type ConnectionError struct {
	// Host is the host that could not be reached.
	Host string

	// Err is what went wrong.
	Err error
}

func (e *ConnectionError) Error() string {
	return fmt.Sprintf("could not reach Shelterluv (%s): %v", e.Host, e.Err)
}

// Unwrap gives what went wrong, for errors.Is and errors.As.
func (e *ConnectionError) Unwrap() error { return e.Err }

// Timeout reports whether Shelterluv was given up on for taking too long.
func (e *ConnectionError) Timeout() bool {
	var slow interface{ Timeout() bool }
	return errors.As(e.Err, &slow) && slow.Timeout()
}

func capitalize(word string) string {
	for i, first := range word {
		return string(unicode.ToUpper(first)) + word[i+len(string(first)):]
	}
	return word
}
