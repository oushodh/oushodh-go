package oushodh

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const testKey = "oush_test_123"

const medicineJSON = `{
	"id": "MED-012933",
	"uuid": "01a1ba6f-f4d6-7143-ac84-9376f520eef8",
	"brand": "Napa",
	"display_brand": "Napa",
	"category": null,
	"product_name": "Napa 500 mg Tablet",
	"product_image": null,
	"images": [],
	"unit": "Strip",
	"size": "10 Tablets",
	"price": 12.5,
	"price_per": "strip",
	"price_source": "dgda_price",
	"unit_prices": [],
	"prices": {
		"currency": "BDT",
		"unit": {"amount": 1.25, "source": "dgda_price"},
		"sizes": [],
		"strip": {"amount": 12.5, "units": 10, "source": "dgda_price", "new_part": 1},
		"packs": [{"amount": 450, "units": null, "label": "30's pack", "source": "dgda_price"}]
	},
	"description_en": null,
	"description_bn": null,
	"dosage_form": "Tablet",
	"strength": "500 mg",
	"generic_name": "Paracetamol",
	"manufacturer": ` + manufacturerJSON + `,
	"last_updated": "2026-11-09T15:27:34Z",
	"dgda_listed": true,
	"medicine_type": "allopathic",
	"new_field": {"a": 1}
}`

func newTestClient(t *testing.T, handler http.HandlerFunc, opts ...Option) *Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client, err := NewClient(append([]Option{WithAPIKey(testKey), WithBaseURL(server.URL + "/")}, opts...)...)

	if err != nil {
		t.Fatal(err)
	}

	return client
}

func writeError(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	fmt.Fprintf(w, `{"error":{"code":%q,"message":"something about %s"}}`, code, code)
}

func TestNewClientNeedsKey(t *testing.T) {
	t.Setenv("OUSHODH_API_KEY", "")

	if _, err := NewClient(); err == nil {
		t.Fatal("want an error with no key")
	}

	t.Setenv("OUSHODH_API_KEY", testKey)

	client, err := NewClient()

	if err != nil {
		t.Fatal(err)
	}

	if client.apiKey != testKey {
		t.Fatal("want the key from OUSHODH_API_KEY")
	}
}

func TestMetaSendsKeyAndUserAgent(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/meta" {
			t.Errorf("path = %q", r.URL.Path)
		}

		if got := r.Header.Get("Authorization"); got != "Bearer "+testKey {
			t.Errorf("Authorization = %q", got)
		}

		if got := r.Header.Get("User-Agent"); got != "oushodh-go/"+Version {
			t.Errorf("User-Agent = %q", got)
		}

		fmt.Fprint(w, `{"client":"acme","id_profile":"med","medicines":58937,"last_import":"2026-11-09T15:27:40Z"}`)
	})

	meta, err := client.Meta(context.Background())

	if err != nil {
		t.Fatal(err)
	}

	if meta.Client != "acme" || meta.IDProfile != "med" || meta.Medicines != 58937 {
		t.Fatalf("meta = %+v", meta)
	}

	if meta.LastImport == nil || !meta.LastImport.Equal(time.Date(2026, 11, 9, 15, 27, 40, 0, time.UTC)) {
		t.Fatalf("last_import = %v", meta.LastImport)
	}
}

func TestListMedicinesFullQuery(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		want := "cursor=abc&limit=500&q=napa+500&updated_since=2026-11-08T09%3A30%3A00Z&view=full"

		if r.URL.Path != "/v1/medicines" || r.URL.RawQuery != want {
			t.Errorf("url = %s?%s", r.URL.Path, r.URL.RawQuery)
		}

		fmt.Fprintf(w, `{"items":[%s],"next":null,"total":1}`, medicineJSON)
	})

	// A time with a zone and a fraction goes out in UTC, to the second.
	since := time.Date(2026, 11, 8, 15, 30, 0, 999, time.FixedZone("BST", 6*3600))
	page, err := client.ListMedicinesFull(context.Background(), ListParams{Limit: 500, Cursor: "abc", UpdatedSince: since, Q: "napa 500"})

	if err != nil {
		t.Fatal(err)
	}

	if page.Total != 1 || page.Next != nil || len(page.Items) != 1 {
		t.Fatalf("page = %+v", page)
	}

	m := page.Items[0]

	if m.ID != "MED-012933" || m.Price == nil || *m.Price != 12.5 || m.MedicineType == nil || *m.MedicineType != Allopathic {
		t.Fatalf("medicine = %+v", m)
	}

	if m.Manufacturer == nil || m.Manufacturer.ID != 7 || m.Manufacturer.Name != "Square Pharmaceuticals PLC." ||
		len(m.Manufacturer.Names) != 2 || m.Manufacturer.About == nil || len(m.Manufacturer.About.Paragraphs) != 2 {
		t.Fatalf("manufacturer = %+v", m.Manufacturer)
	}

	if m.Prices.Strip == nil || m.Prices.Strip.Units == nil || *m.Prices.Strip.Units != 10 || m.Prices.Packs[0].Units != nil {
		t.Fatalf("prices = %+v", m.Prices)
	}

	if string(m.Extra["new_field"]) != `{"a": 1}` || len(m.Extra) != 1 {
		t.Fatalf("extra = %v", m.Extra)
	}

	if string(m.Prices.Strip.Extra["new_part"]) != "1" {
		t.Fatalf("strip extra = %v", m.Prices.Strip.Extra)
	}

	if m.Prices.Extra != nil {
		t.Fatalf("prices extra = %v", m.Prices.Extra)
	}
}

const cardJSON = `{
	"id": "MED-012933",
	"uuid": "01a1ba6f-f4d6-7143-ac84-9376f520eef8",
	"product_name": "Napa 500 mg Tablet",
	"brand": "Napa",
	"strength": "500 mg",
	"dosage_form": "Tablet",
	"generic_name": "Paracetamol",
	"manufacturer": {"id": 7, "name": "Square Pharmaceuticals PLC."},
	"price": 1.25,
	"price_per": "unit",
	"last_updated": "2026-11-09T15:27:34Z"
}`

func TestListsGiveCards(t *testing.T) {
	var body, query string

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery

		fmt.Fprintf(w, `{"items":[%s],"next":null,"total":1}`, body)
	})

	// The second body is a whole record: a card reads that too.
	for _, body = range []string{cardJSON, medicineJSON} {
		page, err := client.ListMedicines(context.Background(), ListParams{})

		if err != nil {
			t.Fatal(err)
		}

		result, err := client.Search(context.Background(), "napa", 0)

		if err != nil {
			t.Fatal(err)
		}

		for _, card := range []MedicineCard{page.Items[0], result.Items[0]} {
			if card.UUID == "" || card.Brand != "Napa" || *card.Strength != "500 mg" || *card.DosageForm != "Tablet" ||
				card.Price == nil || card.PricePer == nil || card.ProductImage != nil || card.Manufacturer.ID != 7 {
				t.Fatalf("card = %+v", card)
			}
		}
	}

	if query != "q=napa" {
		t.Fatalf("query = %q, want no view", query)
	}
}

func TestShortManufacturerHasNoFalseDefaults(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, cardJSON)
	})

	detail, err := client.GetMedicine(context.Background(), "MED-012933")

	if err != nil {
		t.Fatal(err)
	}

	m := detail.Manufacturer

	if m.ID != 7 || m.Name != "Square Pharmaceuticals PLC." || m.DGDAListed != nil || m.Medicines != nil || m.UpdatedAt != nil || m.Names != nil {
		t.Fatalf("manufacturer = %+v", m)
	}
}

func TestFullAndExpandQueries(t *testing.T) {
	var got string

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Path + "?" + r.URL.RawQuery

		if strings.HasSuffix(r.URL.Path, "/search") || strings.HasSuffix(r.URL.Path, "/lookup") {
			fmt.Fprintf(w, `{"items":[%s],"total":1}`, medicineJSON)

			return
		}

		fmt.Fprint(w, medicineJSON)
	})

	ctx := context.Background()
	result, err := client.SearchFull(ctx, "napa", SearchParams{Expand: "manufacturer"})

	if err != nil || got != "/v1/medicines/search?expand=manufacturer&q=napa&view=full" {
		t.Fatalf("url = %s, err = %v", got, err)
	}

	if m := result.Items[0].Manufacturer; m.DGDAListed == nil || !*m.DGDAListed || m.Medicines == nil || *m.Medicines != 120 {
		t.Fatalf("manufacturer = %+v", m)
	}

	if _, err := client.GetMedicine(ctx, "MED-1", "manufacturer"); err != nil || got != "/v1/medicines/MED-1?expand=manufacturer" {
		t.Fatalf("url = %s, err = %v", got, err)
	}

	if _, err := client.LookupMedicines(ctx, []string{"MED-1"}, "manufacturer"); err != nil || got != "/v1/medicines/lookup?expand=manufacturer" {
		t.Fatalf("url = %s, err = %v", got, err)
	}
}

func TestMedicinesFullPagesToTheEnd(t *testing.T) {
	var queries []string

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.RawQuery)

		if len(queries) == 1 {
			fmt.Fprintf(w, `{"items":[%s],"next":"p2","total":2}`, medicineJSON)

			return
		}

		fmt.Fprintf(w, `{"items":[%s],"next":null,"total":2}`, medicineJSON)
	})

	for medicine, err := range client.MedicinesFull(context.Background(), ListParams{Expand: "manufacturer"}) {
		if err != nil || !medicine.DGDAListed {
			t.Fatalf("medicine = %+v, err = %v", medicine, err)
		}
	}

	if strings.Join(queries, " ") != "expand=manufacturer&view=full cursor=p2&expand=manufacturer&view=full" {
		t.Fatalf("queries = %v", queries)
	}
}

func TestMedicinesPagesToTheEnd(t *testing.T) {
	var cursors []string

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		cursor := r.URL.Query().Get("cursor")
		cursors = append(cursors, cursor)

		switch cursor {
		case "":
			fmt.Fprint(w, `{"items":[{"id":"1"},{"id":"2"}],"next":"p2","total":3}`)
		case "p2":
			fmt.Fprint(w, `{"items":[{"id":"3"}],"next":null,"total":3}`)
		default:
			t.Errorf("cursor = %q", cursor)
		}
	})

	var ids []string

	for medicine, err := range client.Medicines(context.Background(), ListParams{Limit: 2}) {
		if err != nil {
			t.Fatal(err)
		}

		ids = append(ids, medicine.ID)
	}

	if strings.Join(ids, ",") != "1,2,3" || strings.Join(cursors, ",") != ",p2" {
		t.Fatalf("ids = %v, cursors = %v", ids, cursors)
	}
}

func TestMedicinesStopsOnBreakAndError(t *testing.T) {
	var calls atomic.Int32

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) > 1 {
			writeError(w, 400, "bad_request")

			return
		}

		fmt.Fprint(w, `{"items":[{"id":"1"},{"id":"2"}],"next":"p2","total":4}`)
	})

	for range client.Medicines(context.Background(), ListParams{}) {
		break
	}

	if calls.Load() != 1 {
		t.Fatalf("calls = %d, want 1", calls.Load())
	}

	var last error

	for _, err := range client.Medicines(context.Background(), ListParams{}) {
		last = err
	}

	if !errors.Is(last, ErrBadRequest) {
		t.Fatalf("err = %v", last)
	}
}

func TestSearchQuery(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/medicines/search" || r.URL.RawQuery != "limit=5&q=napa" {
			t.Errorf("url = %s?%s", r.URL.Path, r.URL.RawQuery)
		}

		fmt.Fprintf(w, `{"items":[%s],"total":42}`, medicineJSON)
	})

	result, err := client.Search(context.Background(), "napa", 5)

	if err != nil {
		t.Fatal(err)
	}

	if result.Total != 42 || result.Items[0].Brand != "Napa" {
		t.Fatalf("result = %+v", result)
	}
}

func TestSearchWithSendsFiltersOnlyWhenSet(t *testing.T) {
	var query string

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery

		fmt.Fprint(w, `{"items":[],"total":0}`)
	})

	listed := false

	_, err := client.SearchWith(context.Background(), "napa", SearchParams{
		Limit: 10, Offset: 20, Form: "Tablet", Manufacturer: 42, Type: Allopathic, DGDAListed: &listed,
	})

	if err != nil {
		t.Fatal(err)
	}

	if query != "dgda_listed=false&form=Tablet&limit=10&manufacturer=42&offset=20&q=napa&type=allopathic" {
		t.Fatalf("query = %q", query)
	}

	// Search without the new arguments sends the request it always did.
	if _, err := client.Search(context.Background(), "napa", 0); err != nil {
		t.Fatal(err)
	}

	if query != "q=napa" {
		t.Fatalf("query = %q, want q=napa", query)
	}
}

func TestListMedicinesTypeAndDGDAListed(t *testing.T) {
	var query string

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery

		fmt.Fprint(w, `{"items":[],"next":null,"total":0}`)
	})

	listed := true

	if _, err := client.ListMedicines(context.Background(), ListParams{Type: Herbal, DGDAListed: &listed}); err != nil {
		t.Fatal(err)
	}

	if query != "dgda_listed=true&type=herbal" {
		t.Fatalf("query = %q", query)
	}
}

func TestDisplayBrand(t *testing.T) {
	cases := map[string]string{
		`"display_brand": "Priga"`: "Priga",
		`"display_brand": null`:    "",
		`"x_other": 1`:             "",
	}

	for field, want := range cases {
		body := strings.Replace(medicineJSON, `"display_brand": "Napa"`, field, 1)

		var medicine Medicine

		if err := json.Unmarshal([]byte(body), &medicine); err != nil {
			t.Fatalf("%q: %v", field, err)
		}

		if medicine.DisplayBrand != want || medicine.Brand != "Napa" {
			t.Fatalf("%q: DisplayBrand = %q, Brand = %q", field, medicine.DisplayBrand, medicine.Brand)
		}
	}
}

func TestSearchByBarcodeQuery(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/medicines/barcode" || r.URL.RawQuery != "code=036000291452&expand=manufacturer&limit=5&offset=10" {
			t.Errorf("url = %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		fmt.Fprintf(w, `{"items":[%s],"total":1}`, medicineJSON)
	})

	result, err := client.SearchByBarcode(context.Background(), "036000291452", BarcodeSearchParams{
		Limit: 5, Offset: 10, Expand: "manufacturer",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Total != 1 || result.Items[0].Brand != "Napa" {
		t.Fatalf("result = %+v", result)
	}
}

func TestGetMedicineEscapesRefAndReadsMonograph(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.EscapedPath() != "/v1/medicines/a%2Fb%20c" {
			t.Errorf("path = %q", r.URL.EscapedPath())
		}

		body := strings.Replace(medicineJSON, `"brand"`, `"monograph":{"source":"example_source","indications":"Fever","composition":null,
			"pharmacology":null,"dosage":null,"interactions":null,"contraindications":null,"side_effects":null,
			"pregnancy_lactation":null,"precautions":null,"overdose":null,"storage":null},"brand"`, 1)
		fmt.Fprint(w, body)
	})

	detail, err := client.GetMedicine(context.Background(), "a/b c")

	if err != nil {
		t.Fatal(err)
	}

	if detail.ID != "MED-012933" || detail.Monograph == nil || *detail.Monograph.Indications != "Fever" {
		t.Fatalf("detail = %+v", detail)
	}

	if _, ok := detail.Extra["monograph"]; ok || len(detail.Extra) != 1 {
		t.Fatalf("extra = %v", detail.Extra)
	}
}

func TestGetMedicineNullMonograph(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"id":"MED-1","monograph":null}`)
	})

	detail, err := client.GetMedicine(context.Background(), "MED-1")

	if err != nil {
		t.Fatal(err)
	}

	if detail.Monograph != nil || detail.Extra != nil {
		t.Fatalf("detail = %+v", detail)
	}
}

func TestImagesWithoutKey(t *testing.T) {
	file := strings.Repeat("a", 64) + ".jpg"

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/images/"+file {
			t.Errorf("path = %q", r.URL.Path)
		}

		if r.Header.Get("Authorization") != "" {
			t.Error("the image request sent a key")
		}

		w.Header().Set("Content-Type", "image/jpeg")
		w.Write([]byte{0xff, 0xd8, 0xff})
	})

	if !strings.HasSuffix(client.ImageURL(file), "/v1/images/"+file) || strings.Contains(client.ImageURL(file), "//v1") {
		t.Fatalf("ImageURL = %q", client.ImageURL(file))
	}

	jpeg, err := client.GetImage(context.Background(), file)

	if err != nil {
		t.Fatal(err)
	}

	if string(jpeg) != "\xff\xd8\xff" {
		t.Fatalf("bytes = %x", jpeg)
	}
}

func TestErrorFamilies(t *testing.T) {
	cases := []struct {
		status int
		code   string
		want   []error
	}{
		{400, "bad_request", []error{ErrBadRequest}},
		{401, "unauthorized", []error{ErrUnauthorized}},
		{403, "plan_expired", []error{ErrForbidden, ErrPlanExpired}},
		{403, "plan_required", []error{ErrForbidden, ErrPlanRequired}},
		{403, "plan_limit", []error{ErrForbidden}},
		{400, "invalid_cursor", []error{ErrBadRequest, ErrInvalidCursor}},
		{413, "body_too_large", []error{ErrBodyTooLarge}},
		{429, "daily_page_limit", []error{ErrRateLimited, ErrDailyLimit}},
		{429, "daily_search_limit", []error{ErrRateLimited, ErrDailyLimit}},
		{429, "sweep_paused", []error{ErrRateLimited, ErrDailyLimit}},
		{429, "daily_limit", []error{ErrRateLimited, ErrDailyLimit}},
		{503, "busy", []error{ErrServer, ErrBusy}},
		{404, "not_found", []error{ErrNotFound}},
		{429, "quota_exceeded", []error{ErrRateLimited, ErrQuotaExceeded}},
		{500, "internal", []error{ErrServer}},
	}
	all := []error{ErrBadRequest, ErrInvalidCursor, ErrUnauthorized, ErrForbidden, ErrPlanRequired, ErrPlanExpired,
		ErrNotFound, ErrBodyTooLarge, ErrRateLimited, ErrQuotaExceeded, ErrDailyLimit, ErrServer, ErrBusy, ErrNetwork}

	for _, tc := range cases {
		t.Run(tc.code, func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				writeError(w, tc.status, tc.code)
			}, WithMaxRetries(0))

			_, err := client.GetMedicine(context.Background(), "MED-1")

			var e *Error

			if !errors.As(err, &e) || e.Status != tc.status || e.Code != tc.code || e.Message != "something about "+tc.code {
				t.Fatalf("err = %#v", err)
			}

			for _, sentinel := range all {
				want := false

				for _, w := range tc.want {
					want = want || w == sentinel
				}

				if errors.Is(err, sentinel) != want {
					t.Errorf("errors.Is(%v) = %v, want %v", sentinel, !want, want)
				}
			}

			if strings.Contains(err.Error(), testKey) {
				t.Fatalf("the key is in the error: %v", err)
			}
		})
	}
}

func TestNonJSONErrorBody(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "<html>bad gateway</html>", http.StatusBadGateway)
	}, WithMaxRetries(0))

	_, err := client.Meta(context.Background())

	var e *Error

	if !errors.As(err, &e) || e.Status != 502 || e.Code != "" || e.Message != "HTTP 502" || !errors.Is(err, ErrServer) {
		t.Fatalf("err = %#v", err)
	}
}

func TestRateLimitedHonoursRetryAfter(t *testing.T) {
	var calls atomic.Int32

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "1")
			writeError(w, 429, "rate_limited")

			return
		}

		fmt.Fprint(w, `{"client":"acme","id_profile":"med","medicines":1,"last_import":null}`)
	})

	start := time.Now()

	if _, err := client.Meta(context.Background()); err != nil {
		t.Fatal(err)
	}

	if calls.Load() != 2 || time.Since(start) < time.Second {
		t.Fatalf("calls = %d after %v", calls.Load(), time.Since(start))
	}
}

func TestQuotaExceededReturnsAtOnce(t *testing.T) {
	var calls atomic.Int32

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Retry-After", "86400")
		writeError(w, 429, "quota_exceeded")
	})

	_, err := client.Meta(context.Background())

	var e *Error

	if !errors.As(err, &e) || e.RetryAfter != 24*time.Hour || calls.Load() != 1 {
		t.Fatalf("err = %#v, calls = %d", err, calls.Load())
	}
}

func TestDailyCodesReturnAtOnce(t *testing.T) {
	for _, code := range []string{"daily_page_limit", "daily_search_limit", "sweep_paused", "daily_limit"} {
		t.Run(code, func(t *testing.T) {
			var calls atomic.Int32

			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				w.Header().Set("Retry-After", "40000")
				writeError(w, 429, code)
			})

			_, err := client.Meta(context.Background())

			var e *Error

			if !errors.As(err, &e) || e.RetryAfter != 40000*time.Second || calls.Load() != 1 {
				t.Fatalf("err = %#v, calls = %d", err, calls.Load())
			}
		})
	}
}

func TestServerErrorRetriedThenSuccess(t *testing.T) {
	var calls atomic.Int32

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) < 3 {
			writeError(w, 500, "internal")

			return
		}

		fmt.Fprint(w, `{"items":[],"total":0}`)
	})

	if _, err := client.Search(context.Background(), "napa", 0); err != nil {
		t.Fatal(err)
	}

	if calls.Load() != 3 {
		t.Fatalf("calls = %d, want 3", calls.Load())
	}
}

func TestRetriesStopAtMax(t *testing.T) {
	var calls atomic.Int32

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		writeError(w, 503, "internal")
	}, WithMaxRetries(1))

	if _, err := client.Meta(context.Background()); !errors.Is(err, ErrServer) {
		t.Fatal(err)
	}

	if calls.Load() != 2 {
		t.Fatalf("calls = %d, want 2", calls.Load())
	}
}

func TestNoRetryOn404(t *testing.T) {
	var calls atomic.Int32

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		writeError(w, 404, "not_found")
	})

	if _, err := client.GetMedicine(context.Background(), "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}

	if calls.Load() != 1 {
		t.Fatalf("calls = %d, want 1", calls.Load())
	}
}

func TestTimeoutWrapsDeadlineExceeded(t *testing.T) {
	block := make(chan struct{})

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-block:
		case <-r.Context().Done():
		}
	}, WithTimeout(50*time.Millisecond), WithMaxRetries(0))

	defer close(block)

	_, err := client.Meta(context.Background())

	if !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, ErrNetwork) {
		t.Fatalf("err = %v", err)
	}

	if strings.Contains(err.Error(), testKey) {
		t.Fatalf("the key is in the error: %v", err)
	}
}

func TestNetworkErrorRetriedAndKeyHidden(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()

	client, err := NewClient(WithAPIKey(testKey), WithBaseURL(server.URL), WithMaxRetries(1))

	if err != nil {
		t.Fatal(err)
	}

	_, err = client.Meta(context.Background())

	var e *Error

	if !errors.As(err, &e) || e.Status != 0 || !errors.Is(err, ErrNetwork) {
		t.Fatalf("err = %#v", err)
	}

	if strings.Contains(err.Error(), testKey) {
		t.Fatalf("the key is in the error: %v", err)
	}
}

func TestCanceledContextStopsRetries(t *testing.T) {
	var calls atomic.Int32

	ctx, cancel := context.WithCancel(context.Background())

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		cancel()
		writeError(w, 500, "internal")
	})

	// The cancel can beat the 500 to the client, so either error is right.
	if _, err := client.Meta(ctx); !errors.Is(err, ErrServer) && !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}

	if calls.Load() != 1 {
		t.Fatalf("calls = %d, want 1", calls.Load())
	}
}

func TestBadJSONIsAnError(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `not json`)
	})

	_, err := client.Meta(context.Background())

	var syntax *json.SyntaxError

	if !errors.As(err, &syntax) || errors.Is(err, ErrNetwork) {
		t.Fatalf("err = %v", err)
	}
}

func TestListMedicinesFiltersOnlyWhenSet(t *testing.T) {
	var query string

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery

		fmt.Fprint(w, `{"items":[],"next":null,"total":0}`)
	})

	if _, err := client.ListMedicines(context.Background(), ListParams{Generic: "Paracetamol", Form: "Tablet", Manufacturer: 7}); err != nil {
		t.Fatal(err)
	}

	if query != "form=Tablet&generic=Paracetamol&manufacturer=7" {
		t.Fatalf("query = %q", query)
	}

	if _, err := client.ListMedicines(context.Background(), ListParams{}); err != nil {
		t.Fatal(err)
	}

	if query != "" {
		t.Fatalf("query = %q, want none", query)
	}
}

func TestLookupMedicines(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)

		if r.Method != http.MethodPost || r.URL.Path != "/v1/medicines/lookup" ||
			r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Authorization") != "Bearer "+testKey ||
			string(body) != `{"refs":["MED-012933","MED-999999"]}` {
			t.Errorf("request = %s %s %s %q", r.Method, r.URL.Path, r.Header.Get("Content-Type"), body)
		}

		fmt.Fprintf(w, `{"items":[{"ref":"MED-012933","medicine":%s},`+
			`{"ref":"MED-999999","medicine":null,"error":{"code":"not_found","message":"No medicine has this ID."}}]}`, medicineJSON)
	})

	result, err := client.LookupMedicines(context.Background(), []string{"MED-012933", "MED-999999"})

	if err != nil {
		t.Fatal(err)
	}

	if len(result.Items) != 2 {
		t.Fatalf("items = %+v", result.Items)
	}

	found, missing := result.Items[0], result.Items[1]

	if found.Ref != "MED-012933" || found.Medicine == nil || found.Medicine.ID != "MED-012933" || found.Error != nil {
		t.Fatalf("found = %+v", found)
	}

	if missing.Medicine != nil || missing.Error == nil || missing.Error.Code != "not_found" {
		t.Fatalf("missing = %+v", missing)
	}
}

func TestLookupMedicinesRetriesLikeAGet(t *testing.T) {
	var calls atomic.Int32

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)

		if calls.Add(1) == 1 {
			writeError(w, 500, "internal")

			return
		}

		if string(body) != `{"refs":["a"]}` {
			t.Errorf("retry body = %q", body)
		}

		fmt.Fprint(w, `{"items":[{"ref":"a","medicine":null,"error":{"code":"ambiguous","message":"m"}}]}`)
	})

	result, err := client.LookupMedicines(context.Background(), []string{"a"})

	if err != nil || calls.Load() != 2 || result.Items[0].Error.Code != "ambiguous" {
		t.Fatalf("calls = %d, result = %+v, err = %v", calls.Load(), result, err)
	}
}

const manufacturerJSON = `{
	"id": 7,
	"name": "Square Pharmaceuticals PLC.",
	"names": [{"name": "Square Pharma", "role": "name"}, {"name": "Square Herbal", "role": "division"}],
	"dgda_listed": true,
	"address": "Dhaka",
	"licence": null,
	"licence_bio": null,
	"licence_non_bio": "L-1",
	"licence_valid_until": "31 Dec, 2027",
	"dgda_status": "Active",
	"medicine_type": "allopathic",
	"website": "https://www.example.com",
	"about": {"paragraphs": ["One.", "Two."], "reviewed": false},
	"medicines": 120,
	"updated_at": "2026-11-09T15:27:34Z"
}`

func TestListManufacturersAndPaging(t *testing.T) {
	var queries []string

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.RawQuery)

		if r.URL.Path != "/v1/manufacturers" {
			t.Errorf("path = %s", r.URL.Path)
		}

		if r.URL.Query().Get("cursor") == "" {
			fmt.Fprintf(w, `{"items":[%s],"next":"p2","total":2}`, manufacturerJSON)

			return
		}

		fmt.Fprint(w, `{"items":[{"id":8,"name":"B","names":[],"about":null,"updated_at":"2026-11-09T15:27:34Z"}],"next":null,"total":2}`)
	})

	since := time.Date(2026, 11, 8, 9, 30, 0, 0, time.UTC)
	page, err := client.ListManufacturersFull(context.Background(), ManufacturerListParams{Limit: 1, UpdatedSince: since})

	if err != nil {
		t.Fatal(err)
	}

	m := page.Items[0]

	if queries[0] != "limit=1&updated_since=2026-11-08T09%3A30%3A00Z&view=full" || page.Total != 2 || page.Next == nil || *page.Next != "p2" {
		t.Fatalf("query = %q, page = %+v", queries[0], page)
	}

	if m.ID != 7 || m.Names[1].Role != "division" || m.LicenceNonBio == nil || *m.LicenceNonBio != "L-1" || m.Licence != nil ||
		m.About == nil || m.About.Reviewed || len(m.About.Paragraphs) != 2 || m.Medicines != 120 || m.UpdatedAt.Year() != 2026 {
		t.Fatalf("manufacturer = %+v", m)
	}

	var ids []int

	for manufacturer, err := range client.Manufacturers(context.Background(), ManufacturerListParams{Limit: 1}) {
		if err != nil {
			t.Fatal(err)
		}

		ids = append(ids, manufacturer.ID)
	}

	if len(ids) != 2 || ids[0] != 7 || ids[1] != 8 {
		t.Fatalf("ids = %v", ids)
	}
}

func TestGetManufacturer(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/manufacturers/7" {
			fmt.Fprint(w, manufacturerJSON)

			return
		}

		writeError(w, 404, "not_found")
	})

	m, err := client.GetManufacturer(context.Background(), 7)

	if err != nil || m.Name != "Square Pharmaceuticals PLC." || m.Website == nil {
		t.Fatalf("m = %+v, err = %v", m, err)
	}

	if _, err := client.GetManufacturer(context.Background(), 8); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestMedicineManufacturerNull(t *testing.T) {
	var m Medicine

	body := strings.Replace(medicineJSON, `"manufacturer": `+manufacturerJSON+`,`, `"manufacturer": null,`, 1)
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		t.Fatal(err)
	}

	if m.Manufacturer != nil || !strings.Contains(body, `"manufacturer": null`) {
		t.Fatalf("manufacturer = %+v", m.Manufacturer)
	}
}
