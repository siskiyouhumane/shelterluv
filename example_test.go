package shelterluv_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	"github.com/siskiyouhumane/shelterluv"
)

// Every animal up for adoption, page after page.
func Example() {
	client, err := shelterluv.New(os.Getenv("SHELTERLUV_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	query := shelterluv.AnimalQuery{StatusType: shelterluv.StatusPublishable}
	for animal, err := range client.Animals(ctx, query) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s (%s, %s)\n", animal.Name, animal.Type, animal.Breed)
	}
}

// A client that logs what it asks, waits less long and gives up sooner.
func ExampleNew() {
	client, err := shelterluv.New(os.Getenv("SHELTERLUV_API_KEY"),
		shelterluv.WithLogger(slog.Default()),
		shelterluv.WithMaxRetries(2),
		shelterluv.WithReadTimeout(20*time.Second),
		shelterluv.WithUserAgent("my-app/1.0"),
	)
	if err != nil {
		log.Fatal(err)
	}
	_ = client
}

// One animal by its Internal-ID, telling an animal Shelterluv does not know
// from a request that failed.
func ExampleClient_Animal() {
	client, _ := shelterluv.New(os.Getenv("SHELTERLUV_API_KEY"))

	animal, err := client.Animal(context.Background(), "1078738")
	switch {
	case errors.Is(err, shelterluv.ErrNotFound):
		fmt.Println("Shelterluv knows no such animal")
	case err != nil:
		log.Fatal(err)
	default:
		altered, known := animal.IsAltered()
		fmt.Println(animal.Name, animal.BornAt.Format(time.DateOnly), animal.InFoster, altered, known)
		fmt.Println(animal.AttributeNames())
	}
}

// One page, with the count of everything that matches, and the page after
// it.
func ExampleClient_AnimalsPage() {
	client, _ := shelterluv.New(os.Getenv("SHELTERLUV_API_KEY"))
	ctx := context.Background()

	page, err := client.AnimalsPage(ctx, shelterluv.AnimalQuery{StatusType: shelterluv.StatusInCustody, Limit: 50})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(page.Records), "of", page.TotalCount)

	for page.HasMore {
		if page, err = page.Next(ctx); err != nil {
			log.Fatal(err)
		}
		fmt.Println(len(page.Records), "more")
	}
}

// The adoptions of the last day.
func ExampleClient_Events() {
	client, _ := shelterluv.New(os.Getenv("SHELTERLUV_API_KEY"))

	query := shelterluv.EventQuery{Since: time.Now().Add(-24 * time.Hour)}
	for event, err := range client.Events(context.Background(), query) {
		if err != nil {
			log.Fatal(err)
		}
		if event.IsAdoption() {
			fmt.Println(event.Time, event.AnimalIDs(), event.PersonIDs())
		}
	}
}

// Everyone who adopted since the start of the year, gathered into a slice.
func ExampleCollect() {
	client, _ := shelterluv.New(os.Getenv("SHELTERLUV_API_KEY"))

	query := shelterluv.PeopleQuery{
		Type: shelterluv.PersonTypeAdopter,
		From: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	adopters, err := shelterluv.Collect(client.People(context.Background(), query))
	if err != nil {
		log.Fatal(err)
	}
	for _, adopter := range adopters {
		fmt.Println(adopter.Name(), adopter.Email, adopter.AnimalIDs)
	}
}

// What failed, by kind and in full.
func ExampleAPIError() {
	client, _ := shelterluv.New(os.Getenv("SHELTERLUV_API_KEY"))

	_, err := client.PeoplePage(context.Background(), shelterluv.PeopleQuery{})
	if errors.Is(err, shelterluv.ErrAuthorization) {
		fmt.Println(err) // says which scope to grant the key
	}
	if failed, ok := errors.AsType[*shelterluv.APIError](err); ok {
		fmt.Println(failed.Status, failed.Header.Get("X-Request-Id"), string(failed.Body))
	}
	if unreached, ok := errors.AsType[*shelterluv.ConnectionError](err); ok {
		fmt.Println(unreached.Host, unreached.Timeout())
	}
}
