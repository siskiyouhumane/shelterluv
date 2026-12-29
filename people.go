package shelterluv

import (
	"context"
	"encoding/json"
	"iter"
	"net/url"
	"strings"
	"time"
)

const peoplePath = "api/v1/people"

// PersonTypeAdopter, as PeopleQuery.Type, keeps only people who have
// adopted.
const PersonTypeAdopter = "adopter"

// PeopleQuery says which people to list. The zero value lists everyone with
// a record: adopters, fosters, volunteers, donors, surrenderers.
type PeopleQuery struct {
	// Type is PersonTypeAdopter or nothing.
	Type string

	// From keeps the people added since that moment or, with Type set to
	// PersonTypeAdopter, the people who adopted since it. Someone who
	// adopted last week but was added years ago is found only the second
	// way.
	From time.Time

	// Limit (at most MaxLimit) and Offset choose the page. A walk of the
	// whole feed starts at Offset and sets the limit itself.
	Limit, Offset int
}

func (q PeopleQuery) listing() listing {
	set := filters{}.text("type", q.Type).time("from", q.From)
	return listing{scope: "people", key: "people", path: peoplePath, filters: url.Values(set)}
}

// PeoplePage fetches one page of the people feed, the most recently added
// first.
func (c *Client) PeoplePage(ctx context.Context, query PeopleQuery) (*Page[Person], error) {
	return page[Person](ctx, c, query.listing(), query.Offset, query.Limit)
}

// People walks everyone the query matches, as Animals walks animals.
func (c *Client) People(ctx context.Context, query PeopleQuery) iter.Seq2[Person, error] {
	return every[Person](ctx, c, query.listing(), query.Offset)
}

// Person fetches one person by their Internal-ID. Shelterluv answers an id
// it does not know with a 404, which matches ErrNotFound.
func (c *Client) Person(ctx context.Context, internalID string) (Person, error) {
	path, err := recordPath(peoplePath, internalID)
	return one[Person](ctx, c, "people", path, err)
}

// A Person is a person as the people feed and the person endpoint describe
// one. InternalID is Shelterluv's stable key; ID is the number shown on the
// person's profile, without the shelter's prefix.
type Person struct {
	InternalID  string       `json:"Internal-ID"`
	ID          string       `json:"ID"`
	FirstName   string       `json:"Firstname"`
	LastName    string       `json:"Lastname"`
	PreviousIDs []PreviousID `json:"PreviousIds"`
	Associated  string       `json:"Associated"`
	Street      string       `json:"Street"`
	Apartment   string       `json:"Apartment"`
	City        string       `json:"City"`
	State       string       `json:"State"`
	Zip         string       `json:"Zip"`
	Email       string       `json:"Email"`
	Phone       string       `json:"Phone"`

	// AnimalIDs holds the Internal-IDs of the animals the person adopted.
	AnimalIDs        []string `json:"Animal_ids"`
	MarketingConsent string   `json:"MarketingConsent"`

	// Attributes is not in Shelterluv's description of the feed, but a
	// shelter's own person attributes, and the Dangerous flag, have been
	// seen on records.
	Attributes []Attribute `json:"Attributes"`

	// Raw is the object as Shelterluv sent it; see Animal.Raw.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads a person as Shelterluv writes one, as forgivingly as
// Animal.UnmarshalJSON.
func (p *Person) UnmarshalJSON(data []byte) error { return decodeRecord(data, p, &p.Raw) }

// String names the person by their ids alone: a log is no place for a name
// or an address.
func (p Person) String() string {
	return describe("Person", "InternalID", p.InternalID, "ID", p.ID)
}

// Name is the person's first and last names together.
func (p Person) Name() string {
	return strings.Join(strings.Fields(p.FirstName+" "+p.LastName), " ")
}

// IsAdopter tells whether the person has adopted an animal.
func (p Person) IsAdopter() bool { return len(p.AnimalIDs) > 0 }

// AttributeNames lists the names of the person's attributes.
func (p Person) AttributeNames() []string { return attributeNames(p.Attributes) }
