package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gguix/core"
	"gguix/core/host"
	"gguix/core/memory"
	"gguix/core/prefs"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// The tests drive the real element tree without a window: the exported fluidui.UI
// lays it out, takes pointer, key and text input, and flushes posted work.

func TestMain(m *testing.M) {
	code := m.Run()
	results.Lock()
	fmt.Printf("GGUIX_TESTS passed=%d failed=%d not_feasible=0\n", results.passed, results.failed)
	os.Exit(code)
}

var results struct {
	sync.Mutex
	passed, failed int
}

type fakePlatform struct {
	mu        sync.Mutex
	confirms  []string
	answer    func(bool)
	menu      menuState
	clipboard string
	notified  string
	openPath  string
	errors    []string
}

func (p *fakePlatform) lock() func()                    { p.mu.Lock(); return p.mu.Unlock }
func (p *fakePlatform) SaveFile(string) (string, error) { return "", nil }
func (p *fakePlatform) OpenTextFile() (string, error)   { return p.openPath, nil }
func (p *fakePlatform) Confirm(message, accept, cancel string, done func(bool)) {
	defer p.lock()()
	p.confirms, p.answer = append(p.confirms, message+"|"+accept+"|"+cancel), done
}
func (p *fakePlatform) ShowError(m string)         { defer p.lock()(); p.errors = append(p.errors, m) }
func (p *fakePlatform) ShowInfo(string, string)    {}
func (p *fakePlatform) SetClipboard(s string) bool { defer p.lock()(); p.clipboard = s; return true }
func (p *fakePlatform) Notify(t, b string) error {
	defer p.lock()()
	p.notified = t + "|" + b
	return nil
}
func (p *fakePlatform) Reveal(string) error  { return nil }
func (p *fakePlatform) SyncMenu(s menuState) { defer p.lock()(); p.menu = s }
func (p *fakePlatform) Quit()                {}

type countingService struct {
	core.DataService
	updates atomic.Int32
}

func (s *countingService) Update(ctx context.Context, it core.Item) (core.Item, error) {
	s.updates.Add(1)
	return s.DataService.Update(ctx, it)
}

type rig struct {
	*testing.T
	a    *App
	view *window.View
	svc  *countingService
	plat *fakePlatform
	dir  string
}

func newRig(t *testing.T, opts memory.Options) *rig {
	t.Helper()
	t.Cleanup(func() {
		results.Lock()
		defer results.Unlock()
		if !strings.HasPrefix(t.Name(), "TestT") {
			return // extra checks are not one of the twelve scenarios
		}
		if t.Failed() {
			results.failed++
		} else {
			results.passed++
		}
	})
	dir := t.TempDir()
	t.Setenv("GGUIX_PREFS_DIR", dir)
	svc := &countingService{DataService: memory.New(opts)}
	store := prefs.NewFileStore(appID)
	plat := &fakePlatform{}
	a := newApp(svc, store, plat, host.Current(appID), false)
	ui := fluidui.NewUI()
	family, _ := skins.Lookup(skins.Borealis)
	ui.SetSkin(family.Skin)
	// The window's renderer measures text. A test has none, so glyphs get a fixed width.
	ui.MeasureWidget = func(w *fluidui.Widget) (float64, float64) {
		if w.Text == "" {
			return 0, 20
		}
		return float64(len([]rune(w.Text)))*7 + 20, 32
	}
	root := a.content().Width(fluidui.Percent(100)).Height(fluidui.Percent(100))
	if err := ui.AddTree(root); err != nil {
		t.Fatal(err)
	}
	r := &rig{T: t, a: a, svc: svc, plat: plat, dir: dir, view: &window.View{UI: ui, Theme: family.Light}}
	followTheme(a, func() bool { return false }, r.view)
	a.attach(ui)
	t.Cleanup(a.close)
	r.settle()
	r.until("the first page", func() bool { return a.total >= 0 && a.pager.RangeLoaded(a.first, a.last) })
	return r
}

func rows1000() memory.Options { return memory.Options{Rows: 1000, Latency: 0} }

// settle is what the window does each update: posted work, the hook, layout.
func (r *rig) settle() {
	r.Helper()
	for range 3 {
		r.a.ui.Flush()
		r.view.Update()
		if err := r.a.ui.Layout(fluidui.Rect{W: 1280, H: 800}); err != nil {
			r.Fatal(err)
		}
	}
}

func (r *rig) until(what string, ok func() bool) {
	r.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(2 * time.Millisecond) {
		r.settle()
		if ok() {
			return
		}
	}
	r.Fatalf("timed out waiting for %s", what)
}

func (r *rig) click(x, y float64) {
	r.a.ui.PointerMove(x, y)
	r.a.ui.PointerDown(x, y)
	r.a.ui.PointerUp(x, y)
	r.settle()
}

func (r *rig) bounds(id string) fluidui.Rect {
	r.Helper()
	b, ok := r.a.ui.Bounds(id)
	if !ok || b.W <= 0 || b.H <= 0 {
		r.Fatalf("%s is not laid out: %+v", id, b)
	}
	return b
}

func (r *rig) press(id string) {
	r.Helper()
	b := r.bounds(id)
	r.click(b.X+b.W/2, b.Y+b.H/2)
}

// row clicks a row of the active list.
func (r *rig) row(i int) {
	r.Helper()
	id := r.a.activeID()
	b, h := r.bounds(id), r.a.rowHeight(id)
	r.click(b.X+120, b.Y+(float64(i)+0.5)*h-r.a.scrollY(id))
}

func (r *rig) typeInto(id, text string) {
	r.Helper()
	r.press(id)
	if err := r.a.ui.KeyDownWithModifiers(fluidui.KeyA, fluidui.Modifiers{Control: true, Meta: true}); err != nil {
		r.Fatal(err)
	}
	r.a.ui.TextInput(text)
	r.settle()
}

func (r *rig) cell(row int, title string) string {
	r.Helper()
	it, ok := r.a.pager.Row(row)
	if !ok {
		return "…"
	}
	for _, c := range r.a.cols {
		if c.title == title {
			return c.text(it)
		}
	}
	r.Fatal("no column " + title)
	return ""
}

func (r *rig) first(q core.Query) core.Item {
	r.Helper()
	p, err := r.svc.Page(context.Background(), core.PageRequest{Query: q, Limit: 1})
	if err != nil || len(p.Items) == 0 {
		r.Fatal("no first row", err)
	}
	return p.Items[0]
}

func (r *rig) equal(what string, got, want any) {
	r.Helper()
	if got != want {
		r.Errorf("%s = %v, want %v", what, got, want)
	}
}

func (r *rig) text(id string) string {
	r.Helper()
	w, ok := r.a.ui.Lookup(id)
	if !ok {
		r.Fatal("no widget " + id)
	}
	return w.Text
}

func TestT01Loads(t *testing.T) {
	r := newRig(t, rows1000())
	r.equal("first visible row", r.a.first, 0)
	for i := range 3 {
		r.equal("ID", r.cell(i, "ID"), strconv.Itoa(i+1))
		r.equal("SKU", r.cell(i, "SKU"), core.SKUFor(int64(i+1)))
	}
	if r.a.last < 20 {
		t.Errorf("last visible row = %d", r.a.last)
	}
}

func TestT02Sort(t *testing.T) {
	r := newRig(t, rows1000())
	b := r.bounds(headerID)
	r.click(b.X+80+110+130, b.Y+b.H/2)
	want := r.first(core.Query{SortBy: core.SortName})
	r.until("the sorted page", func() bool { return r.a.total == 1000 && r.cell(0, "Name") == want.Name })
	r.equal("header", headerLabel(r.a.cols[2], r.a.query), "Name ▲")
	r.click(b.X+80+110+130, b.Y+b.H/2)
	last := r.first(core.Query{SortBy: core.SortName, Desc: true})
	r.until("the reversed page", func() bool { return r.a.total == 1000 && r.cell(0, "Name") == last.Name })
	r.equal("header", headerLabel(r.a.cols[2], r.a.query), "Name ▼")
}

func TestT03Search(t *testing.T) {
	r := newRig(t, rows1000())
	p, err := r.svc.Page(context.Background(), core.PageRequest{Query: core.Query{Search: "steel"}, Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	r.typeInto(searchID, "steel")
	want := core.FormatCount(p.Total) + " items"
	r.until("the count", func() bool { return strings.HasPrefix(r.text(countID), want) })
}

func TestT04Selection(t *testing.T) {
	r := newRig(t, rows1000())
	r.row(2)
	it, _ := r.a.pager.Row(2)
	f := &r.a.form
	r.equal("form", f.values(), valuesOf(it))
	r.equal("id", f.id.Get(), "3")
	r.equal("sku", f.sku.Get(), it.SKU)
	r.equal("updated", f.updated.Get(), core.FormatUpdated(it.UpdatedAt))
	w, _ := r.a.ui.Lookup(nameID)
	r.equal("name field", w.Text, it.Name)
	r.equal("quantity field", int(r.a.qty.Value().Number), int(it.Quantity))
	r.equal("dirty", f.dirty.Get(), false)
}

func TestT05Validation(t *testing.T) {
	r := newRig(t, rows1000())
	r.row(0)
	r.typeInto(nameID, "ab")
	r.equal("dirty", r.a.form.dirty.Get(), true)
	r.press(saveID)
	r.equal("message", r.text("error-name"), "Name must be 3 to 80 characters.")
	r.bounds("error-name")
	r.equal("updates", r.svc.updates.Load(), int32(0))
	r.equal("still dirty", r.a.form.dirty.Get(), true)
}

func TestT06Save(t *testing.T) {
	r := newRig(t, rows1000())
	r.row(0)
	r.typeInto(nameID, "Renamed Lantern")
	r.press(saveID)
	r.until("the table row", func() bool { return r.cell(0, "Name") == "Renamed Lantern" })
	r.equal("updates", r.svc.updates.Load(), int32(1))
	r.equal("dirty", r.a.form.dirty.Get(), false)
	r.equal("selected row", r.a.selRow, 0)
}

func TestT07ThemePrefs(t *testing.T) {
	r := newRig(t, rows1000())
	r.press(themeID)
	r.until("the menu", func() bool { return r.a.ui.Focused() != "" })
	for range 4 {
		r.a.ui.KeyDown(fluidui.KeyDown, false)
	}
	r.a.ui.KeyDown(fluidui.KeyEnter, false)
	r.settle()
	r.equal("theme", r.a.theme, core.ThemeDark)
	r.equal("dark palette", r.view.Theme.Dark, true)
	r.until("the saved prefs", func() bool {
		found := false
		_ = filepath.WalkDir(r.dir, func(p string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				data, _ := os.ReadFile(p)
				found = found || strings.Contains(strings.ReplaceAll(string(data), " ", ""), `"theme":"dark"`)
			}
			return nil
		})
		return found
	})
	defer r.plat.lock()()
	r.equal("menu", r.plat.menu.theme, core.ThemeDark)
}

func TestT08ExportCancel(t *testing.T) {
	r := newRig(t, memory.Options{Rows: 1000, Latency: 0, ExportRowsPerSec: 200})
	path := filepath.Join(r.dir, "out.csv")
	r.a.startExport(path, nil)
	r.until("progress", func() bool { return r.a.exportFraction.Get() > 0 })
	w, _ := r.a.ui.Lookup(exportID)
	r.equal("export disabled", w.Disabled, true)
	r.press(cancelID)
	r.until("the export to stop", func() bool { return !r.a.exporting })
	r.equal("flash", r.a.flashText.Get(), "Export cancelled")
	r.equal("export disabled", w.Disabled, false)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the partial file is still there: %v", err)
	}
}

func TestT09DirtyGuard(t *testing.T) {
	r := newRig(t, rows1000())
	r.row(0)
	r.typeInto(nameID, "Edited name")
	r.row(3)
	r.equal("dialogs", strings.Join(r.plat.confirms, ","), "Discard unsaved changes?|Discard|Cancel")
	r.plat.answer(false)
	r.settle()
	r.equal("selection after Cancel", r.a.selID, int64(1))
	r.equal("list selection after Cancel", r.a.table.Selected(), 0)
	r.equal("edit after Cancel", r.a.form.name.Get(), "Edited name")
	r.row(3)
	r.plat.answer(true)
	r.settle()
	r.equal("selection after Discard", r.a.selID, int64(4))
	r.equal("dirty after Discard", r.a.form.dirty.Get(), false)
}

func TestT10CustomCells(t *testing.T) {
	r := newRig(t, rows1000())
	it, _ := r.a.pager.Row(0)
	for _, dark := range []bool{false, true} {
		p := core.Colors(dark)
		bar := stockBarFor(it.Quantity, dark)
		r.equal("fraction", bar.fraction, core.StockFraction(it.Quantity))
		r.equal("fill", bar.fill, nrgba(p.StockFillFor(it.Quantity)))
		r.equal("track", bar.track, nrgba(p.StockTrack))
		b := statusBadgeFor(it.Status, dark)
		r.equal("badge text", b.text, it.Status.String())
		r.equal("badge background", b.bg, nrgba(p.Badge(it.Status).Background))
		r.equal("badge ink", b.fg, nrgba(p.Badge(it.Status).Text))
		s := starsFor(it.Rating, dark)
		full, half, empty := core.Stars(it.Rating)
		r.equal("stars", [3]int{s.full, s.half, s.empty}, [3]int{full, half, empty})
		r.equal("rating", s.text, core.FormatRating(it.Rating))
	}
}

func TestT11Cards(t *testing.T) {
	r := newRig(t, rows1000())
	b := r.bounds(viewID)
	r.click(b.X+b.W*0.75, b.Y+b.H/2)
	r.until("the cards", func() bool { return r.a.cardsView && r.a.pager.RangeLoaded(r.a.first, r.a.last) })
	r.equal("first card", r.a.first, 0)
	it, _ := r.a.pager.Row(0)
	m := cardFor(it, false)
	r.equal("name", m.name, it.Name)
	r.equal("price", m.price, core.FormatPrice(it.PriceCents))
	r.equal("status", m.status.text, it.Status.String())
	r.row(1)
	r.equal("selection", r.a.selID, int64(2))
	r.equal("form", r.a.form.id.Get(), "2")
}

func TestT12Host(t *testing.T) {
	r := newRig(t, rows1000())
	r.press(hostBtnID)
	r.until("the dialog", func() bool { b, ok := r.a.ui.Bounds("host-source"); return ok && b.H > 0 })
	want := host.Current(appID)
	r.equal("source", r.text("host-source"), string(want.Source))
	r.equal("username", r.text("host-username"), want.Username)
	r.equal("status bar", r.text(identityID), want.Username+"@"+want.Hostname)
}

// Extra checks beyond the twelve scenarios.

func TestXSortAndGoTo(t *testing.T) {
	r := newRig(t, rows1000())
	r.typeInto(gotoID, "500")
	r.press(goID)
	r.until("row 500", func() bool { return r.a.selID == 500 })
	r.equal("top row", r.a.first, 499)
	r.a.setView(true)
	r.settle()
	r.equal("top card", r.a.first, 499)
}

func TestXKeysAndQuantity(t *testing.T) {
	r := newRig(t, rows1000())
	r.row(0)
	r.a.ui.KeyDown(fluidui.KeyDown, false)
	r.settle()
	r.equal("Down", r.a.selID, int64(2))
	r.typeInto(quantityID+"::input", "7")
	r.equal("dirty while typing a quantity", r.a.form.dirty.Get(), true)
	r.equal("quantity", r.a.form.quantity, 7)
	r.typeInto(quantityID+"::input", "abc")
	r.equal("dirty with text that is no number", r.a.form.dirty.Get(), true)
	r.press(saveID)
	r.bounds("error-quantity")
	r.equal("updates", r.svc.updates.Load(), int32(0))
	r.press(tableID) // leaves the field; the guard asks
	r.equal("dialogs", len(r.plat.confirms), 1)
}

func TestXImportAndRestore(t *testing.T) {
	r := newRig(t, rows1000())
	r.row(4)
	r.plat.openPath = filepath.Join(r.dir, "n.txt")
	if err := os.WriteFile(r.plat.openPath, []byte(strings.Repeat("é", 600)), 0o600); err != nil {
		t.Fatal(err)
	}
	r.a.importNotes()
	r.until("the notes", func() bool { return len([]rune(r.a.form.notes.Get())) == 500 })
	r.equal("dirty", r.a.form.dirty.Get(), true)
	if err := os.WriteFile(r.plat.openPath, make([]byte, 65<<10), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := readNotes(r.plat.openPath)
	r.equal("error", fmt.Sprint(err), "File is too large.")

	r.a.savePrefs()
	b := newApp(r.svc, r.a.store, r.plat, r.a.host, false)
	r.equal("saved selection", b.prefs.SelectedID, int64(5))
	b.close()
}

// A click must leave the list where the user scrolled it, in both directions.
func TestXClickKeepsScroll(t *testing.T) {
	r := newRig(t, rows1000())
	r.row(2)
	r.press(searchID)
	if err := r.a.ui.ScrollTo(tableID, 200, 100*r.a.rowHeight(tableID)); err != nil {
		t.Fatal(err)
	}
	r.settle()
	r.until("the rows", func() bool { return r.a.pager.RangeLoaded(r.a.first, r.a.last) })
	r.row(105)
	r.equal("selection", r.a.selID, int64(106))
	r.equal("top row", r.a.first, 100)
	r.equal("left edge", r.a.table.Root().ScrollX, 200.0)
	r.a.ui.KeyDown(fluidui.KeyDown, false)
	r.settle()
	r.equal("Down", r.a.selID, int64(107))
	r.equal("left edge after Down", r.a.table.Root().ScrollX, 200.0)
}

func TestXCategories(t *testing.T) {
	r := newRig(t, rows1000())
	r.press(catID)
	b := r.bounds(catID)
	x, top := b.X+40, b.Y+b.H+9 // the menu's rows are not widgets: 32 px each, 9 px below
	for i := range 2 {
		r.click(x, top+32*float64(i)+16)
	}
	r.equal("categories", len(r.a.query.Categories), 2)
	r.equal("label", r.text(catID), "Categories (2)")
	r.click(x, top+32*8+9+16)
	r.equal("categories after Clear", len(r.a.query.Categories), 0)
	r.equal("label after Clear", r.text(catID), "Categories")
}
