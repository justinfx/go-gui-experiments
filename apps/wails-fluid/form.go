package main

import (
	"context"
	"io"
	"math"
	"os"
	"strconv"
	"unicode/utf8"

	"gguix/core"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	maxNotes     = 500
	maxNotesFile = 64 << 10
)

// formValues is what the controls hold. The form is dirty when it differs from the
// values the item was loaded with, so typing a change back makes it clean again.
type formValues struct {
	name, category, price, status, restock, notes string
	quantity                                      int
	tenths                                        int
	featured                                      bool
}

func valuesOf(it core.Item) formValues {
	v := formValues{name: it.Name, category: it.Category.String(), price: core.FormatPrice(it.PriceCents), status: it.Status.String(),
		notes: it.Notes, quantity: int(it.Quantity), tenths: core.RatingTenths(it.Rating), featured: it.Featured}
	if it.RestockDate != nil {
		v.restock = it.RestockDate.String()
	}
	return v
}

type form struct {
	app  *App
	base formValues

	id, sku, updated                              *fluidui.Property[string]
	name, category, price, status, restock, notes *fluidui.Property[string]
	rating                                        *fluidui.Property[float64]
	featured                                      *fluidui.Property[bool]
	quantity                                      int

	ratingText               fluidui.Ref[string]
	enabled, disabled, dirty *fluidui.Property[bool]
	errors                   map[string]*fluidui.Property[string] // by JSON field name
	loading                  bool
}

var formFields = []string{"name", "category", "priceCents", "quantity", "status", "rating", "featured", "restockDate", "notes"}

func newForm(a *App) form {
	s := func() *fluidui.Property[string] { return fluidui.NewProperty("") }
	f := form{app: a, id: s(), sku: s(), updated: s(), name: s(), category: s(), price: s(), status: s(), restock: s(), notes: s(),
		rating: fluidui.NewProperty(0.0), featured: fluidui.NewProperty(false),
		enabled: fluidui.NewProperty(false), disabled: fluidui.NewProperty(true), dirty: fluidui.NewProperty(false),
		errors: map[string]*fluidui.Property[string]{}}
	f.ratingText = fluidui.Computed(f.rating, func(v float64) string { return core.FormatRating(core.RatingFromTenths(tenths(v))) })
	for _, name := range formFields {
		f.errors[name] = s()
	}
	return f
}

func tenths(v float64) int { return int(math.Round(v * 10)) }

// watch keeps the dirty state. Controls write on the UI thread, where Watch runs.
func (f *form) watch() {
	for _, p := range []*fluidui.Property[string]{f.name, f.category, f.price, f.status, f.restock, f.notes} {
		p.Watch(func(string) { f.changed() })
	}
	f.rating.Watch(func(float64) { f.changed() })
	f.featured.Watch(func(bool) { f.changed() })
}

func (f *form) values() formValues {
	return formValues{name: f.name.Get(), category: f.category.Get(), price: f.price.Get(), status: f.status.Get(), restock: f.restock.Get(),
		notes: f.notes.Get(), quantity: f.quantity, tenths: tenths(f.rating.Get()), featured: f.featured.Get()}
}

func (f *form) changed() {
	if !f.loading {
		f.dirty.Set(f.enabled.Get() && f.values() != f.base)
	}
}

func (f *form) setQuantity(n int) {
	f.quantity = n
	f.changed()
}

// typedQuantity follows the text while it is typed. NumberInput itself reports a
// typed value only on Enter or when it loses focus. Text that is no number yet counts
// as a change too, and the field itself decides about it when it is committed.
func (f *form) typedQuantity(text string) {
	n, err := strconv.Atoi(text)
	if err != nil {
		n = -1
	}
	f.setQuantity(n)
}

func (f *form) load(it core.Item) {
	f.app.item = it
	f.fill(valuesOf(it), strconv.FormatInt(it.ID, 10), it.SKU, core.FormatUpdated(it.UpdatedAt), true)
}

func (f *form) clear() {
	f.app.item = core.Item{}
	f.fill(formValues{}, "", "", "", false)
}

func (f *form) fill(v formValues, id, sku, updated string, on bool) {
	// A focused field keeps what is being typed over a bound value, so leave it first.
	if focused := f.app.ui.Focused(); focused != "" && focused != tableID && focused != cardsID {
		f.app.ui.Blur()
	}
	f.loading = true
	f.base = v
	f.id.Set(id)
	f.sku.Set(sku)
	f.updated.Set(updated)
	f.name.Set(v.name)
	f.category.Set(v.category)
	f.price.Set(v.price)
	f.status.Set(v.status)
	f.restock.Set(v.restock)
	f.notes.Set(v.notes)
	f.rating.Set(float64(v.tenths) / 10)
	f.featured.Set(v.featured)
	f.quantity = v.quantity
	if q := f.app.qty; q != nil {
		_ = q.SetValue(fluidui.NumberValue{Number: float64(v.quantity)})
	}
	f.enabled.Set(on)
	f.disabled.Set(!on)
	f.clearErrors()
	f.loading = false
	f.dirty.Set(false)
}

func (f *form) clearErrors() {
	for _, p := range f.errors {
		p.Set("")
	}
}

func (f *form) showErrors(errs []core.FieldError) {
	f.clearErrors()
	for _, e := range errs {
		if p := f.errors[e.Field]; p != nil && p.Get() == "" {
			p.Set(e.Message)
		}
	}
}

// parse turns the controls into an item, or the errors that stop it.
func (f *form) parse() (core.Item, []core.FieldError) {
	it, v := f.app.item, f.values()
	var errs []core.FieldError
	fail := func(field string, err error) {
		errs = append(errs, core.FieldError{Field: field, Message: err.Error()})
	}
	it.Name, it.Notes, it.Featured = v.name, v.notes, v.featured
	it.Quantity, it.Rating = int32(min(max(v.quantity, math.MinInt32), math.MaxInt32)), core.RatingFromTenths(v.tenths)
	var err error
	if it.Category, err = core.ParseCategory(v.category); err != nil {
		fail("category", err)
	}
	if it.Status, err = core.ParseStatus(v.status); err != nil {
		fail("status", err)
	}
	priceErr := error(nil)
	if it.PriceCents, priceErr = core.ParsePrice(v.price); priceErr != nil {
		fail("priceCents", priceErr)
		it.PriceCents = 0
	}
	it.RestockDate = nil
	if v.restock != "" {
		d, err := core.ParseDate(v.restock)
		if err != nil {
			fail("restockDate", err)
		} else {
			it.RestockDate = &d
		}
	}
	if ve := core.ValidateItem(it); ve != nil {
		errs = append(errs, ve.Errors...)
	}
	return it, errs
}

func (a *App) save() {
	if a.saving || !a.form.enabled.Get() {
		return
	}
	if a.qty != nil && !a.qty.Commit() {
		a.form.showErrors([]core.FieldError{{Field: "quantity", Message: "Quantity must be between 0 and 1,000,000."}})
		return
	}
	if a.qty != nil {
		a.form.setQuantity(int(a.qty.Value().Number))
	}
	if !a.form.dirty.Get() {
		return
	}
	it, errs := a.form.parse()
	if len(errs) > 0 {
		a.form.showErrors(errs)
		return
	}
	a.saving = true
	sent := a.form.values()
	go func() {
		saved, err := a.svc.Update(context.Background(), it)
		a.post(func() { a.saveDone(saved, sent, err) })
	}()
}

func (a *App) saveDone(saved core.Item, sent formValues, err error) {
	a.saving = false
	if err != nil {
		if ve := core.AsValidationError(err); ve != nil {
			a.form.showErrors(ve.Errors)
		} else {
			a.showError(err.Error())
		}
		return
	}
	if a.item.ID == saved.ID {
		if a.form.values() == sent {
			a.form.load(saved)
		} else { // typed on while the save ran: keep that, on the saved item
			a.item, a.form.base = saved, valuesOf(saved)
			a.form.clearErrors()
			a.form.changed()
		}
	}
	a.pager.Invalidate()
}

func (a *App) revert() {
	if a.form.dirty.Get() {
		a.guard(func() {})
	}
}

func (a *App) importNotes() {
	if !a.form.enabled.Get() {
		return
	}
	id := a.item.ID
	go func() {
		path, err := a.plat.OpenTextFile()
		if err != nil || path == "" {
			return
		}
		text, err := readNotes(path)
		a.post(func() {
			switch {
			case err != nil:
				a.showError(err.Error())
			case a.item.ID == id:
				if a.ui.Focused() != "" {
					a.ui.Blur()
				}
				a.form.notes.Set(text)
			}
		})
	}()
}

type tooLarge struct{}

func (tooLarge) Error() string { return "File is too large." }

func readNotes(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxNotesFile+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxNotesFile {
		return "", tooLarge{}
	}
	text := string(data)
	if !utf8.ValidString(text) {
		return "", errNotUTF8
	}
	if r := []rune(text); len(r) > maxNotes {
		text = string(r[:maxNotes])
	}
	return text, nil
}

type stringError string

func (e stringError) Error() string { return string(e) }

const errNotUTF8 = stringError("The file is not UTF-8 text.")

// showError opens the native error dialog, never in bench mode.
func (a *App) showError(message string) {
	if a.bench {
		a.toast("Error", message)
		return
	}
	go a.plat.ShowError(message)
}
