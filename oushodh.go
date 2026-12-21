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
const Version = "0.5.0"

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

// ListParams are the options of ListMedicines and Medicines. A zero value leaves the option out.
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
	// Manufacturer keeps only medicines of this manufacturer ID (Medicine.Manufacturer.ID). 0 leaves it out.
	Manufacturer int
	// Type keeps only medicines of this medicine system, such as Herbal. "" leaves it out.
	Type MedicineType
	// DGDAListed keeps only medicines on the DGDA register (true) or not on it (false). nil leaves it out.
	DGDAListed *bool
}

// ManufacturerListParams are the options of ListManufacturers and Manufacturers. A zero value leaves the option out.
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
	var meta Meta

	if err := c.getJSON(ctx, "/v1/meta", nil, &meta); err != nil {
		return nil, err
	}

	return &meta, nil
}

// ListMedicines returns one page of medicines, in the order of their permanent number.
func (c *Client) ListMedicines(ctx context.Context, params ListParams) (*Page, error) {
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

	var page Page

	if err := c.getJSON(ctx, "/v1/medicines", query, &page); err != nil {
		return nil, err
	}

	return &page, nil
}

// Medicines returns every medicine, page after page to the end. It stops at the first error and yields it.
func (c *Client) Medicines(ctx context.Context, params ListParams) iter.Seq2[Medicine, error] {
	return func(yield func(Medicine, error) bool) {
		for {
			page, err := c.ListMedicines(ctx, params)

			if err != nil {
				yield(Medicine{}, err)

				return
			}

			for _, medicine := range page.Items {
				if !yield(medicine, nil) {
					return
				}
			}

			if page.Next == nil {
				return
			}

			params.Cursor = *page.Next
		}
	}
}

// Search returns the best matches for a person typing a name, best match first. limit is 1 to 10; 0 leaves
// it to the API's default of 10. For paging and filters, use SearchWith.
func (c *Client) Search(ctx context.Context, q string, limit int) (*SearchResult, error) {
	return c.SearchWith(ctx, q, SearchParams{Limit: limit})
}

// SearchParams are the options of SearchWith. A zero value leaves the option out.
type SearchParams struct {
	// Limit is the most medicines to return, 1 to 10. The API's default is 10; a bigger number returns 10.
	Limit int
	// Offset skips this many of the best matches, to show the next page. The API's default is 0.
	Offset int
	// Form keeps only medicines in this dosage form, such as "Tablet".
	Form string
	// Manufacturer keeps only medicines of this manufacturer ID (Medicine.Manufacturer.ID). 0 leaves it out.
	Manufacturer int
	// Type keeps only medicines of this medicine system, such as Herbal. "" leaves it out.
	Type MedicineType
	// DGDAListed keeps only medicines on the DGDA register (true) or not on it (false). nil leaves it out.
	DGDAListed *bool
}

// SearchWith is Search with paging and filters. Page on by adding Limit to Offset.
func (c *Client) SearchWith(ctx context.Context, q string, params SearchParams) (*SearchResult, error) {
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

	var result SearchResult

	if err := c.getJSON(ctx, "/v1/medicines/search", query, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// BarcodeSearchParams are the optional exact barcode search parameters.
type BarcodeSearchParams struct {
	Limit  int
	Offset int
	Expand string
}

// SearchByBarcode finds exact GTIN matches. The API validates the check digit and returns reviewed package matches only.
func (c *Client) SearchByBarcode(ctx context.Context, code string, params BarcodeSearchParams) (*SearchResult, error) {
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

	var result SearchResult
	if err := c.getJSON(ctx, "/v1/medicines/barcode", query, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetMedicine returns one medicine by its ID in any profile, an old ID, or its UUID. The answer always
// carries the medicine's current ID.
func (c *Client) GetMedicine(ctx context.Context, ref string) (*MedicineDetail, error) {
	var detail MedicineDetail

	if err := c.getJSON(ctx, "/v1/medicines/"+url.PathEscape(ref), nil, &detail); err != nil {
		return nil, err
	}

	return &detail, nil
}

// LookupMedicines returns up to 10 medicines by ID in one call: IDs in any profile, old IDs or UUIDs. Items keep
// the order of refs. A ref that names no medicine has a nil Medicine and an Error. Each ref counts as one request
// against your minute and month. The answer leaves out the monograph; use GetMedicine for that.
func (c *Client) LookupMedicines(ctx context.Context, refs []string) (*LookupResult, error) {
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

	body, err := c.do(ctx, http.MethodPost, "/v1/medicines/lookup", nil, payload, true)

	if err != nil {
		return nil, err
	}

	var result LookupResult

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("oushodh: the answer is not the JSON expected: %w", err)
	}

	return &result, nil
}

// ListManufacturers returns one page of manufacturers that have at least one medicine, in ID order.
func (c *Client) ListManufacturers(ctx context.Context, params ManufacturerListParams) (*ManufacturerPage, error) {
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

	var page ManufacturerPage

	if err := c.getJSON(ctx, "/v1/manufacturers", query, &page); err != nil {
		return nil, err
	}

	return &page, nil
}

// Manufacturers returns every manufacturer, page after page to the end. It stops at the first error and yields it.
func (c *Client) Manufacturers(ctx context.Context, params ManufacturerListParams) iter.Seq2[Manufacturer, error] {
	return func(yield func(Manufacturer, error) bool) {
		for {
			page, err := c.ListManufacturers(ctx, params)

			if err != nil {
				yield(Manufacturer{}, err)

				return
			}

			for _, manufacturer := range page.Items {
				if !yield(manufacturer, nil) {
					return
				}
			}

			if page.Next == nil {
				return
			}

			params.Cursor = *page.Next
		}
	}
}

// GetManufacturer returns one manufacturer by its ID, the ID of a medicine's Manufacturer.
func (c *Client) GetManufacturer(ctx context.Context, id int) (*Manufacturer, error) {
	var manufacturer Manufacturer

	if err := c.getJSON(ctx, "/v1/manufacturers/"+strconv.Itoa(id), nil, &manufacturer); err != nil {
		return nil, err
	}

	return &manufacturer, nil
}

// ImageURL returns the address of a picture, as product_image gives it. It needs no key.
func (c *Client) ImageURL(file string) string {
	return c.baseURL + "/v1/images/" + url.PathEscape(file)
}

// GetImage returns a picture's bytes (JPEG, PNG or WebP). It sends no key.
func (c *Client) GetImage(ctx context.Context, file string) ([]byte, error) {
	return c.do(ctx, http.MethodGet, "/v1/images/"+url.PathEscape(file), nil, nil, false)
}

func (c *Client) getJSON(ctx context.Context, path string, query url.Values, v any) error {
	body, err := c.do(ctx, http.MethodGet, path, query, nil, true)

	if err != nil {
		return err
	}

	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("oushodh: the answer is not the JSON expected: %w", err)
	}

	return nil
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
