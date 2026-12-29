package shelterluv

import (
	"context"
	"encoding/json"
	"iter"
	"net/url"
	"strings"
	"time"
)

const (
	eventsPath    = "api/v1/events"
	allEventsPath = "api/v1/events/all"
)

// What Event.Type may be.
const (
	EventIntakeStray                     = "Intake.Stray"
	EventIntakeTransfer                  = "Intake.Transfer"
	EventIntakeBornInCare                = "Intake.BornInCare"
	EventIntakeReturn                    = "Intake.Return"
	EventIntakeOwnerSurrender            = "Intake.OwnerSurrender"
	EventIntakeService                   = "Intake.Service"
	EventIntakeFeralWildlife             = "Intake.FeralWildlife"
	EventIntakeFosterReturn              = "Intake.FosterReturn"
	EventOutcomeTransfer                 = "Outcome.Transfer"
	EventOutcomeAdoption                 = "Outcome.Adoption"
	EventOutcomeService                  = "Outcome.Service"
	EventOutcomeFeralWildlife            = "Outcome.FeralWildlife"
	EventOutcomeReturnToOwner            = "Outcome.ReturnToOwner"
	EventOutcomeUnassistedDeathInCustody = "Outcome.UnassistedDeathInCustody"
	EventOutcomeEuthanasia               = "Outcome.Euthanasia"
	EventOutcomeLost                     = "Outcome.Lost"
	EventOutcomeFoster                   = "Outcome.Foster"
	EventFoster                          = "Foster"
)

// EventTypes lists every type of event Shelterluv knows.
var EventTypes = []string{
	EventIntakeStray, EventIntakeTransfer, EventIntakeBornInCare, EventIntakeReturn, EventIntakeOwnerSurrender,
	EventIntakeService, EventIntakeFeralWildlife, EventIntakeFosterReturn, EventOutcomeTransfer,
	EventOutcomeAdoption, EventOutcomeService, EventOutcomeFeralWildlife, EventOutcomeReturnToOwner,
	EventOutcomeUnassistedDeathInCustody, EventOutcomeEuthanasia, EventOutcomeLost, EventOutcomeFoster,
	EventFoster,
}

// What AssociatedRecord.Type may be.
const (
	RecordAnimal  = "Animal"
	RecordPerson  = "Person"
	RecordPartner = "Partner"
)

// EventQuery says which of the shelter's events to list.
type EventQuery struct {
	// Since keeps the events after that moment.
	Since time.Time

	// All includes the events that don't count toward reporting numbers,
	// such as service intakes. Without it only those that count are listed.
	All bool

	// Limit (at most MaxLimit) and Offset choose the page. A walk of the
	// whole feed starts at Offset and sets the limit itself.
	Limit, Offset int
}

func (q EventQuery) listing() listing {
	path := eventsPath
	if q.All {
		path = allEventsPath
	}
	set := filters{}.time("since", q.Since)
	return listing{scope: "events", key: "events", path: path, filters: url.Values(set)}
}

// EventsPage fetches one page of the shelter's intake and outcome events,
// the latest first.
func (c *Client) EventsPage(ctx context.Context, query EventQuery) (*Page[Event], error) {
	return page[Event](ctx, c, query.listing(), query.Offset, query.Limit)
}

// Events walks every event the query matches, as Animals walks animals.
func (c *Client) Events(ctx context.Context, query EventQuery) iter.Seq2[Event, error] {
	return every[Event](ctx, c, query.listing(), query.Offset)
}

// An Event is an intake, an outcome or a foster placement.
type Event struct {
	// Type is one of EventTypes.
	Type    string    `json:"Type"`
	Subtype string    `json:"Subtype"`
	Time    time.Time `json:"Time,omitzero"`

	// User is the member of staff who recorded the event.
	User string `json:"User"`

	// AssociatedRecords names whom the event concerns: see AnimalIDs,
	// PersonIDs and PartnerIDs.
	AssociatedRecords []AssociatedRecord `json:"AssociatedRecords"`

	// Jurisdiction is the one the intake or outcome was recorded under, or
	// nil.
	Jurisdiction *Jurisdiction `json:"Jurisdiction"`

	// Raw is the object as Shelterluv sent it; see Animal.Raw.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads an event as Shelterluv writes one, as forgivingly as
// Animal.UnmarshalJSON.
func (e *Event) UnmarshalJSON(data []byte) error { return decodeRecord(data, e, &e.Raw) }

// String names the event briefly, for a log line.
func (e Event) String() string {
	return describe("Event", "Type", e.Type, "Time", e.Time.Format(time.RFC3339))
}

// IsIntake tells whether the event brought an animal in.
func (e Event) IsIntake() bool { return strings.HasPrefix(e.Type, "Intake.") }

// IsOutcome tells whether the event saw an animal out.
func (e Event) IsOutcome() bool { return strings.HasPrefix(e.Type, "Outcome.") }

// IsAdoption tells whether the event is an adoption.
func (e Event) IsAdoption() bool { return e.Type == EventOutcomeAdoption }

// IDsOf lists the ids of the event's associated records of one type:
// RecordAnimal, RecordPerson or RecordPartner.
func (e Event) IDsOf(recordType string) []string {
	var ids []string
	for _, record := range e.AssociatedRecords {
		if record.Type == recordType {
			ids = append(ids, record.ID)
		}
	}
	return ids
}

// AnimalIDs lists the Internal-IDs of the animals the event concerns.
func (e Event) AnimalIDs() []string { return e.IDsOf(RecordAnimal) }

// PersonIDs lists the Internal-IDs of the people the event concerns.
func (e Event) PersonIDs() []string { return e.IDsOf(RecordPerson) }

// PartnerIDs lists the ids of the partners the event concerns, which are
// what Client.Partner takes.
func (e Event) PartnerIDs() []string { return e.IDsOf(RecordPartner) }

// An AssociatedRecord is a record an event concerns, by type and id.
type AssociatedRecord struct {
	// Type is RecordAnimal, RecordPerson or RecordPartner.
	Type string `json:"Type"`
	ID   string `json:"Id"`
}

// UnmarshalJSON reads an associated record as Shelterluv writes one, as
// forgivingly as Animal.UnmarshalJSON.
func (r *AssociatedRecord) UnmarshalJSON(data []byte) error { return decodeRecord(data, r, nil) }

// A Jurisdiction is the one an intake or outcome was recorded under.
type Jurisdiction struct {
	ID   string `json:"Id"`
	Name string `json:"Name"`
}

// UnmarshalJSON reads a jurisdiction as Shelterluv writes one, as forgivingly
// as Animal.UnmarshalJSON.
func (j *Jurisdiction) UnmarshalJSON(data []byte) error { return decodeRecord(data, j, nil) }
