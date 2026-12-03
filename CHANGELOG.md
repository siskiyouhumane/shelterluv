# Changelog

## 0.1.0

- A blank id in a path raises instead of naming the whole feed.
- Module-level configuration (`Shelterluv.configure`, `Shelterluv.client`) and an
  optional logger that sees each request and retry.
- First release: every endpoint of the Shelterluv API, with pagination,
  retries and typed records. Extracted from
  [giveluv](https://github.com/siskiyouhumane/giveluv).
