package shelterluv

import (
	"context"
	"encoding/json"
	"iter"
	"net/url"
	"strings"
	"time"
)

const animalsPath = "api/v1/animals"

// What AnimalQuery.StatusType may be.
const (
	// StatusInCustody keeps the shelter's current inventory.
	StatusInCustody = "in custody"

	// StatusPublishable keeps the animals marked to publish, usually those
	// up for adoption.
	StatusPublishable = "publishable"
)

// SortUpdatedAt, as AnimalQuery.Sort, lists animals by when they were last
// updated and makes Since mean updated since.
const SortUpdatedAt = "updated_at"

// The two values of Animal.Type that can be counted on. Any other animal has
// its species there, as the shelter recorded it: "Rabbit, Domestic",
// "Ferret".
const (
	AnimalDog = "Dog"
	AnimalCat = "Cat"
)

// AnimalTypes lists the types of animal Shelterluv documents. The feed does
// not keep to them: see AnimalDog.
var AnimalTypes = []string{
	AnimalDog, AnimalCat, "Bird", "Rabbit", "Equine", "Barnyard", "Small Mammal", "Large Mammal", "Exotic/Other",
}

// AnimalQuery says which animals to list. The zero value lists every animal
// the shelter ever took in.
type AnimalQuery struct {
	// StatusType is StatusInCustody or StatusPublishable.
	StatusType string

	// Since keeps the animals with an intake after that moment or, with
	// Sort set to SortUpdatedAt, those updated since.
	Since time.Time

	// Sort is SortUpdatedAt or nothing.
	Sort string

	// Limit (at most MaxLimit) and Offset choose the page. A walk of the
	// whole feed starts at Offset and sets the limit itself.
	Limit, Offset int
}

func (q AnimalQuery) listing() listing {
	set := filters{}.text("status_type", q.StatusType).time("since", q.Since).text("sort", q.Sort)
	return listing{scope: "animals", key: "animals", path: animalsPath, filters: url.Values(set)}
}

// AnimalsPage fetches one page of the animals feed.
//
// Shelterluv serves this feed from a cache refreshed every 30 minutes, so a
// change to an existing animal can take that long to show. New animals show
// at once.
func (c *Client) AnimalsPage(ctx context.Context, query AnimalQuery) (*Page[Animal], error) {
	return page[Animal](ctx, c, query.listing(), query.Offset, query.Limit)
}

// Animals walks every animal the query matches, page after page. A page is
// fetched when the loop reaches it, and a failure comes as the last pair,
// with a zero Animal.
func (c *Client) Animals(ctx context.Context, query AnimalQuery) iter.Seq2[Animal, error] {
	return every[Animal](ctx, c, query.listing(), query.Offset)
}

// Animal fetches one animal by its Internal-ID. Shelterluv answers an id it
// does not know with a 404, which matches ErrNotFound.
func (c *Client) Animal(ctx context.Context, internalID string) (Animal, error) {
	path, err := recordPath(animalsPath, internalID)
	return one[Animal](ctx, c, "animals", path, err)
}

// AnimalEventQuery says which of one animal's events to list.
type AnimalEventQuery struct {
	// Since keeps the events after that moment.
	Since time.Time

	// Limit (at most MaxLimit) and Offset choose the page. A walk of the
	// whole feed starts at Offset and sets the limit itself.
	Limit, Offset int
}

func (q AnimalEventQuery) listing(animalID string) listing {
	path, err := recordPath(animalsPath, animalID, "events")
	set := filters{}.time("since", q.Since)
	return listing{scope: "events", key: "events", path: path, filters: url.Values(set), err: err}
}

// AnimalEventsPage fetches one page of the intake and outcome events of the
// animal with that Internal-ID.
func (c *Client) AnimalEventsPage(ctx context.Context, animalID string, query AnimalEventQuery) (*Page[Event], error) {
	return page[Event](ctx, c, query.listing(animalID), query.Offset, query.Limit)
}

// AnimalEvents walks every event of one animal that the query matches, as
// Animals walks animals.
func (c *Client) AnimalEvents(ctx context.Context, animalID string, query AnimalEventQuery) iter.Seq2[Event, error] {
	return every[Event](ctx, c, query.listing(animalID), query.Offset)
}

// AnimalVaccinesPage fetches one page of the vaccines scheduled for or given
// to the animal with that Internal-ID.
func (c *Client) AnimalVaccinesPage(ctx context.Context, animalID string, query VaccineQuery) (*Page[Vaccine], error) {
	path, err := recordPath(animalsPath, animalID, "vaccines")
	return page[Vaccine](ctx, c, query.listing(path, err), query.Offset, query.Limit)
}

// AnimalVaccines walks every vaccine of one animal that the query matches,
// as Animals walks animals.
func (c *Client) AnimalVaccines(ctx context.Context, animalID string, query VaccineQuery) iter.Seq2[Vaccine, error] {
	path, err := recordPath(animalsPath, animalID, "vaccines")
	return every[Vaccine](ctx, c, query.listing(path, err), query.Offset)
}

// An Animal is an animal as the animals feed and the animal endpoint
// describe one. InternalID is Shelterluv's stable key, and what Animal and
// an event's records go by; ID is the number staff see.
type Animal struct {
	InternalID    string `json:"Internal-ID"`
	ID            string `json:"ID"`
	Name          string `json:"Name"`
	LitterGroupID string `json:"LitterGroupId"`

	// Type is AnimalDog, AnimalCat or, for any other animal, its species.
	Type string `json:"Type"`

	// CurrentLocation is nil when Shelterluv gives none, as for an animal
	// in foster.
	CurrentLocation *Location `json:"CurrentLocation"`
	Campus          string    `json:"Campus"`
	Sex             string    `json:"Sex"`
	Status          string    `json:"Status"`
	InFoster        bool      `json:"InFoster"`

	// AssociatedPerson is the person Shelterluv ties to the animal, such
	// as a foster parent, or nil.
	AssociatedPerson *AssociatedPerson `json:"AssociatedPerson"`

	// CurrentWeightPounds is zero when no weight is recorded.
	CurrentWeightPounds float64 `json:"CurrentWeightPounds"`
	Size                string  `json:"Size"`

	// Altered is "Yes", "No" or "Unknown": see IsAltered.
	Altered   string    `json:"Altered"`
	BornAt    time.Time `json:"DOBUnixTime,omitzero"`
	AgeMonths int       `json:"Age"`

	// CoverPhoto and Photos hold the addresses of images.
	CoverPhoto string   `json:"CoverPhoto"`
	Photos     []string `json:"Photos"`
	Videos     []Video  `json:"Videos"`
	Breed      string   `json:"Breed"`
	Color      string   `json:"Color"`
	Pattern    string   `json:"Pattern"`

	// AdoptionFeeGroup is nil for an animal with no fee set.
	AdoptionFeeGroup *AdoptionFeeGroup `json:"AdoptionFeeGroup"`
	Description      string            `json:"Description"`
	PreviousIDs      []PreviousID      `json:"PreviousIds"`
	Microchips       []Microchip       `json:"Microchips"`
	LastIntakeAt     time.Time         `json:"LastIntakeUnixTime,omitzero"`
	Attributes       []Attribute       `json:"Attributes"`
	LastUpdatedAt    time.Time         `json:"LastUpdatedUnixTime,omitzero"`

	// Raw is the object as Shelterluv sent it, with every field under its
	// own name, including any this struct has no field for. It is nil for
	// an Animal that was not read from JSON.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads an animal as Shelterluv writes one, forgiving how it
// varies: a timestamp may be a number or a string of digits, a flag true, 1
// or "Yes", and a field of an unexpected type reads as zero and is still to
// be found in Raw.
func (a *Animal) UnmarshalJSON(data []byte) error { return decodeRecord(data, a, &a.Raw) }

// String names the animal briefly, for a log line.
func (a Animal) String() string {
	return describe("Animal", "InternalID", a.InternalID, "ID", a.ID, "Name", a.Name)
}

// IsAltered tells whether the animal is spayed or neutered. Known is false
// when Shelterluv says "Unknown", or nothing.
func (a Animal) IsAltered() (altered, known bool) {
	switch strings.ToLower(a.Altered) {
	case "yes":
		return true, true
	case "no":
		return false, true
	}
	return false, false
}

// AttributeNames lists the names of the animal's attributes.
func (a Animal) AttributeNames() []string { return attributeNames(a.Attributes) }

// A Location is where in the shelter an animal is, from the broadest tier
// down. The tiers a shelter does not use are blank.
type Location struct {
	Tier1 string `json:"Tier1"`
	Tier2 string `json:"Tier2"`
	Tier3 string `json:"Tier3"`
	Tier4 string `json:"Tier4"`
}

// UnmarshalJSON reads a location as Shelterluv writes one, as forgivingly as
// Animal.UnmarshalJSON.
func (l *Location) UnmarshalJSON(data []byte) error { return decodeRecord(data, l, nil) }

// An Attribute is one set on an animal or a person, such as
// "Foster-to-Adopt".
type Attribute struct {
	InternalID string `json:"Internal-ID"`
	Name       string `json:"AttributeName"`

	// Publish says whether the shelter marked the attribute to be shown to
	// the public.
	Publish bool `json:"Publish"`
}

// UnmarshalJSON reads an attribute as Shelterluv writes one, as forgivingly as
// Animal.UnmarshalJSON.
func (a *Attribute) UnmarshalJSON(data []byte) error { return decodeRecord(data, a, nil) }

func attributeNames(attributes []Attribute) []string {
	var names []string
	for _, attribute := range attributes {
		if attribute.Name != "" {
			names = append(names, attribute.Name)
		}
	}
	return names
}

// An AssociatedPerson is a person Shelterluv ties to an animal, such as the
// foster parent the animal is out with.
type AssociatedPerson struct {
	FirstName        string    `json:"FirstName"`
	LastName         string    `json:"LastName"`
	OutAt            time.Time `json:"OutDateUnixTime,omitzero"`
	RelationshipType string    `json:"RelationshipType"`
}

// UnmarshalJSON reads an associated person as Shelterluv writes one, as
// forgivingly as Animal.UnmarshalJSON.
func (p *AssociatedPerson) UnmarshalJSON(data []byte) error { return decodeRecord(data, p, nil) }

// A PreviousID is an id another system gave an animal or a person.
type PreviousID struct {
	Value          string `json:"IdValue"`
	Type           string `json:"Type"`
	IssuingShelter string `json:"IssuingShelter"`
}

// UnmarshalJSON reads a previous id as Shelterluv writes one, as forgivingly
// as Animal.UnmarshalJSON.
func (p *PreviousID) UnmarshalJSON(data []byte) error { return decodeRecord(data, p, nil) }

// A Microchip is one implanted in an animal.
type Microchip struct {
	ID          string    `json:"Id"`
	Issuer      string    `json:"Issuer"`
	ImplantedAt time.Time `json:"ImplantUnixTime,omitzero"`
}

// UnmarshalJSON reads a microchip as Shelterluv writes one, as forgivingly as
// Animal.UnmarshalJSON.
func (m *Microchip) UnmarshalJSON(data []byte) error { return decodeRecord(data, m, nil) }

// An AdoptionFeeGroup is the fee group an animal is adopted under.
type AdoptionFeeGroup struct {
	ID       string  `json:"Id"`
	Name     string  `json:"Name"`
	Price    float64 `json:"Price"`
	Discount float64 `json:"Discount"`
	Tax      float64 `json:"Tax"`
	Variable bool    `json:"IsVariable"`
}

// UnmarshalJSON reads a fee group as Shelterluv writes one, as forgivingly as
// Animal.UnmarshalJSON.
func (g *AdoptionFeeGroup) UnmarshalJSON(data []byte) error { return decodeRecord(data, g, nil) }

// A Video is a published video of an animal.
type Video struct {
	VideoID    string `json:"VideoId"`
	EmbedURL   string `json:"EmbedUrl"`
	YouTubeURL string `json:"YoutubeUrl"`
	ThumbURL   string `json:"ThumbUrl"`
}

// UnmarshalJSON reads a video as Shelterluv writes one, as forgivingly as
// Animal.UnmarshalJSON.
func (v *Video) UnmarshalJSON(data []byte) error { return decodeRecord(data, v, nil) }
