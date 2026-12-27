# Changelog

## Unreleased

- `ErrDailyLimit` also matches `daily_search_limit`: a free or test key reached its searches for the day. It is not retried.
- Docs: the barcode call is in the list of methods, and the README says manufacturers.

## 0.5.0 (21 Dec, 2026)

- Added `SearchWith` and `SearchParams`: `Offset` pages through the matches, and `Form`, `Manufacturer`, `Type` and `DGDAListed` filter them. `Search` is unchanged.
- `ListParams` gains `Type` and `DGDAListed`, sent only when set.
- Added `Medicine.DisplayBrand`: the brand to show people. The API never sends null.
- Add `SearchByBarcode` for exact GTIN lookup with paging and manufacturer expansion.
- Added the sentinels `ErrInvalidCursor`, `ErrPlanRequired`, `ErrBodyTooLarge`, `ErrDailyLimit` and `ErrBusy`.
- Docs: the free plan is 300 requests a month, pages and lookups hold at most 10 items, and the daily `429` codes are never retried.

## 0.4.0 (2 Dec, 2026)

- **Breaking:** `Medicine.Manufacturer` is now a `*Manufacturer` (the object `GetManufacturer` returns), or nil when a medicine has no manufacturer. Read `Manufacturer.Name` instead of the string. API spec 1.2.0.
- **Breaking:** Removed `Medicine.ManufacturerID`. Read `Manufacturer.ID`.

## 0.3.0 (2 Dec, 2026)

- Added `LookupMedicines`: up to 100 medicines by ID in one call (`POST /v1/medicines/lookup`). Each ref counts as one request. A ref that names no medicine has a nil `Medicine` and an `Error` with the code `not_found` or `ambiguous`.
- Added `ListManufacturers`, `Manufacturers` (an `iter.Seq2` that pages to the end) and `GetManufacturer`, with the models `Manufacturer`, `ManufacturerName`, `ManufacturerAbout` and `ManufacturerPage`.
- Added `Medicine.ManufacturerID`.
- `ListParams` gains `Generic`, `Form` and `Manufacturer`, sent only when set.
- Removed `ErrPlanLimit`. The API no longer sends `plan_limit`; the code now reads as any unknown code.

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
