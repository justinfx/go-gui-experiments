package main

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"gguix/core"
	"gguix/core/host"

	. "go.hasen.dev/shirei"
	. "go.hasen.dev/shirei/widgets"
)

const appID = "shirei"
const appTitle = "GGUIX - Shirei"

const (
	tableRowH  = 28
	cardH      = 96
	cardGap    = 8
	cardSlotH  = cardH + cardGap
	tableListK = "body" // Table's internal VirtualList key (widgets/table.go)
)

// sortable table columns, in column order; "" means not sortable.
var columnFields = []core.SortField{
	core.SortID, core.SortSKU, core.SortName, core.SortCategory, core.SortPrice,
	core.SortQuantity, "", core.SortStatus, core.SortRating, core.SortUpdated, core.SortFeatured,
}

// App is the whole application state: plain Go data, mutated on the UI thread.
type App struct {
	svc   core.DataService
	store core.PrefsStore
	prefs core.Prefs
	pager *core.Pager
	query core.Query
	host  host.Info
	bench bool

	// toolbar
	search        string
	searchSeen    string
	searchChanged time.Time
	searchID      ContainerId
	goRowText     string
	catChecks     [8]bool
	catOpen       bool
	tableSort     TableSortState

	// views
	rowIdx       []int
	tableScroll  float32
	cardsScroll  float32
	cardsKey     *int
	viewportRows int
	visFirst     int
	visLast      int
	pendingTop   int
	pendingFr    int

	// selection
	selectedID       int64
	selectedRow      int
	pendingSelectRow int // row to select once loaded (-1 none)
	selCheck         bool
	form             formState

	// dialogs
	confirm      *confirmDialog
	showAbout    bool
	showHost     bool
	errorText    string
	importOpen   bool
	importPath   string
	exportOpen   bool
	exportDir    string
	exportName   string
	pendingFocus ContainerId

	// export job
	exporting   bool
	exportDone  int
	exportTotal int
	exportStop  context.CancelFunc
	lastExport  string

	transient      string
	transientUntil time.Time

	prefsAt    time.Time
	prefsDirty bool
	themeDark  bool
	frames     int
	benchStart func()
	updates    int // DataService.Update calls (tests)
	lastWinW   int
	lastWinH   int
	split      float32
	hscroll    float32
	setH       float32 // pending horizontal scroll request (-1 none)
}

type confirmDialog struct {
	text    string
	discard func()
}

func newApp(svc core.DataService, store core.PrefsStore, hi host.Info) *App {
	a := &App{svc: svc, store: store, host: hi, cardsKey: new(int), pendingTop: -1, setH: -1, pendingSelectRow: -1, selectedRow: -1,
		viewportRows: 20, exportName: "gguix-export.csv"}
	a.bench = core.BenchEnabled()
	p, err := store.Load()
	if err != nil {
		p = core.DefaultPrefs()
	}
	a.prefs = p
	a.search = p.Search
	a.searchSeen = p.Search
	for _, c := range p.Categories {
		if int(c) < len(a.catChecks) {
			a.catChecks[c] = true
		}
	}
	if a.prefs.View != core.ViewCards {
		a.prefs.View = core.ViewTable
	}
	a.tableSort = TableSortState{Column: 0}
	for i, f := range columnFields {
		if f == a.prefs.SortBy {
			a.tableSort = TableSortState{Column: i, Desc: a.prefs.SortDesc}
		}
	}
	a.pager = core.NewPager(svc, core.DefaultPagerOptions(), func() { Post(func() {}) })
	a.applyQuery()
	if !a.bench && p.SelectedID > 0 {
		q, id := a.query, p.SelectedID
		go func() {
			row, ok, err := core.FindRow(context.Background(), svc, q, id, 2000)
			Post(func() {
				if err == nil && ok {
					a.scrollToIndex(row)
					a.pendingSelectRow = row
				}
			})
		}()
	}
	return a
}

func (a *App) buildQuery() core.Query {
	q := core.Query{Search: strings.TrimSpace(a.search), SortBy: a.prefs.SortBy, Desc: a.prefs.SortDesc, Status: a.prefs.Status}
	for i, on := range a.catChecks {
		if on {
			q.Categories = append(q.Categories, core.Category(i))
		}
	}
	return q
}

// applyQuery pushes the current filters/sort to the pager, resets both views
// to the top and schedules the selection check against the first page.
func (a *App) applyQuery() {
	a.query = a.buildQuery()
	a.prefs.Search = a.search
	a.prefs.Categories = a.query.Categories
	a.pager.SetQuery(a.query)
	a.scrollToIndex(0)
	a.selCheck = a.selectedID != 0
	a.markPrefs()
}

func (a *App) reload() {
	a.pager.SetQuery(a.query)
	a.scrollToIndex(0)
}

func (a *App) markPrefs() {
	a.prefsDirty = true
	a.prefsAt = time.Now()
	wakeAfter(510 * time.Millisecond)
}

func (a *App) savePrefsNow() {
	a.prefsDirty = false
	p := a.prefs
	p.SelectedID = a.selectedID
	store := a.store
	runAsync(func() { _ = store.Save(p) })
}

func wakeAfter(d time.Duration) {
	go func() {
		time.Sleep(d)
		Post(func() {})
	}()
}

func (a *App) total() int { return a.pager.Total() }

func (a *App) cardsView() bool { return a.prefs.View == core.ViewCards }

// scrollToIndex makes row the top visible row of the current view.
func (a *App) scrollToIndex(row int) {
	if row < 0 {
		row = 0
	}
	a.pendingTop = row
	a.pendingFr = 0
	if a.cardsView() {
		VirtualListView_ScrollTo(a.cardsKey, float32(row)*cardSlotH)
	} else {
		VirtualListView_ScrollTo(tableListK, float32(row)*tableRowH)
	}
	a.setVisible(row)
}

func (a *App) setVisible(first int) {
	n := a.viewportRows
	if n < 1 {
		n = 1
	}
	last := first + n - 1
	if t := a.total(); t >= 0 && last > t-1 {
		last = t - 1
		if first > last && t > 0 {
			first = max(0, t-n)
		}
	}
	if last < first {
		last = first
	}
	a.visFirst, a.visLast = first, last
	a.pager.SetVisible(first, last)
}

// afterList updates the visible range from the list's settled scroll offset.
func (a *App) afterList(offset float32, slot float32, viewportH float32) {
	if viewportH > 0 {
		a.viewportRows = int(viewportH/slot) + 1
	}
	first := int(offset/slot + 0.01)
	if a.pendingTop >= 0 {
		if first == a.pendingTop || a.pendingFr > 3 {
			a.pendingTop = -1
		} else {
			a.pendingFr++
			first = a.pendingTop
		}
	}
	a.setVisible(first)
}

func (a *App) visibleLoaded() bool {
	t := a.total()
	if t < 0 {
		return false
	}
	if t == 0 {
		return true
	}
	return a.pager.RangeLoaded(a.visFirst, min(a.visLast, t-1))
}

func (a *App) setView(view string) {
	if a.prefs.View == view {
		return
	}
	a.prefs.View = view
	a.markPrefs()
	// The Table restores *ScrollOffset when it remounts, so set it to the
	// target row before the table is built again (else it restores row 0).
	top := max(a.selectedRow, 0)
	a.tableScroll = float32(top) * tableRowH
	a.cardsScroll = float32(top) * cardSlotH
	if a.selectedRow >= 0 {
		a.scrollToIndex(a.selectedRow)
	} else {
		a.scrollToIndex(0)
	}
}

func (a *App) setTheme(t string) {
	a.prefs.Theme = t
	a.markPrefs()
	a.applyTheme()
}

func (a *App) applyTheme() {
	dark := a.prefs.Theme == core.ThemeDark || (a.prefs.Theme == core.ThemeSystem && osDark())
	a.themeDark = dark
	SetDarkMode(dark)
}

func (a *App) palette() core.Palette { return core.Colors(a.themeDark) }

// guarded runs fn now, or after the user confirms discarding unsaved edits.
func (a *App) guarded(fn func()) {
	if a.form.dirty() {
		a.confirm = &confirmDialog{text: "Discard unsaved changes?", discard: fn}
		return
	}
	fn()
}

// requestSelectRow selects result row (with the dirty guard).
func (a *App) requestSelectRow(row int) {
	if row == a.selectedRow && a.form.has {
		return
	}
	a.guarded(func() { a.selectRowNow(row) })
}

func (a *App) selectRowNow(row int) {
	it, ok := a.pager.Row(row)
	if !ok {
		a.pendingSelectRow = row
		a.selectedRow = row
		return
	}
	a.pendingSelectRow = -1
	a.selectedRow = row
	a.selectedID = it.ID
	a.form.load(it)
	a.markPrefs()
}

func (a *App) clearSelection() {
	a.selectedID = 0
	a.selectedRow = -1
	a.form = formState{}
	a.markPrefs()
}

func (a *App) goToIndex(row int, sel bool) {
	t := a.total()
	if t <= 0 {
		return
	}
	row = max(0, min(row, t-1))
	a.scrollToIndex(row)
	if sel {
		a.requestSelectRow(row)
	}
}

func (a *App) goToText() {
	n, err := strconv.Atoi(strings.TrimSpace(a.goRowText))
	if err != nil {
		return
	}
	a.goToIndex(n-1, true)
}

func (a *App) moveSelection(d int) {
	t := a.total()
	if t <= 0 {
		return
	}
	row := a.selectedRow + d
	if a.selectedRow < 0 {
		row = a.visFirst
	}
	row = max(0, min(row, t-1))
	a.requestSelectRow(row)
	if row < a.visFirst {
		a.scrollToIndex(row)
	} else if row > a.visLast-1 {
		a.scrollToIndex(max(0, row-a.viewportRows+2))
	}
}

func (a *App) flash(msg string) {
	a.transient = msg
	a.transientUntil = time.Now().Add(2 * time.Second)
	wakeAfter(2010 * time.Millisecond)
}

// tick runs once per frame before the view: debounces, async results,
// selection bookkeeping.
func (a *App) tick() {
	a.frames++
	now := time.Now()
	a.applyTheme()
	if a.search != a.searchSeen {
		a.searchSeen = a.search
		a.searchChanged = now
		wakeAfter(260 * time.Millisecond)
	}
	if strings.TrimSpace(a.search) != a.query.Search && now.Sub(a.searchChanged) >= 250*time.Millisecond {
		a.applyQuery()
	}
	if a.prefsDirty && now.Sub(a.prefsAt) >= 500*time.Millisecond {
		a.savePrefsNow()
	}
	if a.pendingSelectRow >= 0 {
		if it, ok := a.pager.Row(a.pendingSelectRow); ok {
			a.pendingSelectRow = -1
			a.selectedID = it.ID
			a.form.load(it)
		}
	}
	if a.selCheck && a.total() >= 0 {
		t := a.total()
		last := min(199, t-1)
		if t == 0 || a.pager.RangeLoaded(0, last) {
			a.selCheck = false
			found := -1
			for i := 0; i <= last; i++ {
				if it, ok := a.pager.Row(i); ok && it.ID == a.selectedID {
					found = i
					break
				}
			}
			if found >= 0 {
				a.selectedRow = found
			} else {
				a.selectedID = 0
				a.selectedRow = -1
				a.form = formState{}
			}
		}
	}
	if a.transient != "" && now.After(a.transientUntil) {
		a.transient = ""
	}
}

// --- export ---

func (a *App) startExport(path string, done func(rows int, err error)) {
	if a.exporting {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.exporting = true
	a.exportDone, a.exportTotal = 0, max(0, a.total())
	a.exportStop = cancel
	q := a.query
	svc := a.svc
	progress := func(d, t int) {
		Post(func() { a.exportDone, a.exportTotal = d, t })
	}
	go func() {
		n, err := runExport(ctx, svc, q, path, progress)
		cancelled := errors.Is(err, context.Canceled) || ctx.Err() != nil
		cancel()
		Post(func() {
			a.exporting = false
			a.exportStop = nil
			switch {
			case cancelled:
				a.flash("Export cancelled")
			case err != nil:
				if !a.bench {
					a.errorText = err.Error()
				}
			default:
				if path != "" {
					a.lastExport = path
				}
				notifyExport(n)
			}
			if done != nil {
				if cancelled && err == nil {
					err = context.Canceled
				}
				done(n, err)
			}
		})
	}()
}

func (a *App) cancelExport() {
	if a.exportStop != nil {
		a.exportStop()
	}
}

func notifyExport(n int) {
	Toast(NoIcon, "Export complete", core.FormatCount(n)+" rows written")
}
