package main

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"gguix/core"
	"gguix/core/host"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	appID    = "wails-fluid"
	appTitle = "GGUIX - Wails FluidUI"

	searchDebounce = 250 * time.Millisecond
	prefsDebounce  = 500 * time.Millisecond
	flashTime      = 2 * time.Second
	restoreRows    = 2000
)

// platform is what the app asks of the operating system through Wails. Tests
// replace it. Calls that wait for an answer are made off the UI thread.
type platform interface {
	SaveFile(name string) (string, error)
	OpenTextFile() (string, error)
	Confirm(message, accept, cancel string, done func(accepted bool))
	ShowError(message string)
	ShowInfo(title, message string)
	SetClipboard(text string) bool
	Notify(title, body string) error
	Reveal(path string) error
	SyncMenu(menuState)
	Quit()
}

// menuState is what the native menu mirrors.
type menuState struct {
	cards, exporting, hasExport bool
	theme                       string
}

// App is the state behind the window. Fields without a comment belong to the UI
// thread; other goroutines reach it through post.
type App struct {
	svc   core.DataService
	store core.PrefsStore
	pager *core.Pager
	plat  platform
	host  host.Info
	bench bool

	ui      *fluidui.UI
	table   *fluidui.VirtualList
	cards   *fluidui.VirtualList
	toasts  *fluidui.Toaster
	qty     *fluidui.NumberInput
	cols    []column
	header  *tableHeader
	refresh atomic.Bool // a refresh is already posted
	painted atomic.Bool // the window has drawn loaded rows

	query     core.Query
	cardsView bool
	theme     string
	count     int // rows the lists show; keeps its value while a new query loads
	total     int // pager.Total(), -1 while unknown
	first     int // visible range last given to the pager
	last      int
	viewH     map[string]float64

	selRow      int   // selected row index, or -1
	selID       int64 // selected item, or 0
	pendingTop  int   // row to scroll to once the total is known, or -1
	reselect    bool  // a query changed: keep the selection only if it is in the first page
	restoring   bool  // the launch lookup of the saved selection is running
	confirming  bool
	item        core.Item // what the form was loaded from
	form        form
	saving      bool
	searchTimer *time.Timer
	flashTimer  *time.Timer

	exporting  bool
	cancelJob  context.CancelFunc
	lastExport string

	// Bound to widgets.
	search, statusChoice, themeChoice, viewChoice, gotoText *fluidui.Property[string]
	catLabel                                                *fluidui.Property[string]
	catOptions                                              *fluidui.Property[[]fluidui.SelectOption]
	statusText, flashText, exportText                       *fluidui.Property[string]
	exportFraction                                          *fluidui.Property[float64]
	exportOn, exportOff, showTable, showCards, noItems      *fluidui.Property[bool]
	hostOpen, canReveal                                     *fluidui.Property[bool]

	prefsMu    sync.Mutex // guards prefs, prefsDirty and prefsTimer
	prefs      core.Prefs
	prefsDirty bool
	prefsTimer *time.Timer
}

func newApp(svc core.DataService, store core.PrefsStore, plat platform, info host.Info, bench bool) *App {
	p, err := store.Load()
	if err != nil {
		p = core.DefaultPrefs()
	}
	p = p.Sanitize()
	if bench {
		p.SelectedID, p.View = 0, core.ViewTable
	}
	a := &App{
		svc: svc, store: store, plat: plat, host: info, bench: bench, prefs: p,
		cols: tableColumns(), query: p.Query(), cardsView: p.View == core.ViewCards, theme: p.Theme,
		total: -1, selRow: -1, pendingTop: -1, viewH: map[string]float64{},

		search: fluidui.NewProperty(p.Search), statusChoice: fluidui.NewProperty(statusKey(p.Status)),
		themeChoice: fluidui.NewProperty(p.Theme), viewChoice: fluidui.NewProperty(p.View),
		gotoText: fluidui.NewProperty(""), catLabel: fluidui.NewProperty(""),
		catOptions: fluidui.NewProperty[[]fluidui.SelectOption](nil),
		statusText: fluidui.NewProperty("Loading…"), flashText: fluidui.NewProperty(""),
		exportText: fluidui.NewProperty("0%"), exportFraction: fluidui.NewProperty(0.0),
		exportOn: fluidui.NewProperty(false), exportOff: fluidui.NewProperty(true),
		showTable: fluidui.NewProperty(p.View != core.ViewCards), showCards: fluidui.NewProperty(p.View == core.ViewCards),
		noItems: fluidui.NewProperty(false), hostOpen: fluidui.NewProperty(false), canReveal: fluidui.NewProperty(false),
	}
	a.header = newTableHeader(a)
	a.form = newForm(a)
	a.form.watch()
	a.syncCategories()
	a.pager = core.NewPager(svc, core.DefaultPagerOptions(), a.pagerChanged)
	return a
}

// post runs f on the UI thread. UI.Post is FluidUI's documented mechanism.
func (a *App) post(f func()) {
	if a.ui != nil {
		a.ui.Post(f)
	}
}

// attach is called once, on the UI thread, when the widgets exist.
func (a *App) attach(ui *fluidui.UI) {
	a.ui = ui
	a.applyTableWidth()
	if rows, ok := ui.Lookup(tableID + "::rows"); ok {
		// VirtualList sizes its rows to the viewport. PresentationBounds is the public
		// way to give that widget another rectangle, so wide rows are not clipped.
		rows.PresentationBounds = func() fluidui.Rect {
			b := rows.Bounds
			b.W = max(b.W, columnsWidth(a.cols))
			return b
		}
	}
	for _, id := range []string{tableID, cardsID} {
		root := a.list(id).Root()
		own := root.OnEvent
		root.OnEvent = func(e fluidui.Event) {
			if e.Type == fluidui.Focus {
				// On focus the list reveals the row it had focused before, so a click after
				// scrolling away would jump back to it.
				a.keepScroll(id, true, func() { own(e) })
				return
			}
			own(e)
		}
	}
	if input, ok := ui.Lookup(quantityID + "::input"); ok {
		own := input.OnEvent
		input.OnEvent = func(e fluidui.Event) {
			own(e)
			switch {
			case e.Type == fluidui.Change:
				a.form.typedQuantity(input.Text)
			case e.Type == fluidui.Blur && !input.Invalid: // the field kept or restored a number
				a.form.setQuantity(int(a.qty.Value().Number))
			}
		}
	}
	a.restoring = a.prefs.SelectedID != 0
	a.plat.SyncMenu(a.menuState())
	a.pager.SetQuery(a.query)
	if a.restoring {
		go a.restoreSelection(a.query, a.prefs.SelectedID)
	}
}

func (a *App) restoreSelection(q core.Query, id int64) {
	row, ok, err := core.FindRow(context.Background(), a.svc, q, id, restoreRows)
	a.post(func() {
		if !a.restoring {
			return // the user got there first
		}
		a.restoring = false
		if err == nil && ok {
			a.goToRow(row)
		} else {
			a.touchPrefs()
		}
	})
}

// --- lists and paging -------------------------------------------------------

func (a *App) activeID() string {
	if a.cardsView {
		return cardsID
	}
	return tableID
}

func (a *App) rowHeight(id string) float64 {
	if id == cardsID {
		return cardRowH
	}
	return tableRowH * a.ui.TextScale()
}

func (a *App) list(id string) *fluidui.VirtualList {
	if id == cardsID {
		return a.cards
	}
	return a.table
}

func (a *App) scrollY(id string) float64 { return a.list(id).Root().ScrollY }

func (a *App) tableScrollX() float64 {
	if a.table == nil {
		return 0
	}
	x := a.table.Root().ScrollX
	if s, err := a.ui.ScrollState(tableID); err == nil {
		x += s.Overscroll.X
	}
	return x
}

func (a *App) tableView() fluidui.Rect {
	b, _ := a.ui.Bounds(tableID)
	return b
}

// pagerChanged runs on the pager's goroutines. Any number of them become one refresh.
func (a *App) pagerChanged() {
	if a.refresh.CompareAndSwap(false, true) {
		a.post(func() {
			a.refresh.Store(false)
			a.pagerRefresh()
		})
	}
}

func (a *App) pagerRefresh() {
	a.total = a.pager.Total()
	if a.total >= 0 {
		if a.count != a.total {
			a.count = a.total
			a.table.SetCount(a.count)
			a.cards.SetCount(a.count)
		}
		a.noItems.Set(a.total == 0)
		if a.reselect && a.pager.RangeLoaded(0, a.pager.Options().PageSize-1) {
			a.reselect = false
			a.keepSelectionFromFirstPage()
		}
		if row := a.pendingTop; row >= 0 {
			a.pendingTop = -1
			a.goToRow(row)
		}
		a.followSelection()
	}
	a.updateVisible()
	a.updateStatus()
}

// keepSelectionFromFirstPage applies the reload rule: the selection survives a new
// query only if its item is on the first page. Unsaved edits are never thrown away.
func (a *App) keepSelectionFromFirstPage() {
	if a.selID == 0 {
		return
	}
	for i := range min(a.total, a.pager.Options().PageSize) {
		if it, ok := a.pager.Row(i); ok && it.ID == a.selID {
			a.markRow(i)
			return
		}
	}
	a.markRow(-1)
	if !a.form.dirty.Get() {
		a.clearSelection()
	}
}

// followSelection fills the form once a selected row's page arrives, and moves the
// highlight with its item when a save changed the order.
func (a *App) followSelection() {
	if a.selRow < 0 {
		return
	}
	it, ok := a.pager.Row(a.selRow)
	if !ok {
		return
	}
	if a.selID == 0 {
		a.selID = it.ID
		a.form.load(it)
		a.touchPrefs()
		return
	}
	if it.ID == a.selID {
		return
	}
	for i := a.first; i <= a.last; i++ {
		if it, ok := a.pager.Row(i); ok && it.ID == a.selID {
			a.markRow(i)
			return
		}
	}
	a.markRow(-1)
}

// markRow moves the highlight in both lists without scrolling either.
func (a *App) markRow(row int) {
	a.selRow = row
	for _, id := range []string{tableID, cardsID} {
		l := a.list(id)
		if l.Selected() == row {
			continue
		}
		a.keepScroll(id, true, func() { l.Select(row) })
	}
}

// keepScroll undoes the scrolling f does. VirtualList reveals a row whenever it is
// focused or selected, which also moves a wide list back to its left edge.
func (a *App) keepScroll(id string, vertical bool, f func()) {
	root := a.list(id).Root()
	x, y := root.ScrollX, root.ScrollY
	f()
	if !vertical {
		y = root.ScrollY
	}
	if root.ScrollX != x || root.ScrollY != y {
		_ = a.ui.ScrollTo(id, x, y)
	}
}

func (a *App) visibleRange() (first, last int) {
	id := a.activeID()
	h := a.rowHeight(id)
	y := a.scrollY(id)
	first = int(math.Floor(y / h))
	last = max(first, int(math.Ceil((y+a.viewH[id])/h))-1)
	if a.count > 0 {
		last = min(last, a.count-1)
		first = min(first, last)
	}
	return
}

// updateVisible tells the pager what is on screen.
func (a *App) updateVisible() {
	first, last := a.visibleRange()
	if first == a.first && last == a.last && a.pager.RangeLoaded(first, last) {
		return
	}
	a.first, a.last = first, last
	a.pager.SetVisible(first, last)
	a.updateStatus()
}

func (a *App) scrollToTop(row int) {
	id := a.activeID()
	_ = a.ui.ScrollTo(id, a.list(id).Root().ScrollX, float64(row)*a.rowHeight(id))
	a.updateVisible()
}

func (a *App) updateStatus() {
	if a.total < 0 {
		return // keep the last line until the new count is known
	}
	s := a.pager.Stats()
	from, to := a.first+1, min(a.last+1, a.total)
	if a.total == 0 {
		from = 0
	}
	a.statusText.Set(fmt.Sprintf("%s items · rows %s-%s · last fetch %d ms · %d pages cached",
		core.FormatCount(a.total), core.FormatCount(from), core.FormatCount(to), s.LastFetch.Milliseconds(), s.CachedPages))
}

// sizeProbe is an empty element laid out over a list. Its Layout call is how the app
// learns the list's height, which VirtualList has no event for.
type sizeProbe struct {
	app *App
	id  string
}

func (p *sizeProbe) Measure(fluidui.ElementConstraints) fluidui.ElementSize {
	return fluidui.ElementSize{}
}
func (p *sizeProbe) Paint(*fluidui.Renderer, fluidui.CustomPaintContext) {}
func (p *sizeProbe) Layout(s fluidui.ElementSize) {
	if p.app.viewH[p.id] == s.Height {
		return
	}
	p.app.viewH[p.id] = s.Height
	if p.app.ui != nil {
		p.app.updateVisible()
	}
}

// --- query --------------------------------------------------------------------

func (a *App) setQuery(q core.Query) {
	a.query = q
	a.total = -1
	a.restoring = false
	a.pendingTop = -1
	a.reselect = true
	for _, id := range []string{tableID, cardsID} {
		_ = a.ui.ScrollTo(id, a.list(id).Root().ScrollX, 0)
	}
	a.first, a.last = a.visibleRange()
	a.pager.SetQuery(q)
	a.touchPrefs()
}

func (a *App) setSort(f core.SortField, desc bool) {
	q := a.query
	q.SortBy, q.Desc = f, desc
	a.setQuery(q)
}

func (a *App) searchTyped(text string) {
	if a.searchTimer != nil {
		a.searchTimer.Stop()
	}
	a.searchTimer = time.AfterFunc(searchDebounce, func() { a.post(func() { a.setSearch(text) }) })
}

func (a *App) setSearch(text string) {
	if a.searchTimer != nil {
		a.searchTimer.Stop()
	}
	a.search.Set(text)
	if text = strings.TrimSpace(text); text == a.query.Search {
		return
	}
	q := a.query
	q.Search = text
	a.setQuery(q)
}

func (a *App) setCategory(c core.Category, on bool) {
	q := a.query
	q.Categories = slices.DeleteFunc(slices.Clone(q.Categories), func(o core.Category) bool { return o == c })
	if on {
		q.Categories = append(q.Categories, c)
		slices.Sort(q.Categories)
	}
	a.setCategories(q)
}

func (a *App) clearCategories() {
	if len(a.query.Categories) == 0 {
		return
	}
	q := a.query
	q.Categories = nil
	a.setCategories(q)
}

func (a *App) setCategories(q core.Query) {
	a.setQuery(q)
	a.syncCategories()
}

const clearCategoriesItem = "clear"

func (a *App) syncCategories() {
	n := len(a.query.Categories)
	label := "Categories"
	if n > 0 {
		label = fmt.Sprintf("Categories (%d)", n)
	}
	a.catLabel.Set(label)
	var opts []fluidui.SelectOption
	for _, c := range core.AllCategories {
		opts = append(opts, fluidui.SelectOption{Value: c.String(), Label: c.String(), Kind: fluidui.MenuCheckbox,
			Checked: slices.Contains(a.query.Categories, c)})
	}
	opts = append(opts, fluidui.SelectOption{Value: "sep", Kind: fluidui.MenuSeparator},
		fluidui.SelectOption{Value: clearCategoriesItem, Label: "Clear", Disabled: n == 0})
	if a.ui == nil {
		a.catOptions.Set(opts)
		return
	}
	// Setting bound options closes an open menu, and this one stays open while several
	// boxes are ticked. Its rows are the same ones every time, so update them in place.
	if menu, ok := a.ui.Lookup(catID); ok && len(menu.Options) == len(opts) {
		copy(menu.Options, opts)
	}
}

const allStatuses = "all"

func statusKey(s *core.Status) string {
	if s == nil {
		return allStatuses
	}
	return s.String()
}

func (a *App) setStatus(key string) {
	q := a.query
	q.Status = nil
	if s, err := core.ParseStatus(key); err == nil && key != allStatuses {
		q.Status = core.StatusPtr(s)
	}
	if statusKey(q.Status) == statusKey(a.query.Status) {
		return
	}
	a.setQuery(q)
}

func (a *App) reload() { a.setQuery(a.query) }

// goToTyped reads the 1-based row number of the toolbar field.
func (a *App) goToTyped() {
	n, err := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(a.gotoText.Get()), ",", ""))
	if err != nil || a.total <= 0 {
		return
	}
	a.guard(func() { a.goToRow(min(max(n, 1), a.total) - 1) })
}

// goToRow makes a row the top one and selects it.
func (a *App) goToRow(row int) {
	if a.total < 0 {
		a.pendingTop = row
		return
	}
	if a.total == 0 {
		return
	}
	row = min(max(row, 0), a.total-1)
	a.scrollToTop(row)
	a.selectRow(row)
}

// --- views --------------------------------------------------------------------

func (a *App) setView(cards bool) {
	if a.cardsView == cards {
		a.viewChoice.Set(viewKey(cards))
		return
	}
	a.cardsView = cards
	a.viewChoice.Set(viewKey(cards))
	a.showTable.Set(!cards)
	a.showCards.Set(cards)
	a.setHidden(tableBox, cards)
	a.setHidden(cardsBox, !cards)
	// The view that was hidden has no size yet, and a scroll offset is clamped to the
	// size, so lay it out before scrolling it.
	_ = a.ui.Layout(a.ui.Viewport)
	a.scrollToTop(max(0, a.selRow))
	a.touchPrefs()
	a.plat.SyncMenu(a.menuState())
}

func (a *App) setHidden(id string, hidden bool) {
	if w, ok := a.ui.Lookup(id); ok {
		w.Hidden = hidden
	}
}

func viewKey(cards bool) string {
	if cards {
		return core.ViewCards
	}
	return core.ViewTable
}

func (a *App) setTheme(theme string) {
	if theme == a.theme || theme == "" {
		return
	}
	a.theme = theme
	a.themeChoice.Set(theme)
	a.touchPrefs()
	a.plat.SyncMenu(a.menuState())
}

func (a *App) menuState() menuState {
	return menuState{cards: a.cardsView, theme: a.theme, exporting: a.exporting, hasExport: a.lastExport != ""}
}

// --- selection ------------------------------------------------------------------

// selectRow selects without asking about unsaved edits; guard is for that.
func (a *App) selectRow(row int) {
	a.restoring, a.reselect = false, false
	a.markRow(row)
	a.selID = 0
	if it, ok := a.pager.Row(row); ok {
		a.selID = it.ID
		a.form.load(it)
	} else {
		a.form.clear() // filled by followSelection when the page arrives
	}
	a.touchPrefs()
}

func (a *App) clearSelection() {
	a.markRow(-1)
	a.selID = 0
	a.form.clear()
	a.touchPrefs()
}

// guard runs next, after asking when that would lose unsaved edits.
func (a *App) guard(next func()) {
	if !a.form.dirty.Get() {
		next()
		return
	}
	if a.confirming {
		return
	}
	a.confirming = true
	a.plat.Confirm("Discard unsaved changes?", "Discard", "Cancel", func(discard bool) {
		a.post(func() {
			a.confirming = false
			if discard {
				a.form.load(a.item)
				next()
			}
		})
	})
}

// pressRow and listKey take selection over from the list: the dirty guard has to come
// first, and the list's own handling would scroll a wide table back to its left edge.
func (a *App) pressRow(row int) bool {
	if row != a.selRow {
		a.guard(func() { a.selectRow(row) })
	}
	return true
}

func (a *App) listKey(row int, key fluidui.Key, mods fluidui.Modifiers) bool {
	if mods.Control || mods.Meta || mods.Alt || a.count == 0 {
		return false
	}
	page := max(1, a.last-a.first)
	to := max(row, 0)
	if a.selRow >= 0 {
		to = a.selRow
	}
	switch key {
	case fluidui.KeyDown:
		if a.selRow >= 0 {
			to++
		}
	case fluidui.KeyUp:
		if a.selRow >= 0 {
			to--
		}
	case fluidui.KeyPageDown:
		to += page
	case fluidui.KeyPageUp:
		to -= page
	case fluidui.KeyHome:
		to = 0
	case fluidui.KeyEnd:
		to = a.count - 1
	default:
		return false
	}
	to = min(max(to, 0), a.count-1)
	if to != a.selRow {
		a.guard(func() {
			a.selectRow(to)
			id := a.activeID()
			a.keepScroll(id, false, func() { a.list(id).Reveal(to) })
			a.updateVisible()
		})
	}
	return true
}

// --- messages and prefs ---------------------------------------------------------

func (a *App) flash(text string) {
	a.flashText.Set(text)
	if a.flashTimer != nil {
		a.flashTimer.Stop()
	}
	a.flashTimer = time.AfterFunc(flashTime, func() {
		a.post(func() {
			if a.flashText.Get() == text {
				a.flashText.Set("")
			}
		})
	})
}

func (a *App) copyRow() {
	if a.item.ID == 0 {
		return
	}
	row := core.ItemCSVRow(a.item)
	go func() {
		ok := a.plat.SetClipboard(row)
		a.post(func() {
			if ok {
				a.flash("Row copied")
			} else {
				a.flash("Could not reach the clipboard")
			}
		})
	}()
}

func (a *App) toast(title, text string) {
	if a.toasts != nil {
		a.toasts.Add(fluidui.ToastOptions{Title: title, Description: text})
	}
}

// touchPrefs records the state now and writes it 500 ms after the last change.
func (a *App) touchPrefs() {
	id := a.selID
	if a.restoring || (id == 0 && a.selRow >= 0) {
		id = a.prefs.SelectedID // not known yet
	}
	a.prefsMu.Lock()
	defer a.prefsMu.Unlock()
	p := a.prefs
	p.Theme, p.View, p.SelectedID = a.theme, viewKey(a.cardsView), id
	p.SetQuery(a.query)
	a.setPrefsLocked(p)
}

func (a *App) windowResized(w, h int) {
	a.prefsMu.Lock()
	defer a.prefsMu.Unlock()
	if w < 200 || h < 200 || (a.prefs.WindowWidth == w && a.prefs.WindowHeight == h) {
		return
	}
	p := a.prefs
	p.WindowWidth, p.WindowHeight = w, h
	a.setPrefsLocked(p)
}

func (a *App) setPrefsLocked(p core.Prefs) {
	a.prefs, a.prefsDirty = p, true
	if a.prefsTimer != nil {
		a.prefsTimer.Stop()
	}
	a.prefsTimer = time.AfterFunc(prefsDebounce, a.savePrefs)
}

// savePrefs writes pending preferences. It runs from the timer and on quit.
func (a *App) savePrefs() {
	a.prefsMu.Lock()
	defer a.prefsMu.Unlock()
	if !a.prefsDirty {
		return
	}
	a.prefsDirty = false
	if err := a.store.Save(a.prefs); err != nil {
		fmt.Println("prefs:", err)
	}
}

// close stops background work when the application quits.
func (a *App) close() {
	if a.cancelJob != nil {
		a.cancelJob()
	}
	a.savePrefs()
	a.pager.Close()
}
