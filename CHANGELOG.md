# Changelog

## 0.2.0

The library is now a Go module, `github.com/siskiyouhumane/shelterluv`. The
Ruby gem stays at 0.1.0, on the `ruby` branch.

It does what the gem did: every endpoint and filter, one page or a walk of
them all, the waits and retries on 429 and passing 5xx, typed records, and
the same kinds of error. What changed with the language:

- Every method that asks Shelterluv something takes a `context.Context`.
  Ending it ends the request, and the wait before a retry.
- A walk of a feed is an iterator, `iter.Seq2[Animal, error]`, to `range`
  over. `Collect` gathers one into a slice.
- Records are structs. An id is always a `string`, a timestamp a
  `time.Time` and a flag a `bool`; what Shelterluv left out is the zero
  value, where the gem answered `nil`. The JSON object is in `Raw`.
- `Animal.AssociatedPerson` and `Animal.AdoptionFeeGroup` are one object
  each, as Shelterluv sends them. The gem expected lists, and so read both
  as empty. `Animal.CurrentLocation` has its tiers as fields.
- A failure is an `*APIError` or a `*ConnectionError`, and `errors.Is` tells
  the kinds apart: `ErrNotFound`, `ErrAuthorization` and the rest. A failure
  reported inside a 200 matches `ErrUnsuccessful`.
- A client is made with `New` and its options and handed to what needs it.
  There is no shared configuration and no shared client.
- A read timeout is the longest wait for the next piece of an answer, so a
  long answer that keeps arriving is not cut short.
- Redirects are not followed.
- An id of `.` or `..` is refused like a blank one, and a `/` in an id is
  percent-encoded.
- An error for an answer whose JSON holds no message, such as the `[]` of a
  404, says the status alone.

## 0.1.0

The Ruby gem.

- `next_page` on a `list` given a `limit` starts where that page ended,
  not 100 records on.
- `find` raises an `APIError` when Shelterluv reports `"success": 0` inside
  a 200, as lists already did.
- Ids are percent-encoded without the URI escape Ruby 3.4 deprecates.
- A blank id in a path raises instead of naming the whole feed.
- Module-level configuration (`Shelterluv.configure`, `Shelterluv.client`) and an
  optional logger that sees each request and retry.
- First release: every endpoint of the Shelterluv API, with pagination,
  retries and typed records. Extracted from
  [giveluv](https://github.com/siskiyouhumane/giveluv).
