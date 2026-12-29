package oushodh

import (
	"encoding/json"
	"reflect"
	"strings"
	"time"
)

// MedicineType is the DGDA register that lists a medicine.
type MedicineType string

const (
	Allopathic   MedicineType = "allopathic"
	Homoeopathic MedicineType = "homoeopathic"
	Herbal       MedicineType = "herbal"
	Ayurvedic    MedicineType = "ayurvedic"
	Unani        MedicineType = "unani"
)

// MedicineCard is the short record of a medicine that lists and name search give. A value no source gives is nil.
// Never show Price without PricePer: both are nil when the medicine has a price for each size. GetMedicine has the
// rest.
//
// Extra holds every other field the API sent, by name.
type MedicineCard struct {
	ID           string                `json:"id"`
	UUID         string                `json:"uuid"`
	ProductName  string                `json:"product_name"`
	Brand        string                `json:"brand"`
	Strength     *string               `json:"strength"`
	DosageForm   *string               `json:"dosage_form"`
	GenericName  *string               `json:"generic_name"`
	Manufacturer *MedicineManufacturer `json:"manufacturer"`
	Price        *float64              `json:"price"`
	PricePer     *string               `json:"price_per"`
	ProductImage *string               `json:"product_image"`
	LastUpdated  time.Time             `json:"last_updated"`

	Extra map[string]json.RawMessage `json:"-"`
}

// Medicine is the whole record of one brand in one strength and dosage form. A value no source gives is nil.
//
// Extra holds the fields the API adds after this version of the SDK, by name.
type Medicine struct {
	ID    string `json:"id"`
	UUID  string `json:"uuid"`
	Brand string `json:"brand"`
	// DisplayBrand is the brand to show people, such as "Priga" for the brand "Priga 25 Capsule". The API never
	// sends null: it is Brand when nothing changed. An answer without the field leaves it empty.
	DisplayBrand  string                `json:"display_brand"`
	Category      *string               `json:"category"`
	ProductName   string                `json:"product_name"`
	ProductImage  *string               `json:"product_image"`
	Images        []string              `json:"images"`
	Unit          *string               `json:"unit"`
	Size          *string               `json:"size"`
	Price         *float64              `json:"price"`
	PricePer      *string               `json:"price_per"`
	PriceSource   *string               `json:"price_source"`
	UnitPrices    []UnitPrice           `json:"unit_prices"`
	Prices        Prices                `json:"prices"`
	DescriptionEN *string               `json:"description_en"`
	DescriptionBN *string               `json:"description_bn"`
	DosageForm    *string               `json:"dosage_form"`
	Strength      *string               `json:"strength"`
	GenericName   *string               `json:"generic_name"`
	Manufacturer  *MedicineManufacturer `json:"manufacturer"`
	LastUpdated   time.Time             `json:"last_updated"`
	DGDAListed    bool                  `json:"dgda_listed"`
	MedicineType  *MedicineType         `json:"medicine_type"`

	Extra map[string]json.RawMessage `json:"-"`
}

// UnitPrice is the MRP of one unit in one pack size. Kept for older clients: read Prices.Sizes.
type UnitPrice struct {
	Size  *string `json:"size"`
	Price float64 `json:"price"`

	Extra map[string]json.RawMessage `json:"-"`
}

// Prices holds every MRP the sources state for a medicine, in Bangladeshi taka.
type Prices struct {
	Currency string       `json:"currency"`
	Unit     *UnitAmount  `json:"unit"`
	Sizes    []SizeAmount `json:"sizes"`
	Strip    *StripAmount `json:"strip"`
	Packs    []PackAmount `json:"packs"`

	Extra map[string]json.RawMessage `json:"-"`
}

// UnitAmount is the MRP of one unit, such as a tablet or a bottle.
type UnitAmount struct {
	Amount float64 `json:"amount"`
	Source string  `json:"source"`

	Extra map[string]json.RawMessage `json:"-"`
}

// SizeAmount is the unit price in one pack size.
type SizeAmount struct {
	Size   *string `json:"size"`
	Amount float64 `json:"amount"`
	Source string  `json:"source"`

	Extra map[string]json.RawMessage `json:"-"`
}

// StripAmount is the MRP of one strip. Units is nil when the source does not say.
type StripAmount struct {
	Amount float64  `json:"amount"`
	Units  *float64 `json:"units"`
	Source string   `json:"source"`

	Extra map[string]json.RawMessage `json:"-"`
}

// PackAmount is the MRP of one pack or box. Units is nil when the source does not say.
type PackAmount struct {
	Amount float64  `json:"amount"`
	Units  *float64 `json:"units"`
	Label  string   `json:"label"`
	Source string   `json:"source"`

	Extra map[string]json.RawMessage `json:"-"`
}

// MedicineDetail is one medicine with its medical text. Monograph is nil when no source gives any text.
type MedicineDetail struct {
	Medicine
	Monograph *Monograph `json:"monograph"`
}

// Monograph is the medical text of a medicine, as its source wrote it, in English. Some text holds HTML tags.
type Monograph struct {
	Source             string  `json:"source"`
	Indications        *string `json:"indications"`
	Composition        *string `json:"composition"`
	Pharmacology       *string `json:"pharmacology"`
	Dosage             *string `json:"dosage"`
	Interactions       *string `json:"interactions"`
	Contraindications  *string `json:"contraindications"`
	SideEffects        *string `json:"side_effects"`
	PregnancyLactation *string `json:"pregnancy_lactation"`
	Precautions        *string `json:"precautions"`
	Overdose           *string `json:"overdose"`
	Storage            *string `json:"storage"`

	Extra map[string]json.RawMessage `json:"-"`
}

// Page is one page of a list. Next is nil on the last page.
type Page[T any] struct {
	Items []T     `json:"items"`
	Next  *string `json:"next"`
	Total int     `json:"total"`

	Extra map[string]json.RawMessage `json:"-"`
}

// SearchResult is the best matches, best first, and the count of every match.
type SearchResult[T any] struct {
	Items []T `json:"items"`
	Total int `json:"total"`

	Extra map[string]json.RawMessage `json:"-"`
}

// ManufacturerName is another name linked to a manufacturer. Role is "division" or "name" (another spelling).
type ManufacturerName struct {
	Name string `json:"name"`
	Role string `json:"role"`

	Extra map[string]json.RawMessage `json:"-"`
}

// ManufacturerAbout is a short profile. Reviewed is false while no person has checked the text.
type ManufacturerAbout struct {
	Paragraphs []string `json:"paragraphs"`
	Reviewed   bool     `json:"reviewed"`

	Extra map[string]json.RawMessage `json:"-"`
}

// Manufacturer is one company. Name is the DGDA register spelling. A value no source gives is nil.
type Manufacturer struct {
	ID                int                `json:"id"`
	Name              string             `json:"name"`
	Names             []ManufacturerName `json:"names"`
	DGDAListed        bool               `json:"dgda_listed"`
	Address           *string            `json:"address"`
	Licence           *string            `json:"licence"`
	LicenceBio        *string            `json:"licence_bio"`
	LicenceNonBio     *string            `json:"licence_non_bio"`
	LicenceValidUntil *string            `json:"licence_valid_until"`
	DGDAStatus        *string            `json:"dgda_status"`
	MedicineType      *string            `json:"medicine_type"`
	Website           *string            `json:"website"`
	About             *ManufacturerAbout `json:"about"`
	Medicines         int                `json:"medicines"`
	UpdatedAt         time.Time          `json:"updated_at"`

	Extra map[string]json.RawMessage `json:"-"`
}

// ManufacturerCard is the short record of a manufacturer that lists give. GetManufacturer has the rest.
//
// Extra holds every other field the API sent, by name.
type ManufacturerCard struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	MedicineType *string   `json:"medicine_type"`
	Medicines    int       `json:"medicines"`
	UpdatedAt    time.Time `json:"updated_at"`

	Extra map[string]json.RawMessage `json:"-"`
}

// MedicineManufacturer is the manufacturer of a medicine. ID and Name are always there. The other fields are nil
// unless you asked for the whole manufacturer with Expand "manufacturer", which needs a paid plan.
type MedicineManufacturer struct {
	ID                int                `json:"id"`
	Name              string             `json:"name"`
	Names             []ManufacturerName `json:"names"`
	DGDAListed        *bool              `json:"dgda_listed"`
	Address           *string            `json:"address"`
	Licence           *string            `json:"licence"`
	LicenceBio        *string            `json:"licence_bio"`
	LicenceNonBio     *string            `json:"licence_non_bio"`
	LicenceValidUntil *string            `json:"licence_valid_until"`
	DGDAStatus        *string            `json:"dgda_status"`
	MedicineType      *string            `json:"medicine_type"`
	Website           *string            `json:"website"`
	About             *ManufacturerAbout `json:"about"`
	Medicines         *int               `json:"medicines"`
	UpdatedAt         *time.Time         `json:"updated_at"`

	Extra map[string]json.RawMessage `json:"-"`
}

// LookupError says why a ref named no medicine. Code is "not_found" or "ambiguous" (a display ID in more than
// one profile: send the UUID).
type LookupError struct {
	Code    string `json:"code"`
	Message string `json:"message"`

	Extra map[string]json.RawMessage `json:"-"`
}

// LookupItem is the answer for one ref. Medicine is nil when the ref names none, and Error says why.
type LookupItem struct {
	Ref      string       `json:"ref"`
	Medicine *Medicine    `json:"medicine"`
	Error    *LookupError `json:"error"`

	Extra map[string]json.RawMessage `json:"-"`
}

// LookupResult is the answers of LookupMedicines, in the order of the refs sent.
type LookupResult struct {
	Items []LookupItem `json:"items"`

	Extra map[string]json.RawMessage `json:"-"`
}

// Meta is the account a key belongs to and the data it reads.
type Meta struct {
	Client     string     `json:"client"`
	IDProfile  string     `json:"id_profile"`
	Medicines  int        `json:"medicines"`
	LastImport *time.Time `json:"last_import"`

	Extra map[string]json.RawMessage `json:"-"`
}

func (m *MedicineCard) UnmarshalJSON(data []byte) error {
	type plain MedicineCard

	return decode(data, (*plain)(m), &m.Extra)
}

func (m *Medicine) UnmarshalJSON(data []byte) error {
	type plain Medicine

	return decode(data, (*plain)(m), &m.Extra)
}

func (d *MedicineDetail) UnmarshalJSON(data []byte) error {
	var rest struct {
		Monograph *Monograph `json:"monograph"`
	}

	if err := json.Unmarshal(data, &d.Medicine); err != nil {
		return err
	}

	if err := json.Unmarshal(data, &rest); err != nil {
		return err
	}

	d.Monograph = rest.Monograph
	delete(d.Extra, "monograph")

	if len(d.Extra) == 0 {
		d.Extra = nil
	}

	return nil
}

func (u *UnitPrice) UnmarshalJSON(data []byte) error {
	type plain UnitPrice

	return decode(data, (*plain)(u), &u.Extra)
}

func (p *Prices) UnmarshalJSON(data []byte) error {
	type plain Prices

	return decode(data, (*plain)(p), &p.Extra)
}

func (a *UnitAmount) UnmarshalJSON(data []byte) error {
	type plain UnitAmount

	return decode(data, (*plain)(a), &a.Extra)
}

func (a *SizeAmount) UnmarshalJSON(data []byte) error {
	type plain SizeAmount

	return decode(data, (*plain)(a), &a.Extra)
}

func (a *StripAmount) UnmarshalJSON(data []byte) error {
	type plain StripAmount

	return decode(data, (*plain)(a), &a.Extra)
}

func (a *PackAmount) UnmarshalJSON(data []byte) error {
	type plain PackAmount

	return decode(data, (*plain)(a), &a.Extra)
}

func (m *Monograph) UnmarshalJSON(data []byte) error {
	type plain Monograph

	return decode(data, (*plain)(m), &m.Extra)
}

func (p *Page[T]) UnmarshalJSON(data []byte) error {
	type plain Page[T]

	return decode(data, (*plain)(p), &p.Extra)
}

func (s *SearchResult[T]) UnmarshalJSON(data []byte) error {
	type plain SearchResult[T]

	return decode(data, (*plain)(s), &s.Extra)
}

func (n *ManufacturerName) UnmarshalJSON(data []byte) error {
	type plain ManufacturerName

	return decode(data, (*plain)(n), &n.Extra)
}

func (a *ManufacturerAbout) UnmarshalJSON(data []byte) error {
	type plain ManufacturerAbout

	return decode(data, (*plain)(a), &a.Extra)
}

func (m *Manufacturer) UnmarshalJSON(data []byte) error {
	type plain Manufacturer

	return decode(data, (*plain)(m), &m.Extra)
}

func (m *ManufacturerCard) UnmarshalJSON(data []byte) error {
	type plain ManufacturerCard

	return decode(data, (*plain)(m), &m.Extra)
}

func (m *MedicineManufacturer) UnmarshalJSON(data []byte) error {
	type plain MedicineManufacturer

	return decode(data, (*plain)(m), &m.Extra)
}

func (e *LookupError) UnmarshalJSON(data []byte) error {
	type plain LookupError

	return decode(data, (*plain)(e), &e.Extra)
}

func (i *LookupItem) UnmarshalJSON(data []byte) error {
	type plain LookupItem

	return decode(data, (*plain)(i), &i.Extra)
}

func (r *LookupResult) UnmarshalJSON(data []byte) error {
	type plain LookupResult

	return decode(data, (*plain)(r), &r.Extra)
}

func (m *Meta) UnmarshalJSON(data []byte) error {
	type plain Meta

	return decode(data, (*plain)(m), &m.Extra)
}

// decode fills v, then puts every member that has no field in v into extra.
func decode(data []byte, v any, extra *map[string]json.RawMessage) error {
	var all map[string]json.RawMessage

	if err := json.Unmarshal(data, v); err != nil {
		return err
	}

	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}

	t := reflect.TypeOf(v).Elem()

	for i := range t.NumField() {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ",")
		delete(all, name)
	}

	if len(all) == 0 {
		all = nil
	}

	*extra = all

	return nil
}
