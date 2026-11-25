package main

import (
	"context"
	"strconv"
	"strings"
	"unicode/utf8"

	"gguix/core"

	. "go.hasen.dev/shirei"
	. "go.hasen.dev/shirei/widgets"
)

// formState holds the detail form's editable copies of the selected item.
type formState struct {
	has      bool
	loaded   core.Item
	name     string
	price    string
	qty      string
	restock  string
	notes    string
	category core.Category
	status   core.Status
	rating   float32
	featured bool
	errors   map[string]string
	saving   bool
}

func (f *formState) load(it core.Item) {
	*f = formState{has: true, loaded: it}
	f.name = it.Name
	f.price = core.FormatPrice(it.PriceCents)
	f.qty = strconv.Itoa(int(it.Quantity))
	if it.RestockDate != nil {
		f.restock = it.RestockDate.String()
	}
	f.notes = it.Notes
	f.category = it.Category
	f.status = it.Status
	f.rating = it.Rating
	f.featured = it.Featured
}

func (f *formState) dirty() bool {
	if !f.has {
		return false
	}
	it := f.loaded
	restock := ""
	if it.RestockDate != nil {
		restock = it.RestockDate.String()
	}
	return f.name != it.Name || f.price != core.FormatPrice(it.PriceCents) ||
		f.qty != strconv.Itoa(int(it.Quantity)) || f.restock != restock || f.notes != it.Notes ||
		f.category != it.Category || f.status != it.Status || core.RatingTenths(f.rating) != core.RatingTenths(it.Rating) ||
		f.featured != it.Featured
}

// parse builds the edited item; parse errors are keyed by JSON field name.
func (f *formState) parse() (core.Item, map[string]string) {
	it := f.loaded
	errs := map[string]string{}
	it.Name = f.name
	if c, err := core.ParsePrice(f.price); err != nil {
		errs["priceCents"] = core.ErrPriceFormat.Error()
	} else {
		it.PriceCents = c
	}
	if q, err := strconv.Atoi(strings.TrimSpace(f.qty)); err != nil {
		errs["quantity"] = "Enter a whole number."
	} else if q < 0 || q > 1_000_000 {
		errs["quantity"] = core.MsgQuantity
	} else {
		it.Quantity = int32(q)
	}
	if s := strings.TrimSpace(f.restock); s == "" {
		it.RestockDate = nil
	} else if d, err := core.ParseDate(s); err != nil {
		errs["restockDate"] = "Enter a date like 2026-03-07."
	} else {
		it.RestockDate = &d
	}
	it.Notes = f.notes
	it.Category = f.category
	it.Status = f.status
	it.Rating = core.RatingFromTenths(core.RatingTenths(f.rating))
	it.Featured = f.featured
	return it, errs
}

func (a *App) save() {
	f := &a.form
	if !f.has || f.saving {
		return
	}
	it, errs := f.parse()
	if ve := core.ValidateItem(it); ve != nil {
		for _, e := range ve.Errors {
			if _, ok := errs[e.Field]; !ok {
				errs[e.Field] = e.Message
			}
		}
	}
	if len(errs) > 0 {
		f.errors = errs
		return
	}
	f.errors = nil
	f.saving = true
	a.updates++
	svc := a.svc
	go func() {
		out, err := svc.Update(context.Background(), it)
		Post(func() {
			a.form.saving = false
			if a.selectedID != it.ID {
				return
			}
			if err != nil {
				if ve := core.AsValidationError(err); ve != nil {
					m := map[string]string{}
					for _, e := range ve.Errors {
						m[e.Field] = e.Message
					}
					a.form.errors = m
				} else {
					a.errorText = err.Error()
				}
				return
			}
			a.form.load(out)
			a.pager.Invalidate()
		})
	}()
}

func (a *App) revert() {
	if !a.form.dirty() {
		return
	}
	a.confirm = &confirmDialog{text: "Discard unsaved changes?", discard: func() { a.form.load(a.form.loaded) }}
}

func (a *App) copyRow() {
	if !a.form.has {
		return
	}
	RequestTextCopy(core.ItemCSVRow(a.form.loaded))
	a.flash("Row copied")
}

// applyImportedNotes puts at most the first 500 characters into Notes.
func (a *App) applyImportedNotes(data []byte) {
	if len(data) > 64*1024 {
		a.errorText = "File is too large."
		return
	}
	s := string(data)
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "�")
	}
	r := []rune(s)
	if len(r) > 500 {
		r = r[:500]
	}
	a.form.notes = string(r)
}

func fieldError(f *formState, field string) {
	if msg, ok := f.errors[field]; ok {
		Label(msg, FontSize(11), TextColorVec(CurrentColorScheme.List.Error))
	}
}

// formFieldW is the width available to a form field, taken from the row's
// own resolved width (which tracks the panel). Shirei's TextInput is not
// extrinsic and its content is laid out at its previous frame's width, so a
// filling (Expand/Grow) field never shrinks once it has grown; form fields
// are therefore pinned to this width with FixedWidth.
var formFieldW float32

func formRow(label string, body func()) {
	Container(Attrs(Row, Expand, CrossMid, Gap(8)), func() {
		if w := GetResolvedWidth(); w > 0 {
			formFieldW = max(60, w-96-8)
		}
		Container(Attrs(FixWidth(96)), func() { Label(label) })
		Container(Attrs(Grow(1), Row, CrossMid, Gap(6)), body)
	})
}

// fieldAttrs pins a form text field to the available row width minus reserve.
func fieldAttrs(reserve float32) TextInputAttrs {
	at := inputAttrs()
	if formFieldW > 0 {
		at.MinWidth = max(60, formFieldW-reserve)
		at.FixedWidth = true
	}
	return at
}

func inputAttrs() TextInputAttrs {
	at := DefaultTextInputAttrs()
	at.NoAutoFocus = true
	at.MinWidth = 60 // default ~10em made the form wider than a narrow panel
	return at
}

// valueLabel is a Label wrapped in a named access node carrying its text.
func valueLabel(name, text string, mods ...TextStyleFn) {
	Container(Attrs(), func() {
		NextAccessName(name)
		NextAccessValue(text)
		AssignAccess()
		Label(text, mods...)
	})
}

func (a *App) detailForm() {
	f := &a.form
	enabled := f.has
	Container(Attrs(Viewport, Pad(12), Gap(8)), func() {
		ScrollOnInput()
		// Never scroll sideways: a focused field may ask its scroll parent to
		// reveal the caret, which shifted the whole form when it was wider
		// than the panel.
		if o := GetScrollOffset(); o[0] != 0 {
			SetScrollOffset(Vec2{0, o[1]})
		}
		if !enabled {
			Label("Select an item to edit.", FontWeight(WeightBold))
			// No disabled state exists for TextInput/CheckBox/OptionButton/Slider:
			// the form below is rendered dimmed and click-through instead.
			f = &formState{}
		}
		Container(Attrs(Expand, Gap(8)), func() {
			if !enabled {
				ModAttrs(Trans(0.45), ClickThrough)
			}
			formRow("ID", func() {
				if enabled {
					valueLabel("form-id", strconv.FormatInt(f.loaded.ID, 10))
				}
			})
			formRow("SKU", func() {
				if enabled {
					valueLabel("form-sku", f.loaded.SKU)
				}
			})
			formRow("Name", func() {
				Container(Attrs(Grow(1)), func() {
					NextAccessName("form-name")
					TextInputExt(&f.name, fieldAttrs(0))
					fieldError(f, "name")
				})
			})
			formRow("Category", func() {
				NextAccessName("form-category")
				MenuButton(NoIcon, f.category.String(), func() {
					for _, c := range core.AllCategories {
						if MenuItem(NoIcon, c.String()) {
							f.category = c
						}
					}
				})
			})
			formRow("Price", func() {
				Container(Attrs(Grow(1)), func() {
					NextAccessName("form-price")
					TextInputExt(&f.price, fieldAttrs(0))
					fieldError(f, "priceCents")
				})
			})
			formRow("Quantity", func() {
				Container(Attrs(Grow(1)), func() {
					NextAccessName("form-qty")
					TextInputExt(&f.qty, fieldAttrs(0))
					fieldError(f, "quantity")
				})
			})
			formRow("Status", func() {
				Container(Attrs(Row, Wrap, Gap(10), CrossMid), func() {
					for _, s := range core.AllStatuses {
						NextAccessName("form-status-" + strings.ToLower(s.String()))
						OptionButtonExt(&f.status, s.String(), s, OptionButtonAttrs{})
					}
				})
			})
			formRow("Rating", func() {
				NextAccessName("form-rating")
				Slider(&f.rating, SliderAttrs{Min: 0, Max: 5, Step: 0.1, Width: 140})
				Label(core.FormatRating(f.rating))
			})
			formRow("Featured", func() {
				NextAccessName("form-featured")
				CheckBox(&f.featured, "")
			})
			formRow("Restock date", func() {
				Container(Attrs(Grow(1)), func() {
					Container(Attrs(Row, Expand, CrossMid, Gap(6)), func() {
						at := fieldAttrs(80) // room for the Clear button
						at.Placeholder = "YYYY-MM-DD"
						NextAccessName("form-restock")
						TextInputExt(&f.restock, at)
						if Button(NoIcon, "Clear") {
							f.restock = ""
						}
					})
					fieldError(f, "restockDate")
				})
			})
			formRow("Updated", func() {
				if enabled {
					s := core.FormatUpdated(f.loaded.UpdatedAt)
					if f.loaded.UpdatedAt.IsZero() {
						s = ""
					}
					valueLabel("form-updated", s)
				}
			})
			formRow("Notes", func() {
				Container(Attrs(Grow(1)), func() {
					at := DefaultMultilineTextInputAttrs()
					at.NoAutoFocus = true
					at.Rows = 4
					at.Wrap = true
					if formFieldW > 0 {
						at.MinWidth = formFieldW
						at.FixedWidth = true
					}
					NextAccessName("form-notes")
					TextInputExt(&f.notes, at)
					fieldError(f, "notes")
				})
			})
			Container(Attrs(Row, CrossMid, Gap(8)), func() {
				dirty := f.dirty()
				NextButtonType(ButtonPrimary)
				NextButtonDisabled(!dirty)
				NextAccessName("btn-save")
				if Button(NoIcon, "Save") {
					a.save()
				}
				NextButtonDisabled(!dirty)
				NextAccessName("btn-revert")
				if Button(NoIcon, "Revert") {
					a.revert()
				}
				NextButtonDisabled(!enabled)
				NextAccessName("btn-copyrow")
				if Button(NoIcon, "Copy Row") {
					a.copyRow()
				}
				NextButtonDisabled(!enabled || !canImport)
				NextAccessName("btn-import")
				if Button(NoIcon, "Import Notes…") {
					a.importOpen = true
				}
				if dirty {
					valueLabel("dirty", "Unsaved changes")
				}
			})
		})
	})
}
