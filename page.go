package shelterluv

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"maps"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// MaxLimit is the most records Shelterluv puts on one page, and what the
// methods that walk a whole feed ask for.
const MaxLimit = 100

var (
	// ErrLastPage is what Page.Next answers when no page follows.
	ErrLastPage = errors.New("shelterluv: no page follows the last one")

	// ErrInvalidID is what a method answers when given an id that is blank,
	// "." or "..". It is refused, not sent: the path without it would name
	// the whole feed.
	ErrInvalidID = errors.New(`shelterluv: an id that is blank, "." or ".." can't go in a path`)
)

// A Page is one page of a feed. Shelterluv pages by offset and limit, up to
// MaxLimit records a page.
type Page[T any] struct {
	// Records holds the page's records, in the order Shelterluv listed them.
	Records []T

	// TotalCount is how many records match in all, on every page. It is
	// zero when Shelterluv gave no count.
	TotalCount int

	// HasMore says whether another page follows. It is what Shelterluv
	// said; where it said nothing, a page that reached its limit is taken
	// to have more.
	HasMore bool

	// Offset and Limit are the window that was asked for. A Limit of zero
	// left the size of the page to Shelterluv.
	Offset, Limit int

	next func(context.Context) (*Page[T], error)
}

// Next fetches the page that follows this one: it starts where this page's
// limit ended or, when no limit was asked for, after the records this page
// holds. After the last page it answers ErrLastPage.
func (p *Page[T]) Next(ctx context.Context) (*Page[T], error) {
	if !p.HasMore || p.next == nil {
		return nil, ErrLastPage
	}
	return p.next(ctx)
}

// Collect walks a feed to its end and gathers what it yields:
//
//	animals, err := shelterluv.Collect(client.Animals(ctx, query))
//
// A walk that fails gives the records from before the failure, and the
// error.
func Collect[T any](walk iter.Seq2[T, error]) ([]T, error) {
	var records []T
	for record, err := range walk {
		if err != nil {
			return records, err
		}
		records = append(records, record)
	}
	return records, nil
}

// A listing is one feed as it is asked for.
type listing struct {
	scope   string // the scope a key needs to read the feed
	key     string // the name the records go under in a page: "animals"
	path    string
	filters url.Values
	err     error // why there is no path, when an id could not go in one
}

// page fetches one page of a listing.
func page[T any](ctx context.Context, c *Client, l listing, offset, limit int) (*Page[T], error) {
	if l.err != nil {
		return nil, l.err
	}
	if offset < 0 || limit < 0 {
		return nil, fmt.Errorf("shelterluv: an offset or a limit can't be negative (%d, %d)", offset, limit)
	}
	query := url.Values{}
	maps.Copy(query, l.filters)
	if limit > 0 {
		query.Set("limit", strconv.Itoa(limit))
	}
	if offset > 0 {
		query.Set("offset", strconv.Itoa(offset))
	}

	got, err := c.fetch(ctx, l.path, query)
	if err != nil {
		return nil, scoped(err, l.scope)
	}
	found, err := readPage[T](got, l.key, limit)
	if err != nil {
		return nil, err
	}
	found.Offset, found.Limit = offset, limit
	found.next = func(ctx context.Context) (*Page[T], error) {
		step := limit
		if step == 0 {
			step = len(found.Records)
		}
		return page[T](ctx, c, l, offset+step, limit)
	}
	return found, nil
}

// every walks a listing from offset to its end, fetching each page when the
// one before it has been handed over.
func every[T any](ctx context.Context, c *Client, l listing, offset int) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for {
			found, err := page[T](ctx, c, l, offset, MaxLimit)
			if err != nil {
				var none T
				yield(none, err)
				return
			}
			for _, record := range found.Records {
				if !yield(record, nil) {
					return
				}
			}
			// An empty page ends the walk whatever it says of more: a feed
			// that kept saying so would otherwise be asked for ever.
			if len(found.Records) == 0 || !found.HasMore {
				return
			}
			offset += MaxLimit
		}
	}
}

// one fetches a single record.
func one[T any](ctx context.Context, c *Client, scope, path string, pathErr error) (T, error) {
	var record T
	if pathErr != nil {
		return record, pathErr
	}
	got, err := c.fetch(ctx, path, nil)
	if err != nil {
		return record, scoped(err, scope)
	}
	var object map[string]json.RawMessage
	if json.Unmarshal(got.body, &object) != nil || object == nil || reportsFailure(object) {
		return record, got.failure()
	}
	if err := json.Unmarshal(got.body, &record); err != nil {
		return record, fmt.Errorf("shelterluv: reading %s: %w", path, err)
	}
	return record, nil
}

// readPage reads a page from an answer. Shelterluv wraps each page as
// {"people": [...], "has_more": true, "total_count": 1234}, though its
// published schema describes a bare array; both are read. Anything else, or
// an envelope that reports a failure, is an *APIError though it came as a
// 200.
func readPage[T any](got *answer, key string, limit int) (*Page[T], error) {
	var items []json.RawMessage
	var envelope map[string]json.RawMessage
	readable := false
	switch body := bytes.TrimSpace(got.body); {
	case bytes.HasPrefix(body, []byte("[")):
		readable = json.Unmarshal(body, &items) == nil
	case bytes.HasPrefix(body, []byte("{")):
		readable = json.Unmarshal(body, &envelope) == nil && !reportsFailure(envelope)
		// A missing or malformed list reads as an empty page.
		_ = json.Unmarshal(envelope[key], &items)
	}
	if !readable {
		return nil, got.failure()
	}

	found := &Page[T]{Records: make([]T, 0, len(items))}
	for _, item := range items {
		if !bytes.HasPrefix(bytes.TrimSpace(item), []byte("{")) {
			continue
		}
		var record T
		if err := json.Unmarshal(item, &record); err != nil {
			return nil, fmt.Errorf("shelterluv: reading one of the %s: %w", key, err)
		}
		found.Records = append(found.Records, record)
	}

	if said, present := envelope["has_more"]; present {
		found.HasMore = asFlag(loose(said))
	} else {
		found.HasMore = limit > 0 && len(found.Records) >= limit
	}
	count, _ := asNumber(loose(envelope["total_count"]))
	found.TotalCount = int(count)
	return found, nil
}

// scoped adds the scope a feed needs to a 403 from it.
func scoped(err error, scope string) error {
	if failure, ok := errors.AsType[*APIError](err); ok && failure.Status == http.StatusForbidden {
		failure.Scope = scope
	}
	return err
}

// reportsFailure tells whether an object is Shelterluv's {"success": 0}.
func reportsFailure(object map[string]json.RawMessage) bool {
	said, present := object["success"]
	if !present {
		return false
	}
	value := loose(said)
	return value == false || asText(value) == "0"
}

// recordPath is the path of one record of a feed, or of something under it:
// "api/v1/animals/7/events".
func recordPath(feed, id string, under ...string) (string, error) {
	if blank := strings.TrimSpace(id); blank == "" || blank == "." || blank == ".." {
		return "", fmt.Errorf("%w: %q, under %s", ErrInvalidID, id, feed)
	}
	return strings.Join(append([]string{feed, url.PathEscape(id)}, under...), "/"), nil
}

// filters builds a query string from the values a caller set: a blank
// string or a zero time was not set, and a time goes as a Unix timestamp,
// which is how Shelterluv takes since and from.
type filters url.Values

func (f filters) text(name, value string) filters {
	if value != "" {
		url.Values(f).Set(name, value)
	}
	return f
}

func (f filters) time(name string, value time.Time) filters {
	if !value.IsZero() {
		url.Values(f).Set(name, strconv.FormatInt(value.Unix(), 10))
	}
	return f
}
