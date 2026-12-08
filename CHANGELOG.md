# Changelog

## 0.1.0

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
