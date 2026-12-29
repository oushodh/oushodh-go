# Oushodh Go SDK

The official Go client for the Oushodh API.

[![CI](https://github.com/oushodh/oushodh-go/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/oushodh/oushodh-go/actions/workflows/ci.yml)
[![Licence: MIT](https://img.shields.io/github/license/oushodh/oushodh-go)](LICENSE)
[![Go version](https://img.shields.io/github/go-mod/go-version/oushodh/oushodh-go)](go.mod)

## What Oushodh is

Oushodh serves Bangladesh medicine data over a REST API: brands, generics, prices and manufacturers. Make a key in the
member portal at [app.oushodh.dev](https://app.oushodh.dev), and read the docs at
[oushodh.dev/docs](https://oushodh.dev/docs).

The SDK needs Go 1.27 or newer. It uses only the standard library, and every call takes a `context.Context`.

## Install

Install it with `go get`:

```sh
go get github.com/oushodh/oushodh-go
```

## Quickstart

Sign up at [app.oushodh.dev/sign-up](https://app.oushodh.dev/sign-up) with your email or Google. A new account starts
free: one key on a test app, 300 requests a month and 10 a minute. On the API keys page, add a test app, then make a
key for it. A key starts with `oush_` and is shown once. Keep it on your server: never put it in a web page or an app.
A production app needs a plan; plans start at $5 a month ([pricing](https://oushodh.dev/pricing)).

```sh
export OUSHODH_API_KEY=oush_...
```

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/oushodh/oushodh-go"
)

func main() {
	ctx := context.Background()

	client, err := oushodh.NewClient() // reads OUSHODH_API_KEY

	if err != nil {
		log.Fatal(err)
	}

	result, err := client.Search(ctx, "paracetamol", 5)

	if err != nil {
		log.Fatal(err)
	}

	for _, medicine := range result.Items {
		fmt.Println(medicine.ID, medicine.ProductName)
	}

	medicine, err := client.GetMedicine(ctx, "MED-012933")

	if err != nil {
		log.Fatal(err)
	}

	if unit := medicine.Prices.Unit; unit != nil {
		fmt.Println(medicine.ProductName, unit.Amount, "BDT a unit")
	}
}
```

`oushodh.NewClient(oushodh.WithAPIKey("oush_..."))` takes the key directly. With no key and no `OUSHODH_API_KEY`,
`NewClient` returns an error.

| Method                               | Route                              | Returns                              |
| ------------------------------------ | ---------------------------------- | ------------------------------------ |
| `Meta(ctx)`                          | `GET /v1/meta`                     | `*Meta`                              |
| `ListMedicines(ctx, params)`         | `GET /v1/medicines`                | `*Page[MedicineCard]`                |
| `Medicines(ctx, params)`             | `GET /v1/medicines`, each page     | `iter.Seq2[MedicineCard, error]`     |
| `Search(ctx, q, limit)`              | `GET /v1/medicines/search`         | `*SearchResult[MedicineCard]`        |
| `SearchWith(ctx, q, params)`         | `GET /v1/medicines/search`         | `*SearchResult[MedicineCard]`        |
| `SearchByBarcode(ctx, code, params)` | `GET /v1/medicines/barcode`        | `*SearchResult[Medicine]`            |
| `GetMedicine(ctx, ref)`              | `GET /v1/medicines/{ref}`          | `*MedicineDetail`                    |
| `LookupMedicines(ctx, refs)`         | `POST /v1/medicines/lookup`        | `*LookupResult`                      |
| `ListManufacturers(ctx, params)`     | `GET /v1/manufacturers`            | `*Page[ManufacturerCard]`            |
| `Manufacturers(ctx, params)`         | `GET /v1/manufacturers`, each page | `iter.Seq2[ManufacturerCard, error]` |
| `GetManufacturer(ctx, id)`           | `GET /v1/manufacturers/{id}`       | `*Manufacturer`                      |
| `ImageURL(file)`                     | none                               | the picture's address                |
| `GetImage(ctx, file)`                | `GET /v1/images/{file}`            | the picture's bytes                  |

`Meta` names your account and counts the medicines your plan reads. Call it to check that a key works.

`GetMedicine` takes an ID in any profile, an old ID or a UUID. The answer always carries the medicine's current ID,
and its `Monograph`.

## Short and whole records

Lists and name search give a short record for each medicine, a `MedicineCard`: `ID`, `UUID`, `ProductName`, `Brand`,
`Strength`, `DosageForm`, `GenericName`, `Manufacturer`, `Price`, `PricePer`, `ProductImage` and `LastUpdated`. Never
show `Price` without `PricePer`. A `ManufacturerCard` has `ID`, `Name`, `MedicineType`, `Medicines` and `UpdatedAt`.

`GetMedicine`, `LookupMedicines` and `SearchByBarcode` give whole medicines on every plan. On a paid plan
`ListMedicinesFull`, `MedicinesFull`, `SearchFull`, `ListManufacturersFull` and `ManufacturersFull` give whole records.
They take the same params. A free key gets `403 plan_required`.

```go
result, err := client.SearchFull(ctx, "napa", oushodh.SearchParams{Limit: 5, Expand: "manufacturer"})
```

A medicine's `Manufacturer` has its `ID` and `Name`; its other fields are `nil`. On a paid plan, `Expand` set to
`"manufacturer"` gives the whole manufacturer. For one medicine or a lookup, pass it last:
`client.GetMedicine(ctx, "MED-012933", "manufacturer")`.

## Options and missing values

`ListParams` has `Limit`, `Cursor`, `UpdatedSince`, `Q`, `Generic`, `Form`, `Manufacturer`, `Type`, `DGDAListed` and
`Expand`. A zero value leaves the option out. `Generic` lists the medicines with that generic name, `Form` those in one
dosage form, and `Manufacturer` those of one manufacturer ID (`MedicineCard.Manufacturer.ID`). `Search` takes a
`limit` of 1 to 10, or `0` for the default of 10.

A value no source gives is `null` in the API and `nil` in Go: such fields are pointers. Each model has an `Extra` map
that holds fields the API adds later, by name, as raw JSON. A client is safe to use from many goroutines.

## Search by barcode

Use `SearchByBarcode` for exact GTIN lookup. Pass the digits as a string to preserve leading zeroes. The API validates the check digit and returns reviewed package matches only. `limit` is 1 to 10 (default 10), and `offset` defaults to 0. `expand=manufacturer` needs a paid plan: a free key gets `403 plan_required`.

```go
result, err := client.SearchByBarcode(ctx, "036000291452", oushodh.BarcodeSearchParams{Limit: 5, Offset: 10})
```

The result uses the same `items` and `total` shape as medicine search. A match identifies a product/package; it does not verify a particular pack's authenticity, batch, or expiry.

## Paging

`ListMedicines` returns one page: `Items`, `Next` and `Total`. Pass `*Next` back as `Cursor` for the next page. `Next`
is `nil` on the last page. `Limit` is 1 to 10, and 10 when you leave it out. A bigger number returns 10.

```go
params := oushodh.ListParams{Limit: 10}

for {
	page, err := client.ListMedicines(ctx, params)

	if err != nil {
		return err
	}

	for _, medicine := range page.Items {
		fmt.Println(medicine.ID, medicine.ProductName)
	}

	if page.Next == nil {
		break
	}

	params.Cursor = *page.Next
}
```

`Medicines` does the same for you. It yields every medicine and follows `Next` to the end. It stops at the first
error and yields it:

```go
for medicine, err := range client.Medicines(ctx, oushodh.ListParams{Limit: 10}) {
	if err != nil {
		return err
	}

	fmt.Println(medicine.ID, medicine.ProductName)
}
```

`SearchWith` takes `Limit` (1 to 10, default 10), `Offset` and the filters `Form`, `Manufacturer`, `Type` and
`DGDAListed`. Page on by adding `Limit` to `Offset`. `Type` is `Allopathic`, `Homoeopathic`, `Herbal`, `Ayurvedic` or
`Unani`. `DGDAListed` is a `*bool`: `true` keeps medicines on the DGDA register, `false` those not on it, `nil` both.

```go
listed := true
result, err := client.SearchWith(ctx, "napa", oushodh.SearchParams{Limit: 10, Offset: 10, Type: oushodh.Allopathic, DGDAListed: &listed})
```

`DisplayBrand`, on a whole medicine, is the brand to show people. It is `Brand` when nothing needed a change.

## Looking up many medicines

`LookupMedicines` takes 1 to 10 IDs (any profile, old IDs or UUIDs) and returns one item per ref, in the order sent.
The API answers `400` for an empty list or more than 10 refs. Each ref counts as one request against your minute and
month. The items leave out the monograph; use `GetMedicine` for that.

```go
result, err := client.LookupMedicines(ctx, []string{"MED-012933", "MED-999999"})

if err != nil {
	return err
}

for _, item := range result.Items {
	if item.Medicine == nil {
		fmt.Println(item.Ref, item.Error.Code) // "not_found", or "ambiguous": send the UUID
		continue
	}

	fmt.Println(item.Ref, item.Medicine.ProductName)
}
```

## Manufacturers

`ListManufacturers` returns one page of manufacturers that have at least one medicine, in ID order. Its
`ManufacturerListParams` are `Limit` (1 to 10, 10 by default), `Cursor` and `UpdatedSince`. `Manufacturers` pages to
the end, as `Medicines` does. `GetManufacturer` takes the ID of a medicine's `Manufacturer`, and returns
`ErrNotFound` when there is none.

```go
for manufacturer, err := range client.Manufacturers(ctx, oushodh.ManufacturerListParams{Limit: 10}) {
	if err != nil {
		return err
	}

	fmt.Println(manufacturer.ID, manufacturer.Name, manufacturer.Medicines)
}

manufacturer, err := client.GetManufacturer(ctx, 7)
```

`Name` is the DGDA register spelling. On the whole record, `Names` lists divisions and other
spellings (`Role` is `division` or `name`).
`About` is a short profile, or `nil`; `About.Reviewed` is `false` while no person has checked the text.

## Keeping a copy in sync

Copy every medicine once, then fetch only what changed.

1. The first sync pages through every medicine and keeps the newest `LastUpdated`.
2. Each later sync passes that time as `UpdatedSince` and pages to the end. It gets the medicines changed at or after
   that time, oldest change first.

```go
// Short records. On a paid plan, MedicinesFull gives whole ones.
since := loadLastSync() // the zero time on the first sync

for medicine, err := range client.Medicines(ctx, oushodh.ListParams{Limit: 10, UpdatedSince: since}) {
	if err != nil {
		return err
	}

	saveMedicine(medicine.UUID, medicine)

	if medicine.LastUpdated.After(since) {
		since = medicine.LastUpdated
	}
}

saveLastSync(since)
```

- `UpdatedSince` is a `time.Time`. The client sends it in UTC, to the whole second, such as `2026-11-08T09:30:00Z`.
  The zero time leaves it out.
- "At or after" means a change in the same second is never missed. The medicine that set the time comes back once
  more, so save by `UUID`.
- Store `UUID` as the key: it never changes. Show `ID` to people.
- Medicines are never deleted and IDs are never reused, so a sync never has to remove one.

## Images

`ProductImage` is the address of the medicine's picture, or `nil`. On a whole medicine,
`Images` lists every picture, `ProductImage` first. An address under `/v1/images/` is a copy Oushodh keeps. It needs no
key, so an `<img>` tag can show it, and it
never changes. Any other address belongs to the source, and it can move or be removed.

`GetImage` takes the file name, not the whole address, and sends no key:

```go
if url := medicine.ProductImage; url != nil && strings.HasPrefix(*url, client.ImageURL("")) {
	jpeg, err := client.GetImage(ctx, path.Base(*url))

	if err != nil {
		return err
	}

	save(jpeg)
}
```

`ImageURL(file)` builds the address of a file, such as
`50d858e0985ecc7f60418aaf0cc5ab587f42c2570a884095a9e8ccacd0f6545c.jpg`.

## Errors

Every error from a request is an `*oushodh.Error`. It has `Status` (the HTTP status, or `0` when no answer came back),
`Code` (the API's error code), `Message` and `RetryAfter`. Match on `Code` or on the sentinel errors with `errors.Is`,
never on `Message`: the message is for people and may change.

| Sentinel           | Status | `Code`                                                         |
| ------------------ | ------ | -------------------------------------------------------------- |
| `ErrBadRequest`    | 400    | `bad_request` or `invalid_cursor`                              |
| `ErrInvalidCursor` | 400    | `invalid_cursor`                                               |
| `ErrUnauthorized`  | 401    | `unauthorized`                                                 |
| `ErrForbidden`     | 403    | `plan_required` or `plan_expired`                              |
| `ErrPlanRequired`  | 403    | `plan_required`                                                |
| `ErrPlanExpired`   | 403    | `plan_expired`                                                 |
| `ErrNotFound`      | 404    | `not_found`                                                    |
| `ErrBodyTooLarge`  | 413    | `body_too_large`                                               |
| `ErrRateLimited`   | 429    | `rate_limited`, `quota_exceeded`, `daily_page_limit`, `daily_search_limit`, `sweep_paused` or `daily_limit` |
| `ErrQuotaExceeded` | 429    | `quota_exceeded`                                               |
| `ErrDailyLimit`    | 429    | `daily_page_limit`, `daily_search_limit`, `sweep_paused` or `daily_limit`            |
| `ErrServer`        | 5xx    | `internal` or `busy`                                           |
| `ErrBusy`          | 503    | `busy`                                                         |
| `ErrNetwork`       | 0      | none: the network failed or the request timed out              |

A network error wraps the error under it, so `errors.Is(err, context.DeadlineExceeded)` is true after a timeout. When
an error body is not JSON, `Code` is empty and `Message` is `HTTP <status>`. The key never appears in an error
message.

```go
medicine, err := client.GetMedicine(ctx, "MED-999999")

switch {
case errors.Is(err, oushodh.ErrNotFound):
	medicine = nil // No medicine has that ID.
case errors.Is(err, oushodh.ErrPlanExpired):
	return fmt.Errorf("renew your plan: %w", err)
case err != nil:
	return err
}
```

## Retries and rate limits

Your plan sets how many requests each key may make in a minute (60 a minute on Developer). It also sets how many
requests your account may make in a month. See [Rate limits](https://oushodh.dev/docs/rate-limits).

An account with no plan is on the free tier: test apps only, one key, 10 requests a minute and 300 a month for the
whole account. On a plan, a test app's keys run at 10 a minute and share the plan's monthly requests.

- Over the minute's limit, the API answers `429 rate_limited`. The `Retry-After` header says how many seconds to wait.
  The client waits that long and tries again, up to the `WithMaxRetries` count. After that it returns the error with
  the wait in `RetryAfter`.
- When the month's requests are used up, the API answers `429 quota_exceeded` until the next month. The client never
  retries it. It returns the error at once, and `RetryAfter` holds the time to the next month.
- `429 daily_page_limit`, `429 daily_search_limit`, `429 sweep_paused` and `429 daily_limit` are not retried either.
  `RetryAfter` runs to midnight in Asia/Dhaka, up to 86,400 seconds. Stop, and read again the next day.
- After a `5xx` or a network error, the client backs off and tries again, up to the `WithMaxRetries` count. Each wait
  is about twice the last, with a random part, and at most 8 seconds.
- The client never retries a `400`, `401`, `403` or `404`: the same request gets the same answer.
- It stops waiting when the context is done.

Every route reads data (`LookupMedicines` is a `POST` that only reads), so a retry is always safe.

## Plans

Every plan reads every medicine: lists, search, lookups by ID, images and `updated_since` sync. Plans differ in
requests a month, requests a minute per key, the number of API keys, and how many production apps the plan allows
(Developer 1, Team up to 5, Custom as agreed in writing). A production app over the limit gets `403 app_limit`
from the portal. Manufacturer endpoints and `expand` need a paid plan: a free key gets `403 plan_required`.

A `403 plan_expired` (`ErrPlanExpired`) means the account's plan has ended, or a production app's key has no plan: the
free tier runs test apps only. The API no longer sends `403 plan_limit`.

## Configuration

Pass options to `NewClient`:

```go
client, err := oushodh.NewClient(
	oushodh.WithAPIKey("oush_..."),
	oushodh.WithTimeout(10*time.Second),
	oushodh.WithMaxRetries(3),
)
```

| Option              | Default                   | What it does                                                    |
| ------------------- | ------------------------- | --------------------------------------------------------------- |
| `WithAPIKey(key)`   | `OUSHODH_API_KEY`         | Your API key.                                                   |
| `WithBaseURL(url)`  | `https://api.oushodh.dev` | Where the API is.                                               |
| `WithTimeout(d)`    | 30 seconds                | How long each request may take. `0` means no limit.             |
| `WithMaxRetries(n)` | `2`                       | Retries after a `429 rate_limited`, a `5xx` or a network error. |
| `WithHTTPClient(c)` | `http.DefaultClient`      | Your own `*http.Client`, for example with a test transport.     |

In your own tests, point `WithBaseURL` at an `httptest.Server`, so no request leaves your machine.

## Development

```sh
go vet ./...
gofmt -l .
go test -race ./...
```

The tests use `net/http/httptest`. They never call the API.

## Licence

MIT. Copyright Oushodh. See [LICENSE](LICENSE).
