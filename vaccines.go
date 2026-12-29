package shelterluv

import (
	"context"
	"encoding/json"
	"iter"
	"net/url"
	"time"
)

const vaccinesPath = "api/v1/vaccines"

// What VaccineQuery.Status may be.
const (
	// VaccineCompleted lists the doses given, the latest first. It is what
	// Shelterluv lists when no status is asked for.
	VaccineCompleted = "completed"

	// VaccineScheduled lists the doses to come, the soonest first.
	VaccineScheduled = "scheduled"

	// VaccineOverdue lists the doses that were scheduled and not given.
	VaccineOverdue = "overdue"
)

// VaccineQuery says which vaccines to list, of the shelter's or of one
// animal's.
type VaccineQuery struct {
	// Status is VaccineCompleted, VaccineScheduled or VaccineOverdue.
	Status string

	// Limit (at most MaxLimit) and Offset choose the page. A walk of the
	// whole feed starts at Offset and sets the limit itself.
	Limit, Offset int
}

func (q VaccineQuery) listing(path string, pathErr error) listing {
	set := filters{}.text("status", q.Status)
	return listing{scope: "vaccines", key: "vaccines", path: path, filters: url.Values(set), err: pathErr}
}

// VaccinesPage fetches one page of the vaccines scheduled or given by the
// shelter.
func (c *Client) VaccinesPage(ctx context.Context, query VaccineQuery) (*Page[Vaccine], error) {
	return page[Vaccine](ctx, c, query.listing(vaccinesPath, nil), query.Offset, query.Limit)
}

// Vaccines walks every vaccine the query matches, as Animals walks animals.
func (c *Client) Vaccines(ctx context.Context, query VaccineQuery) iter.Seq2[Vaccine, error] {
	return every[Vaccine](ctx, c, query.listing(vaccinesPath, nil), query.Offset)
}

// A Vaccine is one dose, scheduled or given. Unlike the other feeds, this
// one names its fields in snake_case.
type Vaccine struct {
	ID string `json:"id"`

	// AnimalID is the Internal-ID of the animal.
	AnimalID         string    `json:"animal_id"`
	Product          string    `json:"product"`
	Type             string    `json:"type"`
	Manufacturer     string    `json:"manufacturer"`
	Lot              string    `json:"lot"`
	ProductExpiresAt time.Time `json:"product_expires_at,omitzero"`
	Route            string    `json:"route"`
	Site             string    `json:"site"`
	Notes            string    `json:"notes"`
	VaccinatedBy     string    `json:"vaccinated_by"`

	// CompletedAt is zero for a dose not yet given.
	CompletedAt     time.Time `json:"completed_at,omitzero"`
	ScheduledFor    time.Time `json:"scheduled_for,omitzero"`
	RabiesTagNumber string    `json:"rabies_tag_number"`
	SupervisingVet  string    `json:"supervising_vet"`
	Clinic          string    `json:"clinic"`

	// Raw is the object as Shelterluv sent it; see Animal.Raw.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads a vaccine as Shelterluv writes one, as forgivingly as
// Animal.UnmarshalJSON.
func (v *Vaccine) UnmarshalJSON(data []byte) error { return decodeRecord(data, v, &v.Raw) }

// String names the vaccine briefly, for a log line.
func (v Vaccine) String() string {
	return describe("Vaccine", "ID", v.ID, "AnimalID", v.AnimalID, "Product", v.Product)
}

// IsCompleted tells whether the dose has been given.
func (v Vaccine) IsCompleted() bool { return !v.CompletedAt.IsZero() }
