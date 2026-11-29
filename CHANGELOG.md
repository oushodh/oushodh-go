# Changelog

## 0.2.0 (29 Nov, 2026)

- Removed `Medicine.SourceURL`. The API no longer sends `source_url`, the page a record was read from.
- Every picture in `product_image` and `images` is one Oushodh keeps, at `/v1/images/<sha256>.<jpg|png|webp>`: a picture can now be PNG or WebP as well as JPEG. The address of a picture at its source is never given.
- `price_source` and each price's and monograph's `source` are `dgda` or `other`.

## 0.1.0 (12 Nov, 2026)

- First version of the Go SDK for the Oushodh API `/v1`.
- `NewClient` with `WithAPIKey`, `WithBaseURL`, `WithHTTPClient`, `WithTimeout` and `WithMaxRetries`.
- `Meta`, `ListMedicines`, `Medicines` (an `iter.Seq2` that pages to the end), `Search`, `GetMedicine`, `ImageURL` and
  `GetImage`. Every call takes a `context.Context`.
- Typed models for `Medicine`, `MedicineDetail`, `Monograph`, `Page`, `SearchResult` and `Meta`. Unknown fields are
  kept in `Extra`.
- One `*Error` type with `Status`, `Code`, `Message` and `RetryAfter`, and sentinel errors for `errors.Is`.
- Retries on `429 rate_limited` (honours `Retry-After`), `5xx` and network errors.
