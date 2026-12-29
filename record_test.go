package shelterluv

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

// decode reads a record from JSON written out in a test.
func decode[T any](t *testing.T, text string) T {
	t.Helper()
	var record T
	if err := json.Unmarshal([]byte(text), &record); err != nil {
		t.Fatalf("%s: %v", text, err)
	}
	return record
}

var endOf2022 = time.Date(2022, 12, 31, 23, 59, 59, 0, time.UTC)

func TestFieldsAreReachableAsGoFieldsAndUnderTheAPIsNames(t *testing.T) {
	found := decode[Person](t, `{"Internal-ID": "1503822", "ID": "381", "Firstname": "Pat", "Lastname": "Adopter",
		"Email": "pat@example.com", "Something": "new"}`)

	equal(t, found.InternalID, "1503822")
	equal(t, found.ID, "381")
	equal(t, found.Name(), "Pat Adopter")
	equal(t, found.Email, "pat@example.com")
	equal(t, found.Phone, "")

	var raw map[string]string
	if err := json.Unmarshal(found.Raw, &raw); err != nil {
		t.Fatal(err)
	}
	equal(t, raw["Email"], "pat@example.com")
	equal(t, raw["Something"], "new")
}

func TestANameIsWhateverPartsThereAre(t *testing.T) {
	equal(t, Person{FirstName: " Pat ", LastName: ""}.Name(), "Pat")
	equal(t, Person{LastName: "Adopter"}.Name(), "Adopter")
	equal(t, Person{}.Name(), "")
}

func TestAnIDIsAStringHoweverItWasWritten(t *testing.T) {
	equal(t, decode[Person](t, `{"Internal-ID": 1503822}`).InternalID, "1503822")
	equal(t, decode[Vaccine](t, `{"id": 382, "animal_id": 90071992547409931}`).AnimalID, "90071992547409931")
	equal(t, decode[Animal](t, `{"LitterGroupId": 77}`).LitterGroupID, "77")
	equal(t, decode[Animal](t, `{"LitterGroupId": null}`).LitterGroupID, "")
}

func TestUnixTimestampsBecomeUTCTimesWhetherNumbersOrStrings(t *testing.T) {
	animal := decode[Animal](t, `{"DOBUnixTime": 1672531199, "LastIntakeUnixTime": "1672531199",
		"LastUpdatedUnixTime": "soon"}`)

	equal(t, animal.BornAt, endOf2022)
	equal(t, animal.BornAt.Location(), time.UTC)
	equal(t, animal.LastIntakeAt, endOf2022)
	if !animal.LastUpdatedAt.IsZero() {
		t.Errorf("a time that is no time read as %s", animal.LastUpdatedAt)
	}
	if !strings.Contains(string(animal.Raw), `"soon"`) {
		t.Error("what could not be read is not in Raw")
	}

	for _, unset := range []string{`{}`, `{"DOBUnixTime": null}`, `{"DOBUnixTime": ""}`, `{"DOBUnixTime": " "}`,
		`{"DOBUnixTime": "1e9"}`, `{"DOBUnixTime": true}`, `{"DOBUnixTime": []}`} {
		if born := decode[Animal](t, unset).BornAt; !born.IsZero() {
			t.Errorf("%s read as %s", unset, born)
		}
	}
	equal(t, decode[Animal](t, `{"DOBUnixTime": "1672531199.5"}`).BornAt, endOf2022.Add(500*time.Millisecond))
	equal(t, decode[Animal](t, `{"DOBUnixTime": " -1 "}`).BornAt, time.Date(1969, 12, 31, 23, 59, 59, 0, time.UTC))
	equal(t, decode[Animal](t, `{"DOBUnixTime": 0}`).BornAt, time.Unix(0, 0).UTC())
}

func TestFlagsAreReadHoweverTheyAreSpelled(t *testing.T) {
	for spelling, want := range map[string]bool{`true`: true, `1`: true, `"1"`: true, `"true"`: true, `"Yes"`: true,
		`" y "`: true, `false`: false, `0`: false, `"0"`: false, `"No"`: false, `""`: false, `null`: false, `2`: false,
		`[]`: false} {
		if got := decode[Attribute](t, `{"Publish": `+spelling+`}`).Publish; got != want {
			t.Errorf("Publish %s read as %v", spelling, got)
		}
	}
	equal(t, decode[Animal](t, `{"InFoster": true}`).InFoster, true)
	equal(t, decode[Animal](t, `{}`).InFoster, false)
}

func TestAlteredReadsYesNoAndUnknown(t *testing.T) {
	for said, want := range map[string][2]bool{"Yes": {true, true}, "No": {false, true}, "Unknown": {false, false},
		"": {false, false}} {
		altered, known := Animal{Altered: said}.IsAltered()
		if got := [2]bool{altered, known}; got != want {
			t.Errorf("%q read as altered %v, known %v", said, altered, known)
		}
	}
}

func TestNumbersAreReadWhetherNumbersOrStrings(t *testing.T) {
	for written, want := range map[string]float64{`"44.5"`: 44.5, `"120"`: 120, `7`: 7, `7.25`: 7.25, `""`: 0,
		`null`: 0, `"heavy"`: 0, `"NaN"`: 0, `"Inf"`: 0} {
		if got := decode[Animal](t, `{"CurrentWeightPounds": `+written+`}`).CurrentWeightPounds; got != want {
			t.Errorf("a weight of %s read as %v", written, got)
		}
	}
	equal(t, decode[Animal](t, `{"Age": 62}`).AgeMonths, 62)
	equal(t, decode[Animal](t, `{"Age": "62"}`).AgeMonths, 62)
}

func TestNestedObjectsBecomeRecordsEvenWhenDoublyListed(t *testing.T) {
	animal := decode[Animal](t, `{
		"Attributes": [{"Internal-ID": "20182", "AttributeName": "Foster-to-Adopt", "Publish": "Yes"}],
		"Videos": [[{"VideoId": "dQw4w9WgXcQ"}]],
		"AssociatedPerson": {"FirstName": "Sam", "OutDateUnixTime": 1672531199, "RelationshipType": "foster"}}`)

	same(t, animal.AttributeNames(), []string{"Foster-to-Adopt"})
	equal(t, animal.Attributes[0].InternalID, "20182")
	equal(t, animal.Attributes[0].Publish, true)
	equal(t, len(animal.Videos), 1)
	equal(t, animal.Videos[0].VideoID, "dQw4w9WgXcQ")
	equal(t, animal.AssociatedPerson.RelationshipType, "foster")
	equal(t, animal.AssociatedPerson.OutAt, endOf2022)
	equal(t, len(decode[Animal](t, `{}`).Microchips), 0)
}

func TestAnObjectThatIsNotThereIsNil(t *testing.T) {
	for _, absent := range []string{`{}`, `{"AssociatedPerson": {}}`, `{"AssociatedPerson": null}`,
		`{"AssociatedPerson": []}`, `{"AssociatedPerson": ""}`} {
		if someone := decode[Animal](t, absent).AssociatedPerson; someone != nil {
			t.Errorf("%s read as %+v", absent, someone)
		}
	}
	equal(t, decode[Animal](t, `{"AssociatedPerson": [{"FirstName": "Sam"}]}`).AssociatedPerson.FirstName, "Sam")
	equal(t, decode[Animal](t, `{"Attributes": {"AttributeName": "Shy"}}`).Attributes[0].Name, "Shy")
}

func TestAFieldOfAnUnexpectedTypeDoesNotCostTheRecord(t *testing.T) {
	animal := decode[Animal](t, `{"Name": "Camelia", "Breed": ["Shepherd"], "Photos": "https://example.com/1.jpg",
		"Videos": "none", "Description": {"text": "Sweet"}, "Sex": 3, "Color": false, "Age": "old",
		"Attributes": [null, "Shy", 4, {"AttributeName": "Gentle"}]}`)

	equal(t, animal.Name, "Camelia")
	equal(t, animal.Breed, "")
	same(t, animal.Photos, []string{"https://example.com/1.jpg"})
	equal(t, len(animal.Videos), 0)
	equal(t, animal.Description, "")
	equal(t, animal.Sex, "3")
	equal(t, animal.Color, "false")
	equal(t, animal.AgeMonths, 0)
	same(t, animal.AttributeNames(), []string{"Gentle"})
}

// An animal with the fields and types the animals feed was seen to send in
// December 2026, and made-up values.
const camelia = `{
	"Internal-ID": "1481482", "ID": "53042", "Name": "Camelia", "LitterGroupId": null, "Type": "Dog",
	"CurrentLocation": {"Tier1": "Dog Kennels", "Tier2": "Kennel 4"},
	"Sex": "Female", "Status": "Available In Shelter", "InFoster": false,
	"AssociatedPerson": {},
	"CurrentWeightPounds": "44.5", "Size": "Medium (25-59)", "Altered": "Yes",
	"DOBUnixTime": 1672531199, "Age": 47,
	"CoverPhoto": "https://example.com/photos/1.jpg",
	"Photos": ["https://example.com/photos/1.jpg", "https://example.com/photos/2.jpg"],
	"Videos": [{"VideoId": "dQw4w9WgXcQ", "EmbedUrl": "https://www.youtube.com/embed/dQw4w9WgXcQ",
		"YoutubeUrl": "https://www.youtube.com/watch?v=dQw4w9WgXcQ", "ThumbUrl": "https://example.com/thumb.jpg"}],
	"Breed": "Shepherd/Mix", "Color": "Black/Tan", "Pattern": null,
	"AdoptionFeeGroup": {"Id": 12, "Name": "Adult Dog", "Price": 150, "Discount": 0, "Tax": 0, "IsVariable": false},
	"Description": "A good dog.\r\nLikes walks.",
	"PreviousIds": [{"IdValue": "A-77", "Type": "Shelter", "IssuingShelter": "Elsewhere Humane"}],
	"Microchips": [{"Id": "985112345678903", "Issuer": "HomeAgain", "ImplantUnixTime": null}],
	"LastIntakeUnixTime": "1672531199",
	"Attributes": [{"Internal-ID": "20182", "AttributeName": "Good with cats", "Publish": "Yes"},
		{"Internal-ID": "20183", "AttributeName": "Staff favorite", "Publish": "No"}],
	"LastUpdatedUnixTime": "1672531199"}`

func TestAnAnimalAsShelterluvWritesOne(t *testing.T) {
	animal := decode[Animal](t, camelia)

	equal(t, animal.InternalID, "1481482")
	equal(t, animal.ID, "53042")
	equal(t, animal.Name, "Camelia")
	equal(t, animal.LitterGroupID, "")
	equal(t, animal.Type, AnimalDog)
	equal(t, *animal.CurrentLocation, Location{Tier1: "Dog Kennels", Tier2: "Kennel 4"})
	equal(t, animal.Sex, "Female")
	equal(t, animal.Status, "Available In Shelter")
	equal(t, animal.InFoster, false)
	equal(t, animal.AssociatedPerson, nil)
	equal(t, animal.CurrentWeightPounds, 44.5)
	equal(t, animal.Size, "Medium (25-59)")
	equal(t, animal.Altered, "Yes")
	equal(t, animal.BornAt, endOf2022)
	equal(t, animal.AgeMonths, 47)
	equal(t, animal.CoverPhoto, "https://example.com/photos/1.jpg")
	same(t, animal.Photos, []string{"https://example.com/photos/1.jpg", "https://example.com/photos/2.jpg"})
	equal(t, animal.Videos[0], Video{VideoID: "dQw4w9WgXcQ", EmbedURL: "https://www.youtube.com/embed/dQw4w9WgXcQ",
		YouTubeURL: "https://www.youtube.com/watch?v=dQw4w9WgXcQ", ThumbURL: "https://example.com/thumb.jpg"})
	equal(t, animal.Breed, "Shepherd/Mix")
	equal(t, animal.Color, "Black/Tan")
	equal(t, animal.Pattern, "")
	equal(t, *animal.AdoptionFeeGroup, AdoptionFeeGroup{ID: "12", Name: "Adult Dog", Price: 150})
	equal(t, animal.Description, "A good dog.\r\nLikes walks.")
	equal(t, animal.PreviousIDs[0], PreviousID{Value: "A-77", Type: "Shelter", IssuingShelter: "Elsewhere Humane"})
	equal(t, animal.Microchips[0], Microchip{ID: "985112345678903", Issuer: "HomeAgain"})
	equal(t, animal.LastIntakeAt, endOf2022)
	equal(t, animal.Attributes[0], Attribute{InternalID: "20182", Name: "Good with cats", Publish: true})
	equal(t, animal.Attributes[1], Attribute{InternalID: "20183", Name: "Staff favorite"})
	equal(t, animal.LastUpdatedAt, endOf2022)
	equal(t, string(animal.Raw), camelia)
}

func TestAPersonKnowsTheirAdoptionsAndAttributes(t *testing.T) {
	adopter := decode[Person](t, `{"Animal_ids": [123, "456"], "Attributes": [{"AttributeName": "Volunteer"}]}`)

	same(t, adopter.AnimalIDs, []string{"123", "456"})
	equal(t, adopter.IsAdopter(), true)
	equal(t, decode[Person](t, `{}`).IsAdopter(), false)
	equal(t, decode[Person](t, `{"Animal_ids": []}`).IsAdopter(), false)
	same(t, adopter.AttributeNames(), []string{"Volunteer"})
}

func TestAnEventSortsItsAssociatedRecords(t *testing.T) {
	event := decode[Event](t, `{"Type": "Outcome.Adoption", "Subtype": "", "Time": "1672531199", "User": "Staff",
		"AssociatedRecords": [{"Type": "Animal", "Id": "1481482"}, {"Type": "Person", "Id": "1503822"},
			{"Type": "Partner", "Id": 372321}],
		"Jurisdiction": {"Id": 42, "Name": "City of Austin"}}`)

	equal(t, event.IsAdoption(), true)
	equal(t, event.IsOutcome(), true)
	equal(t, event.IsIntake(), false)
	equal(t, event.Time, endOf2022)
	same(t, event.AnimalIDs(), []string{"1481482"})
	same(t, event.PersonIDs(), []string{"1503822"})
	same(t, event.PartnerIDs(), []string{"372321"})
	equal(t, *event.Jurisdiction, Jurisdiction{ID: "42", Name: "City of Austin"})

	intake := decode[Event](t, `{"Type": "Intake.Stray", "Jurisdiction": null}`)
	equal(t, intake.IsIntake(), true)
	equal(t, intake.IsAdoption(), false)
	equal(t, intake.Jurisdiction, nil)
	equal(t, len(intake.AnimalIDs()), 0)
}

func TestTheTypesAreListed(t *testing.T) {
	equal(t, len(EventTypes), 18)
	for _, listed := range []string{"Intake.Stray", "Outcome.Adoption", "Outcome.ReturnToOwner", "Foster"} {
		if !containsText(EventTypes, listed) {
			t.Errorf("%s is not among the event types", listed)
		}
	}
	equal(t, len(AnimalTypes), 9)
	for _, listed := range []string{AnimalDog, AnimalCat, "Small Mammal"} {
		if !containsText(AnimalTypes, listed) {
			t.Errorf("%s is not among the animal types", listed)
		}
	}
}

func containsText(list []string, text string) bool {
	for _, each := range list {
		if each == text {
			return true
		}
	}
	return false
}

func TestVaccinesAndPartnersNameTheirFieldsInSnakeCase(t *testing.T) {
	given := decode[Vaccine](t, `{"id": 382, "animal_id": 1481482, "product": "Rabies", "completed_at": "1672531199",
		"scheduled_for": "", "product_expires_at": null}`)
	partner := decode[Partner](t, `{"name": "AWL", "internal_id": 378453,
		"contacts": [[{"name": "John Doe", "email": "j@example.com"}]]}`)

	equal(t, given.ID, "382")
	equal(t, given.AnimalID, "1481482")
	equal(t, given.CompletedAt, endOf2022)
	equal(t, given.IsCompleted(), true)
	equal(t, given.ScheduledFor.IsZero(), true)
	equal(t, given.ProductExpiresAt.IsZero(), true)
	equal(t, decode[Vaccine](t, `{}`).IsCompleted(), false)
	equal(t, partner.Name, "AWL")
	equal(t, partner.InternalID, "378453")
	equal(t, partner.Contacts[0], PartnerContact{Name: "John Doe", Email: "j@example.com"})
}

func TestARecordPrintsBriefly(t *testing.T) {
	for want, record := range map[string]any{
		`Animal{InternalID: "1481482", ID: "53042", Name: "Camelia"}`: decode[Animal](t, camelia),
		`Person{InternalID: "1503822", ID: "381"}`: decode[Person](t,
			`{"Internal-ID": "1503822", "ID": "381", "Firstname": "Pat", "Email": "pat@example.com"}`),
		`Event{Type: "Intake.Stray", Time: "2022-12-31T23:59:59Z"}`: decode[Event](t,
			`{"Type": "Intake.Stray", "Time": 1672531199}`),
		`Vaccine{ID: "382", AnimalID: "7", Product: "Rabies"}`: decode[Vaccine](t,
			`{"id": 382, "animal_id": 7, "product": "Rabies"}`),
		`Partner{InternalID: "378453", Name: "AWL"}`: decode[Partner](t, `{"name": "AWL", "internal_id": 378453}`),
	} {
		equal(t, fmt.Sprint(record), want)
		equal(t, fmt.Sprintf("%+v", record), want)
	}
}

func TestARecordIsReadFromAnObjectAndNothingElse(t *testing.T) {
	for _, text := range []string{`[]`, `"Camelia"`, `7`, `true`} {
		var animal Animal
		if err := json.Unmarshal([]byte(text), &animal); err == nil {
			t.Errorf("an animal was read from %s", text)
		}
	}

	kept := Animal{Name: "Camelia"}
	if err := json.Unmarshal([]byte(`null`), &kept); err != nil {
		t.Fatal(err)
	}
	equal(t, kept.Name, "Camelia")
}

func TestReadingARecordAgainForgetsWhatItHeld(t *testing.T) {
	animal := decode[Animal](t, camelia)
	if err := json.Unmarshal([]byte(`{"Name": "Rex"}`), &animal); err != nil {
		t.Fatal(err)
	}

	equal(t, animal.Name, "Rex")
	equal(t, animal.ID, "")
	equal(t, len(animal.Photos), 0)
	equal(t, string(animal.Raw), `{"Name": "Rex"}`)
}

func TestARecordMarshalledIsReadBackTheSame(t *testing.T) {
	animal := decode[Animal](t, camelia)
	written, err := json.Marshal(animal)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(written), `"Internal-ID":"1481482"`) || strings.Contains(string(written), "Raw") {
		t.Errorf("an animal is written as %s", written)
	}

	again := decode[Animal](t, string(written))
	animal.Raw, again.Raw = nil, nil
	if !reflect.DeepEqual(animal, again) {
		t.Errorf("read back as\n%#v\nfrom\n%#v", again, animal)
	}

	event := decode[Event](t, `{"Type": "Outcome.Adoption", "Time": "1672531199.25",
		"AssociatedRecords": [{"Type": "Animal", "Id": "1481482"}]}`)
	written, err = json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, decode[Event](t, string(written)).Time, endOf2022.Add(250*time.Millisecond))
}

// Every field of every record must be of a type decodeRecord can fill, or
// it panics: this is where a field of a new type is caught.
func TestEveryFieldOfEveryRecordCanBeFilled(t *testing.T) {
	for _, record := range []any{&Animal{}, &Person{}, &Event{}, &Vaccine{}, &Partner{}} {
		fields := reflect.TypeOf(record).Elem()
		filled := object{}
		for i := range fields.NumField() {
			name, _, _ := strings.Cut(fields.Field(i).Tag.Get("json"), ",")
			if name == "" {
				t.Errorf("%s.%s has no json tag", fields.Name(), fields.Field(i).Name)
			}
			filled[name] = []any{object{"Id": 1, "Name": "x", "Type": "x", "name": "x"}}
		}
		text, err := json.Marshal(filled)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(text, record); err != nil {
			t.Errorf("%s: %v", fields.Name(), err)
		}
	}
}

func TestTheRecordsInsideARecordAreReadAsForgivinglyByThemselves(t *testing.T) {
	equal(t, decode[Location](t, `{"Tier1": "Cattery", "Tier2": 4}`), Location{Tier1: "Cattery", Tier2: "4"})
	equal(t, decode[AssociatedPerson](t, `{"OutDateUnixTime": "1672531199"}`).OutAt, endOf2022)
	equal(t, decode[PreviousID](t, `{"IdValue": 77}`).Value, "77")
	equal(t, decode[Microchip](t, `{"Id": 985112345678903, "ImplantUnixTime": "1672531199"}`),
		Microchip{ID: "985112345678903", ImplantedAt: endOf2022})
	equal(t, decode[AdoptionFeeGroup](t, `{"Id": 12, "Price": "150.50", "IsVariable": 1}`),
		AdoptionFeeGroup{ID: "12", Price: 150.5, Variable: true})
	equal(t, decode[Video](t, `{"VideoId": 7}`).VideoID, "7")
	equal(t, decode[AssociatedRecord](t, `{"Type": "Animal", "Id": 1481482}`), AssociatedRecord{Type: "Animal", ID: "1481482"})
	equal(t, decode[Jurisdiction](t, `{"Id": 42}`).ID, "42")
	equal(t, decode[PartnerContact](t, `{"internal_id": 9, "phone": 5305550100}`),
		PartnerContact{InternalID: "9", Phone: "5305550100"})
}

func TestJSONThatIsBrokenIsAnError(t *testing.T) {
	var animal Animal
	if err := animal.UnmarshalJSON([]byte(`{"Name": `)); err == nil {
		t.Error("half an object was read as an animal")
	}
}
