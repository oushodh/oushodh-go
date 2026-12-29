// Package oushodh is the Go client for the Oushodh API: medicine data for Bangladesh, checked against the
// DGDA register.
//
// The API reference is at https://oushodh.dev/docs.
package oushodh

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/oushodh/oushodh-go/internal/transport"
)

// Version is the SDK's version. It goes in the User-Agent header.
const Version = "0.6.0"

const (
	DefaultBaseURL    = "https://api.oushodh.dev"
	DefaultTimeout    = 30 * time.Second
	DefaultMaxRetries = 2
)

// Client calls the Oushodh API. It is safe to use from many goroutines.
type Client struct {
	apiKey     string
	baseURL    string
	timeout    time.Duration
	maxRetries int
	http       *http.Client
}

// Option sets one of the client's options in NewClient.
type Option func(*Client)

// WithAPIKey sets the API key. Without it, NewClient reads OUSHODH_API_KEY.
func WithAPIKey(key string) Option {
	return func(c *Client) { c.apiKey = key }
}

// WithBaseURL sets where the API is. The default is https://api.oushodh.dev.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(baseURL, "/") }
}

// WithHTTPClient sets the http.Client that sends every request. The default is http.DefaultClient.
func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) { c.http = client }
}

// WithTimeout sets how long each request may take, retries apart. The default is 30 seconds; 0 means no limit.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) { c.timeout = timeout }
}

// WithMaxRetries sets how many times a request is retried after a 429, a 5xx or a network error. The default is 2.
func WithMaxRetries(n int) Option {
	return func(c *Client) { c.maxRetries = n }
}

// NewClient makes a client. It returns an error when there is no API key: none passed and no OUSHODH_API_KEY.
func NewClient(opts ...Option) (*Client, error) {
	c := &Client{
		baseURL:    DefaultBaseURL,
		timeout:    DefaultTimeout,
		maxRetries: DefaultMaxRetries,
		http:       http.DefaultClient,
	}

	for _, opt := range opts {
		opt(c)
	}

	if c.apiKey == "" {
		c.apiKey = os.Getenv("OUSHODH_API_KEY")
	}

	if c.apiKey == "" {
		return nil, errors.New("oushodh: no API key: pass WithAPIKey or set the OUSHODH_API_KEY environment variable")
	}

	return c, nil
}

// ListParams are the options of ListMedicines, Medicines and their Full forms. A zero value leaves the option out.
type ListParams struct {
	// Limit is the medicines on one page, 1 to 10. The API's default is 10; a bigger number returns 10.
	Limit int
	// Cursor is the Next value of the page before. Medicines starts from it.
	Cursor string
	// UpdatedSince keeps only medicines changed at or after this time, oldest change first. It is sent in
	// UTC to the second, such as 2026-11-08T09:30:00Z.
	UpdatedSince time.Time
	// Q keeps only medicines whose brand, generic or manufacturer starts with these words, or whose ID matches.
	Q string
	// Generic keeps only medicines with this generic name.
	Generic string
	// Form keeps only medicines in this dosage form, such as "Tablet".
	Form string
	// Manufacturer keeps only medicines of this manufacturer ID (MedicineCard.Manufacturer.ID). 0 leaves it out.
	Manufacturer int
	// Type keeps only medicines of this medicine system, such as Herbal. "" leaves it out.
	Type MedicineType
	// DGDAListed keeps only medicines on the DGDA register (true) or not on it (false). nil leaves it out.
	DGDAListed *bool
	// Expand "manufacturer" gives each medicine's whole manufacturer in place of its ID and name. It needs a paid plan.
	Expand string
}

// ManufacturerListParams are the options of ListManufacturers, Manufacturers and their Full
// forms. A zero value leaves the option out.
type ManufacturerListParams struct {
	// Limit is the manufacturers on one page, 1 to 10. The API's default is 10; a bigger number returns 10.
	Limit int
	// Cursor is the Next value of the page before. Manufacturers starts from it.
	Cursor string
	// UpdatedSince keeps only manufacturers changed at or after this time, oldest change first.
	UpdatedSince time.Time
}

// Meta returns the account the key belongs to. Use it to check that a key works.
func (c *Client) Meta(ctx context.Context) (*Meta, error) {
	return get[Meta](ctx, c, "/v1/meta", nil)
}

// ListMedicines returns one page of medicines as short records, in the order of their permanent number.
func (c *Client) ListMedicines(ctx context.Context, params ListParams) (*Page[MedicineCard], error) {
	return get[Page[MedicineCard]](ctx, c, "/v1/medicines", params.query())
}

// ListMedicinesFull is ListMedicines with whole records. It needs a paid plan: a free key gets ErrPlanRequired.
func (c *Client) ListMedicinesFull(ctx context.Context, params ListParams) (*Page[Medicine], error) {
	return get[Page[Medicine]](ctx, c, "/v1/medicines", full(params.query()))
}

func (params ListParams) query() url.Values {
	query := url.Values{}

	if params.Limit > 0 {
		query.Set("limit", strconv.Itoa(params.Limit))
	}

	if params.Cursor != "" {
		query.Set("cursor", params.Cursor)
	}

	if !params.UpdatedSince.IsZero() {
		query.Set("updated_since", params.UpdatedSince.UTC().Format("2006-01-02T15:04:05Z"))
	}

	if params.Q != "" {
		query.Set("q", params.Q)
	}

	if params.Generic != "" {
		query.Set("generic", params.Generic)
	}

	if params.Form != "" {
		query.Set("form", params.Form)
	}

	if params.Manufacturer > 0 {
		query.Set("manufacturer", strconv.Itoa(params.Manufacturer))
	}

	if params.Type != "" {
		query.Set("type", string(params.Type))
	}

	if params.DGDAListed != nil {
		query.Set("dgda_listed", strconv.FormatBool(*params.DGDAListed))
	}

	if params.Expand != "" {
		query.Set("expand", params.Expand)
	}

	return query
}

// Medicines returns every medicine as a short record, page after page to the end. It stops at the first error and
// yields it.
func (c *Client) Medicines(ctx context.Context, params ListParams) iter.Seq2[MedicineCard, error] {
	return all(params.Cursor, func(cursor string) (*Page[MedicineCard], error) {
		params.Cursor = cursor

		return c.ListMedicines(ctx, params)
	})
}

// MedicinesFull is Medicines with whole records. It needs a paid plan: a free key gets ErrPlanRequired.
func (c *Client) MedicinesFull(ctx context.Context, params ListParams) iter.Seq2[Medicine, error] {
	return all(params.Cursor, func(cursor string) (*Page[Medicine], error) {
		params.Cursor = cursor

		return c.ListMedicinesFull(ctx, params)
	})
}

// Search returns the best matches for a person typing a name, as short records, best match first. limit is 1 to 10; 0 leaves
// it to the API's default of 10. For paging and filters, use SearchWith.
func (c *Client) Search(ctx context.Context, q string, limit int) (*SearchResult[MedicineCard], error) {
	return c.SearchWith(ctx, q, SearchParams{Limit: limit})
}

// SearchParams are the options of SearchWith and SearchFull. A zero value leaves the option out.
type SearchParams struct {
	// Limit is the most medicines to return, 1 to 10. The API's default is 10; a bigger number returns 10.
	Limit int
	// Offset skips this many of the best matches, to show the next page. The API's default is 0.
	Offset int
	// Form keeps only medicines in this dosage form, such as "Tablet".
	Form string
	// Manufacturer keeps only medicines of this manufacturer ID (MedicineCard.Manufacturer.ID). 0 leaves it out.
	Manufacturer int
	// Type keeps only medicines of this medicine system, such as Herbal. "" leaves it out.
	Type MedicineType
	// DGDAListed keeps only medicines on the DGDA register (true) or not on it (false). nil leaves it out.
	DGDAListed *bool
	// Expand "manufacturer" gives each medicine's whole manufacturer in place of its ID and name. It needs a paid plan.
	Expand string
}

// SearchWith is Search with paging and filters. Page on by adding Limit to Offset.
func (c *Client) SearchWith(ctx context.Context, q string, params SearchParams) (*SearchResult[MedicineCard], error) {
	return get[SearchResult[MedicineCard]](ctx, c, "/v1/medicines/search", params.query(q))
}

// SearchFull is SearchWith with whole records. It needs a paid plan: a free key gets ErrPlanRequired.
func (c *Client) SearchFull(ctx context.Context, q string, params SearchParams) (*SearchResult[Medicine], error) {
	return get[SearchResult[Medicine]](ctx, c, "/v1/medicines/search", full(params.query(q)))
}

func (params SearchParams) query(q string) url.Values {
	query := url.Values{"q": {q}}

	if params.Limit > 0 {
		query.Set("limit", strconv.Itoa(params.Limit))
	}

	if params.Offset > 0 {
		query.Set("offset", strconv.Itoa(params.Offset))
	}

	if params.Form != "" {
		query.Set("form", params.Form)
	}

	if params.Manufacturer > 0 {
		query.Set("manufacturer", strconv.Itoa(params.Manufacturer))
	}

	if params.Type != "" {
		query.Set("type", string(params.Type))
	}

	if params.DGDAListed != nil {
		query.Set("dgda_listed", strconv.FormatBool(*params.DGDAListed))
	}

	if params.Expand != "" {
		query.Set("expand", params.Expand)
	}

	return query
}

// BarcodeSearchParams are the optional exact barcode search parameters.
type BarcodeSearchParams struct {
	Limit  int
	Offset int
	Expand string
}

// SearchByBarcode finds exact GTIN matches. The API validates the check digit and returns reviewed package matches only,
// always as whole records.
func (c *Client) SearchByBarcode(ctx context.Context, code string, params BarcodeSearchParams) (*SearchResult[Medicine], error) {
	query := url.Values{"code": {code}}

	if params.Limit > 0 {
		query.Set("limit", strconv.Itoa(params.Limit))
	}
	if params.Offset > 0 {
		query.Set("offset", strconv.Itoa(params.Offset))
	}
	if params.Expand != "" {
		query.Set("expand", params.Expand)
	}

	return get[SearchResult[Medicine]](ctx, c, "/v1/medicines/barcode", query)
}

// GetMedicine returns one medicine by its ID in any profile, an old ID, or its UUID. The answer always
// carries the medicine's current ID. Pass "manufacturer" as expand for the whole manufacturer, on a paid plan.
func (c *Client) GetMedicine(ctx context.Context, ref string, expand ...string) (*MedicineDetail, error) {
	return get[MedicineDetail](ctx, c, "/v1/medicines/"+url.PathEscape(ref), expandQuery(expand))
}

// LookupMedicines returns up to 10 medicines by ID in one call: IDs in any profile, old IDs or UUIDs. Items keep
// the order of refs. A ref that names no medicine has a nil Medicine and an Error. Each ref counts as one request
// against your minute and month. The answer leaves out the monograph; use GetMedicine for that. Pass
// "manufacturer" as expand for each whole manufacturer, on a paid plan.
func (c *Client) LookupMedicines(ctx context.Context, refs []string, expand ...string) (*LookupResult, error) {
	payload, err := json.Marshal(struct {
		Refs []string `json:"refs"`
	}{refs})

	if err != nil {
		return nil, err
	}

	// A nil slice would marshal to null; send an empty list so the API answers 400.
	if refs == nil {
		payload = []byte(`{"refs":[]}`)
	}

	body, err := c.do(ctx, http.MethodPost, "/v1/medicines/lookup", expandQuery(expand), payload, true)

	if err != nil {
		return nil, err
	}

	var result LookupResult

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("oushodh: the answer is not the JSON expected: %w", err)
	}

	return &result, nil
}

// ListManufacturers returns one page of manufacturers that have at least one medicine, as short records in ID order.
func (c *Client) ListManufacturers(ctx context.Context, params ManufacturerListParams) (*Page[ManufacturerCard], error) {
	return get[Page[ManufacturerCard]](ctx, c, "/v1/manufacturers", params.query())
}

// ListManufacturersFull is ListManufacturers with whole records.
func (c *Client) ListManufacturersFull(ctx context.Context, params ManufacturerListParams) (*Page[Manufacturer], error) {
	return get[Page[Manufacturer]](ctx, c, "/v1/manufacturers", full(params.query()))
}

func (params ManufacturerListParams) query() url.Values {
	query := url.Values{}

	if params.Limit > 0 {
		query.Set("limit", strconv.Itoa(params.Limit))
	}

	if params.Cursor != "" {
		query.Set("cursor", params.Cursor)
	}

	if !params.UpdatedSince.IsZero() {
		query.Set("updated_since", params.UpdatedSince.UTC().Format("2006-01-02T15:04:05Z"))
	}

	return query
}

// Manufacturers returns every manufacturer as a short record, page after page to the end. It stops at the first
// error and yields it.
func (c *Client) Manufacturers(ctx context.Context, params ManufacturerListParams) iter.Seq2[ManufacturerCard, error] {
	return all(params.Cursor, func(cursor string) (*Page[ManufacturerCard], error) {
		params.Cursor = cursor

		return c.ListManufacturers(ctx, params)
	})
}

// ManufacturersFull is Manufacturers with whole records.
func (c *Client) ManufacturersFull(ctx context.Context, params ManufacturerListParams) iter.Seq2[Manufacturer, error] {
	return all(params.Cursor, func(cursor string) (*Page[Manufacturer], error) {
		params.Cursor = cursor

		return c.ListManufacturersFull(ctx, params)
	})
}

// GetManufacturer returns one manufacturer by its ID, the ID of a medicine's Manufacturer.
func (c *Client) GetManufacturer(ctx context.Context, id int) (*Manufacturer, error) {
	return get[Manufacturer](ctx, c, "/v1/manufacturers/"+strconv.Itoa(id), nil)
}

// ImageURL returns the address of a picture, as product_image gives it. It needs no key.
func (c *Client) ImageURL(file string) string {
	return c.baseURL + "/v1/images/" + url.PathEscape(file)
}

// GetImage returns a picture's bytes (JPEG, PNG or WebP). It sends no key.
func (c *Client) GetImage(ctx context.Context, file string) ([]byte, error) {
	return c.do(ctx, http.MethodGet, "/v1/images/"+url.PathEscape(file), nil, nil, false)
}

func full(query url.Values) url.Values {
	query.Set("view", "full")

	return query
}

func expandQuery(expand []string) url.Values {
	if len(expand) == 0 {
		return nil
	}

	return url.Values{"expand": {strings.Join(expand, ",")}}
}

func all[T any](cursor string, list func(cursor string) (*Page[T], error)) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		next := cursor

		for {
			page, err := list(next)

			if err != nil {
				var zero T

				yield(zero, err)

				return
			}

			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}

			if page.Next == nil {
				return
			}

			next = *page.Next
		}
	}
}

func get[T any](ctx context.Context, c *Client, path string, query url.Values) (*T, error) {
	body, err := c.do(ctx, http.MethodGet, path, query, nil, true)

	if err != nil {
		return nil, err
	}

	var v T

	if err := json.Unmarshal(body, &v); err != nil {
		return nil, fmt.Errorf("oushodh: the answer is not the JSON expected: %w", err)
	}

	return &v, nil
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, payload []byte, auth bool) ([]byte, error) {
	target := c.baseURL + path

	if len(query) > 0 {
		target += "?" + query.Encode()
	}

	t := transport.Transport{
		HTTP:       c.http,
		APIKey:     c.apiKey,
		UserAgent:  "oushodh-go/" + Version,
		Timeout:    c.timeout,
		MaxRetries: c.maxRetries,
	}
	body, err := t.Do(ctx, method, target, payload, auth)

	var e *transport.Error

	if errors.As(err, &e) {
		return nil, &Error{Status: e.Status, Code: e.Code, Message: e.Message, RetryAfter: e.RetryAfter, err: e.Err}
	}

	return body, err
}
