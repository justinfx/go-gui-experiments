package main

import (
	"fmt"
	"strings"

	"gguix/core"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// IDs exist where code, a test or the automation tools need to find a widget.
const (
	searchID   = "search"
	catID      = "categories"
	statusID   = "status-filter"
	gotoID     = "goto"
	goID       = "go"
	viewID     = "view"
	exportID   = "export"
	themeID    = "theme"
	tableBox   = "table-box"
	cardsBox   = "cards-box"
	tableID    = "table"
	cardsID    = "cards"
	headerID   = "table-header"
	listPane   = "list-pane"
	formPane   = "form-pane"
	nameID     = "name"
	priceID    = "price"
	quantityID = "quantity"
	notesID    = "notes"
	restockID  = "restock"
	saveID     = "save"
	revertID   = "revert"
	countID    = "count"
	cancelID   = "cancel-export"
	identityID = "identity"
	hostBtnID  = "host-button"
	hostID     = "host-dialog"
	hostClose  = "host-close"
)

// content builds the window. It runs once.
func (a *App) content() fluidui.Element {
	return fluidui.FlexColumn(
		a.toolbar(),
		fluidui.NewSeparator(),
		a.mainArea(),
		fluidui.NewSeparator(),
		a.statusBar(),
		a.hostDialog(),
		fluidui.NewToaster(fluidui.ToasterOptions{}).Into(&a.toasts),
	)
}

func (a *App) toolbar() fluidui.Element {
	statuses := []fluidui.SelectOption{{Value: allStatuses, Label: "All statuses"}}
	for _, s := range core.AllStatuses {
		statuses = append(statuses, fluidui.SelectOption{Value: s.String(), Label: s.String()})
	}
	return fluidui.FlexRow(
		fluidui.Input().ID(searchID).Placeholder("Search name or SKU").BindValue(a.search).OnChange(a.searchTyped).
			Width(fluidui.Px(280)).MinWidth(fluidui.Px(140)),
		fluidui.NewDropdownMenu("Categories", fluidui.DropdownMenuProps{
			Variant: fluidui.Outline,
			OnAction: func(v string) {
				if v == clearCategoriesItem {
					a.clearCategories()
				}
			},
			OnChange: func(m fluidui.MenuChange) {
				if c, err := core.ParseCategory(m.Value); err == nil {
					a.setCategory(c, m.Checked)
				}
			},
		}).ID(catID).BindText(a.catLabel).BindOptions(a.catOptions).Width(fluidui.Px(136)).NoShrink(),
		fluidui.NewSelect(fluidui.SelectProps{Options: statuses, OnChange: a.setStatus}).ID(statusID).BindValue(a.statusChoice).
			AccessibleName("Status filter").Width(fluidui.Px(136)).NoShrink(),
		fluidui.Input().ID(gotoID).Placeholder("Go to row").BindValue(a.gotoText).
			OnCommit(func(v string) { a.gotoText.Set(v); a.goToTyped() }).Width(fluidui.Px(96)).NoShrink(),
		fluidui.Button("Go").ID(goID).Variant(fluidui.Outline).OnClick(a.goToTyped),
		fluidui.NewToggleGroup(fluidui.ToggleGroupProps{
			Variant: fluidui.Outline, Values: []string{a.viewChoice.Get()},
			Options: []fluidui.Choice{{Value: core.ViewTable, Text: "Table"}, {Value: core.ViewCards, Text: "Cards"}},
			OnChange: func(v []string) {
				// A toggle group can be switched off entirely; a view cannot.
				cards := a.cardsView
				if len(v) > 0 {
					cards = v[0] == core.ViewCards
				}
				a.ui.Post(func() { a.setView(cards) })
			},
		}).ID(viewID).BindValue(a.viewChoice).NoShrink(),
		fluidui.FlexRow().Grow(1),
		fluidui.Button("Export CSV").ID(exportID).Variant(fluidui.Outline).BindEnabled(a.exportOff).OnClick(a.exportCSV),
		fluidui.NewSelect(fluidui.SelectProps{Options: []fluidui.SelectOption{
			{Value: core.ThemeSystem, Label: "System"}, {Value: core.ThemeLight, Label: "Light"}, {Value: core.ThemeDark, Label: "Dark"},
		}, OnChange: a.setTheme}).ID(themeID).BindValue(a.themeChoice).AccessibleName("Theme").Width(fluidui.Px(104)).NoShrink(),
	).Gap(8).Padding(8, 12).Align(fluidui.AlignCenter).NoShrink()
}

func (a *App) mainArea() fluidui.Element {
	list := fluidui.FlexColumn(a.tableElement(), a.cardsElement()).ID(listPane)
	return fluidui.NewResizable(fluidui.ResizableProps{Options: fluidui.ResizableOptions{
		WithHandle: true,
		Panels:     map[string]fluidui.ResizablePanelOptions{listPane: {Size: 65, MinSize: 35, MaxSize: 75}},
	}}, list, a.formElement()).Grow(1).Basis(fluidui.Px(0)).MinHeight(fluidui.Px(0))
}

// listBox holds a list, the probe that reports its height, and the empty message.
func (a *App) listBox(id string, list fluidui.Element) fluidui.Element {
	zero := fluidui.Px(0)
	return fluidui.FlexColumn(
		fluidui.NewCustomElement(&sizeProbe{app: a, id: id}, fluidui.CustomElementOptions{}).Absolute(zero, zero, zero, zero),
		list,
		fluidui.FlexRow(fluidui.Text("No items match.").Muted()).Center().Absolute(zero, zero, zero, zero).BindVisible(a.noItems),
	).Grow(1).Basis(zero).MinHeight(zero)
}

func (a *App) listOptions(rowH float64, paint func(*fluidui.Renderer, int, fluidui.Rect, fluidui.VirtualRowState)) fluidui.VirtualListOptions {
	return fluidui.VirtualListOptions{
		RowHeight: rowH, Paint: paint,
		OnSelect: a.selectRow,
		OnPress:  func(i int, _, _ float64) bool { return a.pressRow(i) },
		OnKey:    a.listKey,
		AccessibleLabel: func(i int) string {
			if it, ok := a.pager.Row(i); ok {
				return fmt.Sprintf("%s, %s, %s, %s", it.Name, it.SKU, core.FormatPrice(it.PriceCents), it.Status)
			}
			return "Loading"
		},
	}
}

func fillList(e fluidui.Element) fluidui.Element {
	return e.Grow(1).Basis(fluidui.Px(0)).MinHeight(fluidui.Px(0)).Width(fluidui.Percent(100))
}

func (a *App) tableElement() fluidui.Element {
	label := "Columns. Press a heading to sort by it, drag its right edge to resize it."
	list := fluidui.NewVirtualList(a.listOptions(tableRowH, a.paintTableRow)).ID(tableID).Into(&a.table).
		OnScroll(func(fluidui.ScrollOffset) { a.updateVisible() }).AccessibleName("Items")
	box := fluidui.FlexColumn(
		fluidui.NewCustomElement(a.header, fluidui.CustomElementOptions{Accessibility: &fluidui.AccessibilityOptions{Label: &label}}).
			ID(headerID).Height(fluidui.Px(headerH)).Width(fluidui.Percent(100)).NoShrink(),
		a.listBox(tableID, fillList(list)),
	).ID(tableBox).Grow(1).Basis(fluidui.Px(0)).MinHeight(fluidui.Px(0))
	box.Widget.Hidden = a.cardsView
	return box
}

func (a *App) cardsElement() fluidui.Element {
	o := a.listOptions(cardRowH, a.paintCard)
	o.FixedRowHeight = true // the spec fixes a card at 96 px
	list := fluidui.NewVirtualList(o).ID(cardsID).Into(&a.cards).
		OnScroll(func(fluidui.ScrollOffset) { a.updateVisible() }).AccessibleName("Items")
	box := fluidui.FlexColumn(a.listBox(cardsID, fillList(list))).ID(cardsBox).Padding(8, 0, 0, 8).
		Grow(1).Basis(fluidui.Px(0)).MinHeight(fluidui.Px(0))
	box.Widget.Hidden = !a.cardsView
	return box
}

// row is one line of the form: a label column, the control, and its error under it.
func (a *App) row(label, field string, control fluidui.Element) fluidui.Element {
	right := []fluidui.Element{control}
	if p := a.form.errors[field]; p != nil {
		shown := fluidui.Computed(p, func(s string) bool { return s != "" })
		right = append(right, fluidui.NewFieldError("").ID("error-"+field).BindText(p).BindVisible(shown))
	}
	return fluidui.FlexRow(
		fluidui.Text(label).FontSize(13).Muted().Width(fluidui.Px(92)).NoShrink(),
		fluidui.FlexColumn(right...).Gap(4).Grow(1).Basis(fluidui.Px(0)).MinWidth(fluidui.Px(0)),
	).Gap(8).Align(fluidui.AlignCenter)
}

func (a *App) formElement() fluidui.Element {
	f := &a.form
	var cats []fluidui.SelectOption
	for _, c := range core.AllCategories {
		cats = append(cats, fluidui.SelectOption{Value: c.String(), Label: c.String()})
	}
	var statuses []fluidui.Choice
	for _, s := range core.AllStatuses {
		statuses = append(statuses, fluidui.Choice{Value: s.String(), Text: s.String()})
	}
	readOnly := func(p *fluidui.Property[string]) fluidui.Element {
		return fluidui.Text("").BindText(p).FontSize(14).Height(fluidui.TextPx(20))
	}
	quantity := fluidui.NewNumberInput(fluidui.NumberInputOptions{
		Min: fluidui.NumberLimit(0), Max: fluidui.NumberLimit(1_000_000), Step: 1,
		OnChange: func(v fluidui.NumberValue) { f.setQuantity(int(v.Number)) },
		OnCommit: func(v fluidui.NumberValue) { f.setQuantity(int(v.Number)) },
	}).ID(quantityID).Into(&a.qty).BindEnabled(f.enabled)

	fields := fluidui.FlexColumn(
		fluidui.Text("Select an item to edit.").BindVisible(f.disabled),
		a.row("ID", "", readOnly(f.id)),
		a.row("SKU", "", readOnly(f.sku)),
		a.row("Name", "name", fluidui.Input().ID(nameID).AccessibleName("Name").BindValue(f.name).BindEnabled(f.enabled).Fluid()),
		a.row("Category", "category", fluidui.NewSelect(fluidui.SelectProps{Options: cats}).ID("category").AccessibleName("Category").
			BindValue(f.category).BindEnabled(f.enabled).Fluid()),
		a.row("Price", "priceCents", fluidui.Input().ID(priceID).AccessibleName("Price").BindValue(f.price).BindEnabled(f.enabled).Fluid()),
		a.row("Quantity", "quantity", quantity),
		a.row("Status", "status", fluidui.NewRadioGroup(fluidui.RadioGroupProps{Options: statuses}).ID("status").
			BindValue(f.status).BindEnabled(f.enabled).Direction(fluidui.Row).Wrap()),
		a.row("Rating", "rating", fluidui.FlexRow(
			fluidui.NewSlider(fluidui.SliderProps{Min: 0, Max: 5, Step: 0.1}).ID("rating").AccessibleName("Rating").
				BindNumber(f.rating).BindEnabled(f.enabled).Grow(1),
			fluidui.Text("").ID("rating-text").BindText(f.ratingText).FontSize(14).Width(fluidui.Px(28)),
		).Gap(8).Align(fluidui.AlignCenter)),
		a.row("Featured", "featured", fluidui.FlexRow(fluidui.Checkbox().ID("featured").AccessibleName("Featured").
			BindChecked(f.featured).BindEnabled(f.enabled))),
		a.row("Restock date", "restockDate", fluidui.FlexRow(
			fluidui.NewDatePicker(fluidui.DatePickerProps{Placeholder: "No date", Options: fluidui.DatePickerOptions{
				Format: func(s fluidui.CalendarSelection) string {
					if len(s.Dates) == 0 {
						return ""
					}
					return core.DateOf(s.Dates[0]).String()
				}}}).
				ID(restockID).AccessibleName("Restock date").BindValue(f.restock).BindEnabled(f.enabled).Grow(1),
			fluidui.Button("Clear").Variant(fluidui.Outline).BindEnabled(f.enabled).OnClick(func() { f.restock.Set("") }),
		).Gap(8)),
		a.row("Updated", "", readOnly(f.updated)),
		a.row("Notes", "notes", fluidui.Textarea().ID(notesID).AccessibleName("Notes").BindValue(f.notes).BindEnabled(f.enabled).
			Height(fluidui.TextPx(96)).Fluid()),
	).Gap(8).Padding(12).Fluid()

	return fluidui.FlexColumn(
		fluidui.ScrollArea(fields).Grow(1).Basis(fluidui.Px(0)).MinHeight(fluidui.Px(0)).Width(fluidui.Percent(100)),
		fluidui.FlexColumn(fluidui.FlexRow(
			fluidui.Button("Save").ID(saveID).BindEnabled(f.dirty).OnClick(a.save),
			fluidui.Button("Revert").ID(revertID).Variant(fluidui.Outline).BindEnabled(f.dirty).OnClick(a.revert),
			fluidui.Button("Copy Row").ID("copy-row").Variant(fluidui.Outline).BindEnabled(f.enabled).OnClick(a.copyRow),
			fluidui.Button("Import Notes…").ID("import-notes").Variant(fluidui.Outline).BindEnabled(f.enabled).OnClick(a.importNotes),
		).Gap(8).Align(fluidui.AlignCenter).Wrap(),
			// Under the buttons and always there, so the row does not move when it fills in.
			fluidui.Text("").ID("unsaved").BindText(fluidui.Computed(f.dirty, unsavedText)).FontSize(13).Height(fluidui.TextPx(18)),
		).Gap(4).Padding(8, 12).NoShrink(),
	).ID(formPane)
}

func unsavedText(dirty bool) string {
	if dirty {
		return "Unsaved changes"
	}
	return ""
}

func (a *App) statusBar() fluidui.Element {
	small := func(e fluidui.Element) fluidui.Element { return e.FontSize(12).Truncate() }
	return fluidui.FlexRow(
		small(fluidui.Text("").ID(countID).BindText(a.statusText)),
		small(fluidui.Text("").ID("flash").BindText(a.flashText)).Weight(600),
		fluidui.FlexRow().Grow(1),
		fluidui.FlexRow(
			fluidui.NewProgress(0).ID("export-progress").BindNumber(a.exportFraction).Width(fluidui.Px(200)),
			small(fluidui.Text("").BindText(a.exportText)).Width(fluidui.Px(34)),
			fluidui.Button("Cancel").ID(cancelID).Variant(fluidui.Outline).Small().OnClick(a.cancelExport),
		).Gap(8).Align(fluidui.AlignCenter).NoShrink().BindVisible(a.exportOn),
		small(fluidui.Text(a.host.Identity()).ID(identityID)),
		fluidui.Button("Host").ID(hostBtnID).Variant(fluidui.Outline).Small().OnClick(a.showHost),
	).Gap(12).Padding(4, 12).Align(fluidui.AlignCenter).Height(fluidui.TextPx(40)).NoShrink()
}

func (a *App) showHost() { a.hostOpen.Set(true) }

func hostLine(label, value string) fluidui.Element {
	return fluidui.FlexRow(
		fluidui.Text(label).FontSize(13).Muted().Width(fluidui.Px(120)).NoShrink(),
		fluidui.Text(value).ID("host-"+strings.ToLower(strings.ReplaceAll(label, " ", "-"))).FontSize(13).Grow(1).Basis(fluidui.Px(0)),
	).Gap(8)
}

func (a *App) hostDialog() fluidui.Element {
	var lines []fluidui.Element
	for _, r := range a.host.Rows() {
		lines = append(lines, hostLine(r.Label, r.Value))
	}
	for _, n := range a.host.Notes {
		lines = append(lines, fluidui.Text(n).FontSize(12).Muted())
	}
	configDir := a.host.ConfigDir
	return fluidui.Dialog(
		fluidui.FlexColumn(lines...).Gap(6),
		fluidui.FlexRow(
			fluidui.Button("Reveal Config Folder").ID("reveal-config").Variant(fluidui.Outline).Disabled(!a.host.Available()).
				OnClick(func() { a.reveal(configDir) }),
			fluidui.Button("Reveal Last Export").ID("reveal-export").Variant(fluidui.Outline).BindEnabled(a.canReveal).
				OnClick(func() { a.reveal(a.lastExport) }),
			fluidui.Button("Close").ID(hostClose).CloseTarget(hostID),
		).Gap(8),
	).ID(hostID).Title("Host Info").BindOpen(a.hostOpen)
}
