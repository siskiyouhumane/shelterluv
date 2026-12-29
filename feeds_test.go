package shelterluv

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"testing"
	"time"
)

// envelope is how Shelterluv wraps one page of a feed.
func envelope(key string, hasMore bool, records ...object) object {
	if records == nil {
		records = []object{}
	}
	return object{"success": 1, key: records, "has_more": hasMore, "total_count": len(records)}
}

// person is a record of the people feed.
func person(id string) object {
	return object{"Internal-ID": id, "Firstname": "Pat", "Lastname": "Adopter", "Email": "adopter" + id + "@example.com"}
}

// collect walks a feed to its end, failing the test if the walk fails.
func collect[T any](t *testing.T, walk iter.Seq2[T, error]) []T {
	t.Helper()
	records, err := Collect(walk)
	if err != nil {
		t.Fatalf("the walk failed: %v", err)
	}
	return records
}

// failure walks a feed that is expected to fail, and gives the error.
func failure[T any](t *testing.T, walk iter.Seq2[T, error]) error {
	t.Helper()
	for _, err := range walk {
		if err != nil {
			return err
		}
	}
	t.Fatal("the walk did not fail")
	return nil
}

func internalIDs(people []Person) []string {
	var ids []string
	for _, each := range people {
		ids = append(ids, each.InternalID)
	}
	return ids
}

func TestAPageIsAskedForWithTheKeyAndTheWindowGiven(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/people?limit=10&offset=20", ok(envelope("people", false, person("1"))))

	found, err := shelterluv.client().PeoplePage(t.Context(), PeopleQuery{Limit: 10, Offset: 20})
	if err != nil {
		t.Fatal(err)
	}

	equal(t, shelterluv.lastRequest().Header.Get("Authorization"), "Bearer sl-key")
	same(t, internalIDs(found.Records), []string{"1"})
	equal(t, found.Offset, 20)
	equal(t, found.Limit, 10)
	equal(t, found.TotalCount, 1)
}

func TestAPageWithNoWindowLeavesItToShelterluv(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/people", ok(envelope("people", false)))

	if _, err := shelterluv.client().PeoplePage(t.Context(), PeopleQuery{}); err != nil {
		t.Fatal(err)
	}
	same(t, shelterluv.asked(), []string{"/api/v1/people"})
}

func TestTheNextPageStartsWhereThisOnesLimitEnds(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/people?limit=10&offset=20", ok(envelope("people", true, person("1"))))
	shelterluv.on("/api/v1/people?limit=10&offset=30", ok(envelope("people", false, person("2"))))

	first, err := shelterluv.client().PeoplePage(t.Context(), PeopleQuery{Limit: 10, Offset: 20})
	if err != nil {
		t.Fatal(err)
	}
	next, err := first.Next(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	same(t, internalIDs(next.Records), []string{"2"})
	equal(t, next.Offset, 30)
	if _, err := next.Next(t.Context()); !errors.Is(err, ErrLastPage) {
		t.Errorf("got %v, want ErrLastPage", err)
	}
}

func TestTheNextPageOfOneWithNoLimitStartsAfterTheRecordsItHolds(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/people", ok(envelope("people", true, person("1"), person("2"))))
	shelterluv.on("/api/v1/people?offset=2", ok(envelope("people", false, person("3"))))

	first, err := shelterluv.client().PeoplePage(t.Context(), PeopleQuery{})
	if err != nil {
		t.Fatal(err)
	}
	next, err := first.Next(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	same(t, internalIDs(next.Records), []string{"3"})
	same(t, shelterluv.asked(), []string{"/api/v1/people", "/api/v1/people?offset=2"})
}

func TestAWalkFollowsHasMoreAcrossPagesAndAsksOnlyWhenItGetsThere(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/people?limit=100", ok(envelope("people", true, person("1"), person("2"))))
	shelterluv.on("/api/v1/people?limit=100&offset=100", ok(envelope("people", false, person("3"))))

	walk := shelterluv.client().People(t.Context(), PeopleQuery{})
	equal(t, len(shelterluv.asked()), 0)

	var seen []string
	for found, err := range walk {
		if err != nil {
			t.Fatal(err)
		}
		seen = append(seen, found.InternalID)
		if len(seen) == 2 {
			equal(t, len(shelterluv.asked()), 1)
		}
	}
	same(t, seen, []string{"1", "2", "3"})
	same(t, shelterluv.asked(), []string{"/api/v1/people?limit=100", "/api/v1/people?limit=100&offset=100"})
}

func TestAWalkSetsTheLimitItselfAndStartsAtTheOffsetGiven(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/people?limit=100&offset=250", ok(envelope("people", false, person("251"))))

	found := collect(t, shelterluv.client().People(t.Context(), PeopleQuery{Limit: 5, Offset: 250}))

	same(t, internalIDs(found), []string{"251"})
}

func TestAWalkLeftEarlyAsksForNoMore(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/people", ok(envelope("people", true, person("1"), person("2"))))

	for found, err := range shelterluv.client().People(t.Context(), PeopleQuery{}) {
		if err != nil {
			t.Fatal(err)
		}
		equal(t, found.InternalID, "1")
		break
	}
	equal(t, len(shelterluv.asked()), 1)
}

func TestAWalkStopsAtAnEmptyPageEvenIfMoreAreSaidToFollow(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/people", ok(envelope("people", true)))

	equal(t, len(collect(t, shelterluv.client().People(t.Context(), PeopleQuery{}))), 0)
	equal(t, len(shelterluv.asked()), 1)
}

func TestAWalkCanBeTakenTwice(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/people", ok(envelope("people", false, person("1"))))
	walk := shelterluv.client().People(t.Context(), PeopleQuery{})

	equal(t, len(collect(t, walk)), 1)
	equal(t, len(collect(t, walk)), 1)
	equal(t, len(shelterluv.asked()), 2)
}

func TestABareListIsPagedWhileItsPagesAreFull(t *testing.T) {
	full := make([]object, 100)
	for i := range full {
		full[i] = person("p")
	}
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/people?limit=100", ok(full))
	shelterluv.on("/api/v1/people?limit=100&offset=100", ok([]object{person("101")}))

	equal(t, len(collect(t, shelterluv.client().People(t.Context(), PeopleQuery{}))), 101)
}

func TestAFailureEndsAWalkAsItsLastPair(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/people?limit=100", ok(envelope("people", true, person("1"))))
	shelterluv.on("/api/v1/people?limit=100&offset=100", status(http.StatusInternalServerError, "boom"))

	var seen []string
	var failed error
	for found, err := range shelterluv.client(WithMaxRetries(0)).People(t.Context(), PeopleQuery{}) {
		if failed != nil {
			t.Fatal("the walk went on after it failed")
		}
		if failed = err; err == nil {
			seen = append(seen, found.InternalID)
		} else {
			equal(t, found.InternalID, "")
		}
	}

	same(t, seen, []string{"1"})
	if !errors.Is(failed, ErrServer) {
		t.Errorf("got %v, want a server failure", failed)
	}
}

func TestCollectGathersAWalkAndKeepsWhatCameBeforeAFailure(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/people?limit=100", ok(envelope("people", true, person("1"), person("2"))))
	shelterluv.on("/api/v1/people?limit=100&offset=100",
		ok(envelope("people", false, person("3"))), status(http.StatusNotFound, ""))
	client := shelterluv.client()

	everyone, err := Collect(client.People(t.Context(), PeopleQuery{}))
	if err != nil {
		t.Fatal(err)
	}
	same(t, internalIDs(everyone), []string{"1", "2", "3"})

	some, err := Collect(client.People(t.Context(), PeopleQuery{}))
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("got %v, want the failure of the second page", err)
	}
	same(t, internalIDs(some), []string{"1", "2"})
}

func TestAWalkStopsWhenItsContextEnds(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/people", ok(envelope("people", true, person("1"))))
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var failed error
	for _, err := range shelterluv.client().People(ctx, PeopleQuery{}) {
		failed = err
		cancel()
	}

	if !errors.Is(failed, context.Canceled) {
		t.Errorf("got %v, want context.Canceled", failed)
	}
	equal(t, len(shelterluv.asked()), 1)
}

func TestPeopleAreFilteredWithTimesAsUnixTimestamps(t *testing.T) {
	since := time.Date(2024, 11, 12, 12, 0, 0, 0, time.UTC)
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/people?from=1731412800&type=adopter", ok(envelope("people", false)))

	query := PeopleQuery{Type: PersonTypeAdopter, From: since.In(time.FixedZone("PST", -8*3600))}
	if _, err := shelterluv.client().PeoplePage(t.Context(), query); err != nil {
		t.Fatal(err)
	}
}

func TestAPersonIsFoundByInternalID(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/people/1503822", ok(person("1503822")))

	found, err := shelterluv.client().Person(t.Context(), "1503822")
	if err != nil {
		t.Fatal(err)
	}
	equal(t, found.InternalID, "1503822")
	equal(t, found.Email, "adopter1503822@example.com")
}

func TestAFailureReportedInsideA200ForOneRecordIsAnError(t *testing.T) {
	for _, body := range []any{object{"success": 0, "error_message": "Nope"}, "Nope", []object{}, "null"} {
		shelterluv := newFake(t)
		shelterluv.on("/api/v1/people/99", ok(body))

		_, err := shelterluv.client().Person(t.Context(), "99")

		failed, _ := errors.AsType[*APIError](err)
		if failed == nil || !errors.Is(err, ErrUnsuccessful) || errors.Is(err, ErrNotFound) {
			t.Fatalf("%v: got %v, want a failure inside a 200", body, err)
		}
		equal(t, failed.Status, 200)
	}

	shelterluv := newFake(t)
	shelterluv.on("/api/v1/people/99", ok(object{"success": 0, "error_message": "Nope"}))
	_, err := shelterluv.client().Person(t.Context(), "99")
	equal(t, err.Error(), "Shelterluv responded with HTTP 200: Nope")
}

func TestAnUnusualIDIsPercentEncodedInThePath(t *testing.T) {
	for id, path := range map[string]string{
		"a b?":  "/api/v1/people/a%20b%3F",
		"a/b":   "/api/v1/people/a%2Fb",
		"../x":  "/api/v1/people/..%2Fx",
		"50%":   "/api/v1/people/50%25",
		"é":     "/api/v1/people/%C3%A9",
		" 7 ":   "/api/v1/people/%207%20",
		"SISK7": "/api/v1/people/SISK7",
	} {
		shelterluv := newFake(t)
		shelterluv.on(path, ok(person(id)))

		found, err := shelterluv.client().Person(t.Context(), id)
		if err != nil {
			t.Errorf("%q: %v", id, err)
			continue
		}
		equal(t, found.InternalID, id)
	}
}

func TestAnIDThatWouldNameTheWholeFeedIsRefusedNotSent(t *testing.T) {
	shelterluv := newFake(t)
	client := shelterluv.client()

	for _, id := range []string{"", " ", "\t\n", ".", "..", " .. "} {
		if _, err := client.Person(t.Context(), id); !errors.Is(err, ErrInvalidID) {
			t.Errorf("Person(%q) answered %v, want ErrInvalidID", id, err)
		}
		if _, err := client.Animal(t.Context(), id); !errors.Is(err, ErrInvalidID) {
			t.Errorf("Animal(%q) answered %v, want ErrInvalidID", id, err)
		}
		if _, err := client.Partner(t.Context(), id); !errors.Is(err, ErrInvalidID) {
			t.Errorf("Partner(%q) answered %v, want ErrInvalidID", id, err)
		}
		if _, err := client.AnimalEventsPage(t.Context(), id, AnimalEventQuery{}); !errors.Is(err, ErrInvalidID) {
			t.Errorf("AnimalEventsPage(%q) answered %v, want ErrInvalidID", id, err)
		}
		if _, err := client.AnimalVaccinesPage(t.Context(), id, VaccineQuery{}); !errors.Is(err, ErrInvalidID) {
			t.Errorf("AnimalVaccinesPage(%q) answered %v, want ErrInvalidID", id, err)
		}
		if err := failure(t, client.AnimalEvents(t.Context(), id, AnimalEventQuery{})); !errors.Is(err, ErrInvalidID) {
			t.Errorf("AnimalEvents(%q) answered %v, want ErrInvalidID", id, err)
		}
		if err := failure(t, client.AnimalVaccines(t.Context(), id, VaccineQuery{})); !errors.Is(err, ErrInvalidID) {
			t.Errorf("AnimalVaccines(%q) answered %v, want ErrInvalidID", id, err)
		}
	}
	equal(t, len(shelterluv.asked()), 0)
}

func TestARecordShelterluvDoesNotKnowIsNotFound(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/animals/9", status(http.StatusNotFound, []object{}))

	_, err := shelterluv.client().Animal(t.Context(), "9")

	if !errors.Is(err, ErrNotFound) || errors.Is(err, ErrUnsuccessful) {
		t.Fatalf("got %v, want a 404", err)
	}
	equal(t, err.Error(), "Shelterluv responded with HTTP 404")
}

func TestA403NamesTheScopeTheKeyLacks(t *testing.T) {
	shelterluv := newFake(t)
	client := shelterluv.client()
	ctx := t.Context()
	for _, path := range []string{"/api/v1/people", "/api/v1/people/7", "/api/v1/animals", "/api/v1/animals/7",
		"/api/v1/animals/7/events", "/api/v1/animals/7/vaccines", "/api/v1/events", "/api/v1/events/all",
		"/api/v1/vaccines", "/api/v3/partners/7", "/api/v1/things"} {
		shelterluv.on(path, status(http.StatusForbidden, ""))
	}

	scopes := map[string]error{}
	_, scopes["People"] = client.PeoplePage(ctx, PeopleQuery{})
	_, err := client.Person(ctx, "7")
	equal(t, err.Error(), scopes["People"].Error())
	scopes["Animals"] = failure(t, client.Animals(ctx, AnimalQuery{}))
	_, err = client.Animal(ctx, "7")
	equal(t, err.Error(), scopes["Animals"].Error())
	_, scopes["Events"] = client.AnimalEventsPage(ctx, "7", AnimalEventQuery{})
	_, err = client.EventsPage(ctx, EventQuery{})
	equal(t, err.Error(), scopes["Events"].Error())
	_, err = client.EventsPage(ctx, EventQuery{All: true})
	equal(t, err.Error(), scopes["Events"].Error())
	_, scopes["Vaccines"] = client.AnimalVaccinesPage(ctx, "7", VaccineQuery{})
	_, err = client.VaccinesPage(ctx, VaccineQuery{})
	equal(t, err.Error(), scopes["Vaccines"].Error())
	_, scopes["Partners"] = client.Partner(ctx, "7")

	for scope, err := range scopes {
		failed, _ := errors.AsType[*APIError](err)
		if failed == nil || !errors.Is(err, ErrAuthorization) || !errors.Is(err, ErrClient) {
			t.Fatalf("%s: got %v, want a 403", scope, err)
		}
		equal(t, failed.Status, 403)
		equal(t, err.Error(), "Shelterluv responded with HTTP 403: the API key has no "+scope+
			" scope. Grant it in Shelterluv under Configuration, Integrations, API Keys.")
	}

	_, err = client.Get(ctx, things, nil)
	equal(t, err.Error(), "Shelterluv responded with HTTP 403")
}

func TestA401FromAWalkIsAnAuthenticationErrorWithShelterluvsMessage(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/people", status(http.StatusUnauthorized, object{"success": 0, "error_message": "Invalid API key"}))

	err := failure(t, shelterluv.client().People(t.Context(), PeopleQuery{}))

	if !errors.Is(err, ErrAuthentication) {
		t.Fatalf("got %v, want an authentication error", err)
	}
	equal(t, err.Error(), "Shelterluv responded with HTTP 401: Invalid API key")
}

func TestAFailureReportedInsideA200ForAPageIsAnError(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/animals",
		ok(object{"success": 0, "error_message": "The selected status type is invalid."}))

	_, err := shelterluv.client().AnimalsPage(t.Context(), AnimalQuery{StatusType: "bogus"})

	if !errors.Is(err, ErrUnsuccessful) {
		t.Fatalf("got %v, want a failure inside a 200", err)
	}
	equal(t, err.Error(), "Shelterluv responded with HTTP 200: The selected status type is invalid.")
	same(t, shelterluv.asked(), []string{"/api/v1/animals?status_type=bogus"})
}

func TestAnimalsAreListedFilteredAndFound(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/animals?since=1672531199&sort=updated_at&status_type=in+custody",
		ok(envelope("animals", false, object{"Internal-ID": "1", "Name": "Camelia"})))
	shelterluv.on("/api/v1/animals?limit=100&status_type=publishable",
		ok(envelope("animals", false, object{"Internal-ID": "2", "Name": "Rex"})))
	shelterluv.on("/api/v1/animals?limit=100", ok(envelope("animals", false)))
	shelterluv.on("/api/v1/animals/1", ok(object{"Internal-ID": "1", "Type": "Cat"}))
	client := shelterluv.client()

	held, err := client.AnimalsPage(t.Context(), AnimalQuery{StatusType: StatusInCustody, Since: endOf2022, Sort: SortUpdatedAt})
	if err != nil {
		t.Fatal(err)
	}
	equal(t, held.Records[0].Name, "Camelia")

	listed := collect(t, client.Animals(t.Context(), AnimalQuery{StatusType: StatusPublishable}))
	equal(t, listed[0].Name, "Rex")
	equal(t, len(collect(t, client.Animals(t.Context(), AnimalQuery{}))), 0)

	found, err := client.Animal(t.Context(), "1")
	if err != nil {
		t.Fatal(err)
	}
	equal(t, found.InternalID, "1")
	equal(t, found.Type, AnimalCat)
}

func TestAnAnimalsEventsAndVaccinesAreUnderIt(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/animals/1/events?since=5", ok(envelope("events", false, object{"Type": "Outcome.Adoption"})))
	shelterluv.on("/api/v1/animals/1/events?limit=100", ok(envelope("events", false, object{"Type": "Intake.Stray"})))
	shelterluv.on("/api/v1/animals/1/vaccines?limit=100&status=overdue", ok(envelope("vaccines", false, object{"id": 382})))
	shelterluv.on("/api/v1/animals/1/vaccines?limit=2", ok(envelope("vaccines", false, object{"id": 383})))
	client := shelterluv.client()

	events, err := client.AnimalEventsPage(t.Context(), "1", AnimalEventQuery{Since: time.Unix(5, 0)})
	if err != nil {
		t.Fatal(err)
	}
	equal(t, events.Records[0].Type, EventOutcomeAdoption)
	equal(t, collect(t, client.AnimalEvents(t.Context(), "1", AnimalEventQuery{}))[0].Type, EventIntakeStray)

	equal(t, collect(t, client.AnimalVaccines(t.Context(), "1", VaccineQuery{Status: VaccineOverdue}))[0].ID, "382")
	vaccines, err := client.AnimalVaccinesPage(t.Context(), "1", VaccineQuery{Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	equal(t, vaccines.Records[0].ID, "383")
}

func TestEventsComeFromTheReportingFeedOrTheFullOne(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/events?since=7", ok(envelope("events", false, object{"Type": "Intake.Stray"})))
	shelterluv.on("/api/v1/events/all?limit=100", ok(envelope("events", false, object{"Type": "Intake.Service"})))
	client := shelterluv.client()

	counted, err := client.EventsPage(t.Context(), EventQuery{Since: time.Unix(7, 0)})
	if err != nil {
		t.Fatal(err)
	}
	equal(t, counted.Records[0].Type, EventIntakeStray)
	equal(t, collect(t, client.Events(t.Context(), EventQuery{All: true}))[0].Type, EventIntakeService)
}

func TestVaccinesAreListedByStatus(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/vaccines?status=scheduled", ok(envelope("vaccines", false, object{"id": 1})))
	shelterluv.on("/api/v1/vaccines?limit=100", ok(envelope("vaccines", false, object{"id": 2})))
	client := shelterluv.client()

	scheduled, err := client.VaccinesPage(t.Context(), VaccineQuery{Status: VaccineScheduled})
	if err != nil {
		t.Fatal(err)
	}
	equal(t, scheduled.Records[0].ID, "1")
	equal(t, collect(t, client.Vaccines(t.Context(), VaccineQuery{}))[0].ID, "2")
}

func TestAPartnerIsFoundOnTheV3Endpoint(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v3/partners/372321", ok(object{"name": "AWL", "internal_id": 372321, "contacts": []object{}}))

	partner, err := shelterluv.client().Partner(t.Context(), "372321")
	if err != nil {
		t.Fatal(err)
	}
	equal(t, partner.Name, "AWL")
	equal(t, partner.InternalID, "372321")
}

func TestAZeroTimeIsNoFilterButTheStartOf1970IsOne(t *testing.T) {
	shelterluv := newFake(t)
	shelterluv.on("/api/v1/events", ok(envelope("events", false)))
	shelterluv.on("/api/v1/events?since=0", ok(envelope("events", false)))
	client := shelterluv.client()

	if _, err := client.EventsPage(t.Context(), EventQuery{}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.EventsPage(t.Context(), EventQuery{Since: time.Unix(0, 0)}); err != nil {
		t.Fatal(err)
	}
	same(t, shelterluv.asked(), []string{"/api/v1/events", "/api/v1/events?since=0"})
}
