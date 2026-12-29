// Package shelterluv is a client for the Shelterluv API. It covers every
// endpoint Shelterluv documents: the animal, people, event and vaccine
// feeds, each animal's events and vaccines, and partner lookups. The API is
// read-only, so nothing here writes.
//
// A client is made from an API key, and every method that asks Shelterluv
// something takes a context:
//
//	client, err := shelterluv.New(os.Getenv("SHELTERLUV_API_KEY"))
//	if err != nil {
//		return err
//	}
//	query := shelterluv.AnimalQuery{StatusType: shelterluv.StatusPublishable}
//	for animal, err := range client.Animals(ctx, query) {
//		if err != nil {
//			return err
//		}
//		fmt.Println(animal.Name, animal.Breed)
//	}
//
// # Feeds
//
// A feed has two methods. The one named for it (Animals, Events, People,
// Vaccines, AnimalEvents, AnimalVaccines) walks every record a query
// matches, fetching each page of MaxLimit records when the loop reaches it;
// a failure arrives as the last pair of the walk. The one ending in Page
// fetches a single page, with the count of all the records that match and
// whether more follow. Collect gathers a walk into a slice. Animal, Person
// and Partner fetch one record by id, and Get asks for an endpoint this
// package does not know yet.
//
// # Records
//
// Shelterluv is loose about types: an id is a string in one feed and a
// number in the next, a timestamp is a number or a string of digits, and a
// flag is true, 1 or "Yes". The records here are not. An id is a string, a
// Unix timestamp a time.Time in UTC, a flag a bool, and a field Shelterluv
// left out, or sent as something unreadable, is the zero value. Each record
// keeps the JSON object it was read from in Raw, where every field is to be
// found under Shelterluv's own name.
//
// # Errors
//
// A request Shelterluv did not answer fails with a *ConnectionError, and
// one it answered with anything but success with an *APIError, which holds
// the status, body and headers. errors.Is tells the kinds of APIError
// apart: ErrNotFound, ErrAuthentication, ErrAuthorization, ErrValidation,
// ErrRateLimited, ErrClient, ErrServer, and ErrUnsuccessful for a failure
// that Shelterluv reported inside a 200.
//
// A 429 is waited out, for as long as Retry-After says, and so is a 500,
// 502, 503 or 504, a little longer each time. The request is then sent
// again, up to DefaultMaxRetries times unless WithMaxRetries says
// otherwise. Ending the context ends the wait.
package shelterluv
