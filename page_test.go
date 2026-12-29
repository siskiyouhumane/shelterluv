package shelterluv

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// read reads a page of people from a body Shelterluv sent as a 200.
func read(t *testing.T, body any, limit int) (*Page[Person], error) {
	t.Helper()
	return readPage[Person](&answer{status: 200, body: []byte(status(200, body).body)}, "people", limit)
}

func ids(people []Person) []string {
	var ids []string
	for _, each := range people {
		ids = append(ids, each.ID)
	}
	return ids
}

func TestAPageFromTheEnvelopeKnowsItsRecordsItsTotalAndWhetherMoreFollow(t *testing.T) {
	body := envelope("people", true, object{"ID": "1"}, object{"ID": "2"})
	body["total_count"] = 5

	found, err := read(t, body, 0)
	if err != nil {
		t.Fatal(err)
	}

	same(t, ids(found.Records), []string{"1", "2"})
	equal(t, found.TotalCount, 5)
	equal(t, found.HasMore, true)
}

func TestTheLastPageHasNoNext(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/people", ok(envelope("people", false, person("1"))))

	found, err := shelterluv.client().PeoplePage(t.Context(), PeopleQuery{})
	if err != nil {
		t.Fatal(err)
	}

	equal(t, found.HasMore, false)
	if next, err := found.Next(t.Context()); next != nil || !errors.Is(err, ErrLastPage) {
		t.Errorf("got %v and %v, want ErrLastPage", next, err)
	}
	equal(t, len(shelterluv.asked()), 1)
}

func TestAPageMadeByHandHasNoNext(t *testing.T) {
	made := &Page[Person]{Records: []Person{{ID: "1"}}, HasMore: true}

	if _, err := made.Next(t.Context()); !errors.Is(err, ErrLastPage) {
		t.Errorf("got %v, want ErrLastPage", err)
	}
}

func TestHasMoreAndTheTotalAreReadHoweverTheyAreSpelled(t *testing.T) {
	for spelling, want := range map[string]bool{`"1"`: true, `1`: true, `true`: true, `"yes"`: true,
		`"0"`: false, `0`: false, `false`: false, `null`: false, `""`: false} {
		body := `{"people": [], "has_more": ` + spelling + `, "total_count": "12"}`
		found, err := read(t, body, 0)
		if err != nil {
			t.Fatal(err)
		}
		if found.HasMore != want {
			t.Errorf("has_more %s read as %v", spelling, found.HasMore)
		}
		equal(t, found.TotalCount, 12)
	}
}

func TestABareListIsFullWhenItReachesTheLimit(t *testing.T) {
	two := []object{{"ID": "1"}, {"ID": "2"}}
	full, err := read(t, two, 2)
	if err != nil {
		t.Fatal(err)
	}
	short, _ := read(t, two[:1], 2)
	unlimited, _ := read(t, two, 0)

	same(t, ids(full.Records), []string{"1", "2"})
	equal(t, full.HasMore, true)
	equal(t, short.HasMore, false)
	equal(t, unlimited.HasMore, false)
	equal(t, full.TotalCount, 0)
}

func TestOnlyObjectsAreRecords(t *testing.T) {
	found, err := read(t, `{"people": [{"ID": "1"}, null, "x", 7, [], {"ID": "2"}]}`, 0)
	if err != nil {
		t.Fatal(err)
	}
	same(t, ids(found.Records), []string{"1", "2"})

	for _, listless := range []string{`{}`, `{"people": null}`, `{"people": "none"}`, `{"animals": [{"ID": "1"}]}`} {
		found, err := read(t, listless, 0)
		if err != nil {
			t.Fatalf("%s: %v", listless, err)
		}
		equal(t, len(found.Records), 0)
	}
}

func TestAFailureReportedInsideA200IsAnError(t *testing.T) {
	_, err := read(t, object{"success": 0, "error_message": "Invalid API key"}, 0)

	failed, _ := errors.AsType[*APIError](err)
	if failed == nil || !errors.Is(err, ErrUnsuccessful) {
		t.Fatalf("got %v, want a failure inside a 200", err)
	}
	equal(t, failed.Status, 200)
	equal(t, err.Error(), "Shelterluv responded with HTTP 200: Invalid API key")
	if errors.Is(err, ErrClient) || errors.Is(err, ErrServer) {
		t.Error("a failure inside a 200 was called a 4xx or a 5xx")
	}

	for _, body := range []string{`{"success": "0"}`, `{"success": false}`, `<html>`, ``, `"people"`, `{"people": [`} {
		if _, err := read(t, body, 0); !errors.Is(err, ErrUnsuccessful) {
			t.Errorf("%q: got %v, want a failure inside a 200", body, err)
		}
	}
	for _, body := range []string{`{"success": 1}`, `{"success": "1"}`, `{"success": true}`, `{"success": null}`} {
		if _, err := read(t, body, 0); err != nil {
			t.Errorf("%q: %v", body, err)
		}
	}
}

func TestAPageThatIsNotAPageKeepsWhatWasSaid(t *testing.T) {
	_, err := read(t, "<html>Down for maintenance</html>", 0)

	failed, _ := errors.AsType[*APIError](err)
	if failed == nil {
		t.Fatalf("got %v, want an *APIError", err)
	}
	equal(t, string(failed.Body), "<html>Down for maintenance</html>")
	if !strings.Contains(err.Error(), "Down for maintenance") {
		t.Errorf("got %q", err)
	}
}

func TestARecordOfAPageKeepsItsOwnJSON(t *testing.T) {
	found, err := read(t, `{"people": [{"ID": "1", "Something": "new"}]}`, 0)
	if err != nil {
		t.Fatal(err)
	}

	var raw map[string]string
	if err := json.Unmarshal(found.Records[0].Raw, &raw); err != nil {
		t.Fatal(err)
	}
	equal(t, raw["Something"], "new")
}

func TestANegativeWindowIsRefusedNotSent(t *testing.T) {
	shelterluv := newFake(t)
	client := shelterluv.client()

	if _, err := client.PeoplePage(t.Context(), PeopleQuery{Limit: -1}); err == nil {
		t.Error("a negative limit was accepted")
	}
	if _, err := client.PeoplePage(t.Context(), PeopleQuery{Offset: -1}); err == nil {
		t.Error("a negative offset was accepted")
	}
	if err := failure(t, client.People(t.Context(), PeopleQuery{Offset: -1})); err == nil {
		t.Error("a negative offset was accepted by a walk")
	}
	equal(t, len(shelterluv.asked()), 0)
}
