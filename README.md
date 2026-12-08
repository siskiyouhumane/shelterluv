# shelterluv

A Ruby client for the [Shelterluv](https://www.shelterluv.com) API. It
covers every endpoint Shelterluv documents: the animal, people, event and
vaccine feeds, each animal's events and vaccines, and partner lookups.

> Built and maintained by the [Siskiyou Humane Society](https://siskiyouhumane.org),
> a nonprofit animal shelter in Siskiyou County, California. If this gem is useful
> to you, please consider [making a donation](https://siskiyouhumane.org/support/donate)
> to help the animals in our care.

- No dependencies beyond Ruby's standard library (`net/http` and `json`).
- Pagination handled for you: `list` gives one page, `each` walks them all.
- Waits out rate limits (`429`, honouring `Retry-After`) and passing server
  errors, with a capped back-off, before giving up.
- Typed records with Ruby readers for every documented field (`Internal-ID`
  is `internal_id`, `Firstname` is `first_name`), Unix timestamps as `Time`,
  flags as booleans, and the raw hash underneath.
- A plain explanation when a key lacks the scope for a feed, which
  Shelterluv itself reports as an empty `403`.

The Shelterluv API is read-only; there is nothing here that writes.

## Install

Requires Ruby 3.2 or newer.

```sh
gem install shelterluv
```

Or in a `Gemfile`:

```ruby
gem "shelterluv"
```

## Use

```ruby
require "shelterluv"

client = Shelterluv::Client.new(api_key: ENV.fetch("SHELTERLUV_API_KEY"))

# One page (up to 100 records)
page = client.animals.list(status_type: "publishable", limit: 50)
page.each { |animal| puts "#{animal.name} (#{animal.type}, #{animal.breed})" }
page.total_count   # => 212
page.has_more?     # => true
page.next_page     # => the following Page, or nil

# Every record, page after page, lazily
client.people.each(type: "adopter", from: Time.utc(2026, 1, 1)) do |person|
  puts "#{person.name} <#{person.email}> adopted #{person.adopted_animal_ids.join(', ')}"
end
client.events.each(since: Time.now - 86_400).select(&:adoption?)

# One record, by Internal-ID
animal = client.animals.find(1_078_738)
animal.attribute_names        # => ["Foster-to-Adopt"]
animal.born_at                # => a Time
animal.in_foster?
animal["CurrentLocation"]     # every field the API sent, by its own name
animal.to_h

client.animals.events(animal.internal_id).each { |event| puts "#{event.time}: #{event.type}" }
client.animals.vaccines(animal.internal_id).list(status: "overdue")
client.partners.find(372_321).contacts.map(&:email)
```

API keys come from Shelterluv under Configuration, Integrations, API Keys.
Each key is scoped to the feeds it may read (animals, people, events,
vaccines, partners); a feed outside the scope raises an
`AuthorizationError` that says which scope to grant.

### Endpoints

| `client.`  | Methods | Filters |
| --- | --- | --- |
| `animals` | `list`, `each`, `find` | `status_type:` (`"in custody"` or `"publishable"`), `since:`, `sort: "updated_at"` |
| `animals.events(id)` | `list`, `each` | `since:` |
| `animals.vaccines(id)` | `list`, `each` | `status:` (`"completed"`, `"scheduled"`, `"overdue"`) |
| `events` | `list`, `each` | `since:`, `all: true` for events that don't count toward reporting |
| `people` | `list`, `each`, `find` | `type: "adopter"`, `from:` |
| `vaccines` | `list`, `each` | `status:` |
| `partners` | `find` | |

`since:` and `from:` take a `Time` or a Unix timestamp. `limit:` (at most
100) and `offset:` page a `list`; `each` manages them itself.

For an endpoint the gem doesn't know yet, `client.get` takes a path
relative to the host (`"api/v1/people"`) and answers the parsed JSON.

### Records

| Class | Notable readers |
| --- | --- |
| `Animal` | `internal_id`, `id`, `name`, `type`, `breed`, `sex`, `status`, `in_foster?`, `altered?`, `born_at`, `age_months`, `photos`, `videos`, `attributes`, `attribute_names`, `associated_people`, `microchips`, `previous_ids`, `adoption_fee_groups`, `last_intake_at`, `last_updated_at` |
| `Person` | `internal_id`, `id`, `first_name`, `last_name`, `name`, `email`, `phone`, `street`, `apartment`, `city`, `state`, `zip`, `animal_ids`, `adopted_animal_ids`, `adopter?`, `attributes`, `attribute_names`, `marketing_consent` |
| `Event` | `type`, `subtype`, `time`, `user`, `intake?`, `outcome?`, `adoption?`, `associated_records`, `animal_ids`, `person_ids`, `partner_ids`, `jurisdiction` |
| `Vaccine` | `id`, `animal_id`, `product`, `type`, `manufacturer`, `lot`, `route`, `site`, `completed_at`, `completed?`, `scheduled_for`, `rabies_tag_number` |
| `Partner` | `name`, `internal_id`, `contacts` |

### Errors

Everything raised on purpose is a `Shelterluv::Error`.

| Class | When |
| --- | --- |
| `ConnectionError` | No answer: DNS, TLS, timeout |
| `APIError` | Any failure; has `status`, `body`, `headers`. Also raised, with status 200, when Shelterluv reports `"success": 0` inside a successful response |
| `AuthenticationError` | 401: bad key |
| `AuthorizationError` | 403: the key lacks the feed's scope |
| `NotFoundError` | 404 |
| `ValidationError` | 422: a parameter was rejected |
| `RateLimitError` | 429 after the retries ran out (300 requests a minute per key) |
| `ServerError` | 5xx after the retries ran out |
| `ClientError` | Any other 4xx (and the parent of the 4xx classes above) |

### Configuration

Pass everything to `Client.new`, or set it once and use the shared client:

```ruby
# config/initializers/shelterluv.rb
Shelterluv.configure do |config|
  config.api_key = ENV.fetch("SHELTERLUV_API_KEY")
  config.logger = Rails.logger          # optional
end

Shelterluv.client.animals.each { |animal| ... }   # the shared client, built from the configuration
Shelterluv::Client.new(user_agent: "x")          # a client taking the rest from the configuration
```

| Setting | Default | |
| --- | --- | --- |
| `api_key` | none | Required, here or on `Client.new` |
| `base_url` | `https://new.shelterluv.com` | The versioned path is added per request |
| `max_retries` | 4 | On 429 and 5xx |
| `open_timeout`, `read_timeout` | 15, 60 | Seconds |
| `user_agent` | `shelterluv-ruby/VERSION` | |
| `logger` | none | A `Logger` (or anything with `debug` and `warn`) |

The logger gets one line per request at debug level (`GET /...path 200 (0.21s)`)
and one per retry at warn level. The key and the bodies are never logged.
`Shelterluv.reset!` forgets the configuration and the shared client, which tests
may want.

### Things worth knowing about the API

- The animals feed is served from a cache refreshed every 30 minutes, so a
  change to an existing animal can take that long to appear. New animals
  appear at once.
- `people.each(from:)` filters on when the person was added; with
  `type: "adopter"` it filters on when they adopted. Someone who adopted
  last week but was added years ago appears only in the second.
- The published schema describes each feed as a bare array, but the API
  wraps pages as `{ "people": [...], "has_more": true, "total_count": n }`.
  Both are read.

## Development

```sh
git clone https://github.com/siskiyouhumane/shelterluv
cd shelterluv
bundle install
bundle exec rake      # tests and RuboCop
```

The tests stub the API with WebMock; nothing touches the network.

Extracted from [giveluv](https://github.com/siskiyouhumane/giveluv), which
syncs Shelterluv people into Givebutter and uses this gem to read them.

## License

MIT.
