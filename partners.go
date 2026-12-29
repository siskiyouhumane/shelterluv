package shelterluv

import (
	"context"
	"encoding/json"
)

const partnersPath = "api/v3/partners"

// Partner fetches one partner organization: another shelter or rescue that
// animals come from and go to. Partners can be read only one at a time, by
// the id an event's associated records give (Event.PartnerIDs).
func (c *Client) Partner(ctx context.Context, id string) (Partner, error) {
	path, err := recordPath(partnersPath, id)
	return one[Partner](ctx, c, "partners", path, err)
}

// A Partner is a partner organization.
type Partner struct {
	Name       string           `json:"name"`
	InternalID string           `json:"internal_id"`
	Contacts   []PartnerContact `json:"contacts"`

	// Raw is the object as Shelterluv sent it; see Animal.Raw.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads a partner as Shelterluv writes one, as forgivingly as
// Animal.UnmarshalJSON.
func (p *Partner) UnmarshalJSON(data []byte) error { return decodeRecord(data, p, &p.Raw) }

// String names the partner briefly, for a log line.
func (p Partner) String() string {
	return describe("Partner", "InternalID", p.InternalID, "Name", p.Name)
}

// A PartnerContact is a contact at a partner organization.
type PartnerContact struct {
	Name       string `json:"name"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	InternalID string `json:"internal_id"`
}

// UnmarshalJSON reads a contact as Shelterluv writes one, as forgivingly as
// Animal.UnmarshalJSON.
func (c *PartnerContact) UnmarshalJSON(data []byte) error { return decodeRecord(data, c, nil) }
