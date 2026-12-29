# shelterluv

A Go client for the [Shelterluv](https://www.shelterluv.com) API. It covers
every endpoint Shelterluv documents: the animal, people, event and vaccine
feeds, each animal's events and vaccines, and partner lookups.

> Built and maintained by the [Siskiyou Humane Society](https://siskiyouhumane.org),
> a nonprofit animal shelter in Siskiyou County, California. If this library is
> useful to you, please consider [making a donation](https://siskiyouhumane.org/support/donate)
> to help the animals in our care.

- No dependencies beyond Go's standard library.
- Pagination handled for you: `AnimalsPage` gives one page, `Animals` walks
  them all with a `for ... range`, fetching each page when the loop reaches it.
- Waits out rate limits (`429`, honouring `Retry-After`) and passing server
  errors, with a capped back-off, before giving up.
- A `context.Context` on everything that asks Shelterluv something: ending it
  ends the request, and the wait before a retry.
- Typed records with a field for every documented field (`Internal-ID` is
  `InternalID`, `Firstname` is `FirstName`), ids as strings, Unix timestamps
  as `time.Time`, flags as `bool`, and the JSON object as it came in `Raw`.
- A plain explanation when a key lacks the scope for a feed, which
  Shelterluv itself reports as an empty `403`.

The Shelterluv API is read-only; there is nothing here that writes.

This library began as a Ruby gem, which is kept on the
[`ruby` branch](https://github.com/siskiyouhumane/shelterluv/tree/ruby).

## Install

Requires Go 1.27.5 or newer.

```sh
go get github.com/siskiyouhumane/shelterluv
```

## Use

```go
import "github.com/siskiyouhumane/shelterluv"

client, err := shelterluv.New(os.Getenv("SHELTERLUV_API_KEY"))
if err != nil {
	return err
}

// One page (up to 100 records)
page, err := client.AnimalsPage(ctx, shelterluv.AnimalQuery{StatusType: shelterluv.StatusPublishable, Limit: 50})
if err != nil {
	return err
}
for _, animal := range page.Records {
	fmt.Printf("%s (%s, %s)\n", animal.Name, animal.Type, animal.Breed)
}
page.TotalCount // 212
page.HasMore    // true
page.Next(ctx)  // the following page, or ErrLastPage

// Every record, page after page, lazily
adopters := shelterluv.PeopleQuery{Type: shelterluv.PersonTypeAdopter, From: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
for person, err := range client.People(ctx, adopters) {
	if err != nil {
		return err
	}
	fmt.Printf("%s <%s> adopted %v\n", person.Name(), person.Email, person.AnimalIDs)
}

// Every record at once, in a slice
events, err := shelterluv.Collect(client.Events(ctx, shelterluv.EventQuery{Since: time.Now().Add(-24 * time.Hour)}))

// One record, by Internal-ID
animal, err := client.Animal(ctx, "1078738")
if errors.Is(err, shelterluv.ErrNotFound) {
	// Shelterluv knows no such animal
}
animal.AttributeNames() // ["Foster-to-Adopt"]
animal.BornAt           // a time.Time
animal.InFoster         // a bool
animal.IsAltered()      // true, true: spayed or neutered, and Shelterluv knows
animal.Raw              // every field the API sent, under its own name

for event, err := range client.AnimalEvents(ctx, animal.InternalID, shelterluv.AnimalEventQuery{}) {
	// ...
}
overdue, err := client.AnimalVaccinesPage(ctx, animal.InternalID, shelterluv.VaccineQuery{Status: shelterluv.VaccineOverdue})
partner, err := client.Partner(ctx, "372321")
```

API keys come from Shelterluv under Configuration, Integrations, API Keys.
Each key is scoped to the feeds it may read (animals, people, events,
vaccines, partners); a feed outside the scope fails with an error that
matches `ErrAuthorization` and says which scope to grant.

A `Client` is safe to use from several goroutines, and keeps its
connections open for reuse: make one and keep it.

### Endpoints

| Methods of `Client` | What | Query |
| --- | --- | --- |
| `Animals`, `AnimalsPage` | The animals feed | `AnimalQuery`: `StatusType` (`StatusInCustody` or `StatusPublishable`), `Since`, `Sort: SortUpdatedAt` |
| `Animal` | One animal, by Internal-ID | |
| `AnimalEvents`, `AnimalEventsPage` | One animal's events | `AnimalEventQuery`: `Since` |
| `AnimalVaccines`, `AnimalVaccinesPage` | One animal's vaccines | `VaccineQuery`: `Status` (`VaccineCompleted`, `VaccineScheduled`, `VaccineOverdue`) |
| `Events`, `EventsPage` | The events feed | `EventQuery`: `Since`, and `All` for the events that don't count toward reporting |
| `People`, `PeoplePage` | The people feed | `PeopleQuery`: `Type: PersonTypeAdopter`, `From` |
| `Person` | One person, by Internal-ID | |
| `Vaccines`, `VaccinesPage` | The vaccines feed | `VaccineQuery`: `Status` |
| `Partner` | One partner, by the id an event gives | |

The method named for a feed walks all of it, as an `iter.Seq2` of records
and errors: a failure is the last pair of the walk. The method ending in
`Page` fetches one page. A query's zero value asks for everything. `Since`
and `From` are `time.Time`s; every query also has `Limit` (at most 100) and
`Offset`, which choose the page for a `Page` method. A walk starts at
`Offset` and sets the limit itself.

For an endpoint the library doesn't know yet, `client.Get` takes a path
relative to the host (`"api/v1/people"`) and a `url.Values`, and answers the
body.

### Records

| Type | Fields and methods |
| --- | --- |
| `Animal` | `InternalID`, `ID`, `Name`, `Type`, `Breed`, `Sex`, `Status`, `InFoster`, `Altered`, `IsAltered()`, `BornAt`, `AgeMonths`, `CurrentWeightPounds`, `Size`, `Color`, `Pattern`, `Description`, `CoverPhoto`, `Photos`, `Videos`, `Attributes`, `AttributeNames()`, `CurrentLocation`, `Campus`, `AssociatedPerson`, `AdoptionFeeGroup`, `Microchips`, `PreviousIDs`, `LitterGroupID`, `LastIntakeAt`, `LastUpdatedAt` |
| `Person` | `InternalID`, `ID`, `FirstName`, `LastName`, `Name()`, `Email`, `Phone`, `Street`, `Apartment`, `City`, `State`, `Zip`, `AnimalIDs`, `IsAdopter()`, `Attributes`, `AttributeNames()`, `PreviousIDs`, `Associated`, `MarketingConsent` |
| `Event` | `Type`, `Subtype`, `Time`, `User`, `IsIntake()`, `IsOutcome()`, `IsAdoption()`, `AssociatedRecords`, `AnimalIDs()`, `PersonIDs()`, `PartnerIDs()`, `Jurisdiction` |
| `Vaccine` | `ID`, `AnimalID`, `Product`, `Type`, `Manufacturer`, `Lot`, `ProductExpiresAt`, `Route`, `Site`, `Notes`, `VaccinatedBy`, `CompletedAt`, `IsCompleted()`, `ScheduledFor`, `RabiesTagNumber`, `SupervisingVet`, `Clinic` |
| `Partner` | `Name`, `InternalID`, `Contacts` |

Shelterluv is loose about types, and the records are not. An id is a
`string` whether Shelterluv wrote a string or a number, a timestamp a
`time.Time` in UTC whether it wrote a number or a string of digits, and a
flag a `bool` whether it wrote `true`, `1` or `"Yes"`. A field Shelterluv
left out, or sent as something that can't be read, is the zero value: an
empty string, a zero time, `false`, `nil`. Nothing about one field fails the
record, let alone the page.

Every record has the JSON object it was read from in `Raw`, for a field the
library has no name for. The types read Shelterluv's JSON themselves, so
`json.Unmarshal` into an `Animal` works on an animal from anywhere.
`EventTypes` lists the types of event Shelterluv knows, and each has a
constant (`EventOutcomeAdoption`); `AnimalDog` and `AnimalCat` are the two
animal types to count on.

### Errors

Every failure is an `error` of one of two types, to be told apart with
`errors.As`, or of neither when it is the caller's context that ended.

| Type | When |
| --- | --- |
| `*ConnectionError` | No answer: DNS, TLS, a refused or dropped connection, a timeout (`Timeout()` says which). Has `Host`, and wraps what went wrong |
| `*APIError` | Shelterluv answered, and not with success. Has `Status`, `Body`, `Header`, and `Message()`: what Shelterluv said about it |

`errors.Is` tells the kinds of `*APIError` apart:

| Matches | When |
| --- | --- |
| `ErrAuthentication` | 401: bad key |
| `ErrAuthorization` | 403: the key lacks the feed's scope, which `Scope` and the message name |
| `ErrNotFound` | 404: Shelterluv knows no such record |
| `ErrValidation` | 422: a parameter was rejected |
| `ErrRateLimited` | 429 after the retries ran out (300 requests a minute per key) |
| `ErrClient` | Any 4xx, the five above included |
| `ErrServer` | 5xx, after the retries ran out |
| `ErrUnsuccessful` | Shelterluv reported `"success": 0` inside a 200, or the 200 was not what the endpoint answers. `Status` is 200 |

```go
animal, err := client.Animal(ctx, id)
switch {
case errors.Is(err, shelterluv.ErrNotFound):
	// gone from Shelterluv
case err != nil:
	return err
}
```

`New` answers `ErrNoAPIKey` for a blank key. An id that is blank, `.` or
`..` is refused with `ErrInvalidID` and never sent, since the path without
it would name the whole feed; any other id is percent-encoded.

### Configuration

Options to `New`:

```go
client, err := shelterluv.New(key,
	shelterluv.WithLogger(slog.Default()),
	shelterluv.WithMaxRetries(2),
)
```

| Option | Default | |
| --- | --- | --- |
| `WithBaseURL` | `https://new.shelterluv.com` | The versioned path is added per request; a path in the base URL is kept |
| `WithMaxRetries` | 4 | On 429, 500, 502, 503 and 504. Zero never retries |
| `WithOpenTimeout` | 15 seconds | To connect |
| `WithReadTimeout` | 60 seconds | To wait for the answer to start, and for each further piece of it |
| `WithUserAgent` | `shelterluv-go/VERSION` | |
| `WithLogger` | none | A `*slog.Logger` |
| `WithHTTPClient` | one made by `New` | An `*http.Client` of your own, for a proxy or a custom transport |

The logger gets one line per request at debug level, with the method, the
path, the status and how long it took, and one per retry at warn level. The
key and the bodies are never logged.

A wait before a retry is as long as `Retry-After` says, or five seconds
longer each time when Shelterluv says nothing, and never more than two
minutes. A request that got no answer at all is not sent again. Redirects
are not followed: the key goes to no host but the one it was meant for.

### Things worth knowing about the API

- The animals feed is served from a cache refreshed every 30 minutes, so a
  change to an existing animal can take that long to appear. New animals
  appear at once.
- `PeopleQuery.From` filters on when the person was added; with
  `Type: PersonTypeAdopter` it filters on when they adopted. Someone who
  adopted last week but was added years ago appears only in the second.
- The published schema describes each feed as a bare array, but the API
  wraps pages as `{ "people": [...], "has_more": true, "total_count": n }`.
  Both are read.
- An id Shelterluv doesn't know is answered with a 404 whose body is `[]`.
- A filter value Shelterluv doesn't accept, such as an unknown
  `status_type`, is answered with a 200 that says
  `{ "success": 0, "error_message": "The selected status type is invalid." }`,
  not with a 422. It matches `ErrUnsuccessful`.
- An animal's `AssociatedPerson`, `AdoptionFeeGroup` and `CurrentLocation`
  are each one object, and `{}` or `null` when there is none, which reads
  as `nil`.
- An animal's `Type` is `Dog`, `Cat` or, for any other animal, its species
  as the shelter recorded it (`Rabbit, Domestic`, `Ferret`), not one of the
  nine types Shelterluv documents (`AnimalTypes`).
- The events feed lists the latest events first.

## Development

```sh
git clone https://github.com/siskiyouhumane/shelterluv
cd shelterluv
make check      # gofmt, go vet and the tests
```

`.tool-versions` names the Go version, for [mise](https://mise.jdx.dev) or
asdf: with mise, `mise exec -- make check`.

The tests stand a Shelterluv of their own up with `net/http/httptest`;
nothing touches the network.

The Ruby gem was extracted from [giveluv](https://github.com/siskiyouhumane/giveluv),
which syncs Shelterluv people into Givebutter.

## License

MIT.
