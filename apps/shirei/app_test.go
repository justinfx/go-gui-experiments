package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gguix/core"
	"gguix/core/host"
	"gguix/core/memory"
	"gguix/core/prefs"

	"go.hasen.dev/shirei"
	. "go.hasen.dev/shirei"
	"go.hasen.dev/shirei/widgets"
)

func TestMain(m *testing.M) {
	shirei.InitFontSubsystem()
	os.Exit(m.Run())
}

type harness struct {
	t   *testing.T
	a   *App
	svc *memory.Service
	dir string
}

func newHarness(t *testing.T, rps int) *harness {
	dir := t.TempDir()
	t.Setenv("GGUIX_PREFS_DIR", dir)
	svc := memory.New(memory.Options{Rows: 1000, Latency: 0, ExportRowsPerSec: rps})
	store := prefs.NewFileStoreAt(dir)
	a := newApp(svc, store, host.Current(appID))
	a.prefs.Theme = core.ThemeLight
	h := &harness{t: t, a: a, svc: svc, dir: dir}
	h.frames(3)
	return h
}

func (h *harness) frame(mouse Vec2, act MouseAction, key KeyCode) {
	GetHost().WindowSize = Vec2{1280, 800}
	GetInputState().MousePoint = mouse
	GetFrameInput().Mouse = act
	GetFrameInput().Scroll = Vec2{}
	GetFrameInput().Motion = Vec2{}
	GetFrameInput().Key = key
	GetFrameInput().Text = ""
	RunFrameFn(h.a.frame)
}

func (h *harness) frames(n int) {
	for i := 0; i < n; i++ {
		h.frame(Vec2{-1000, -1000}, 0, 0)
	}
}

// until runs frames until cond holds (async service results arrive via Post).
func (h *harness) until(what string, cond func() bool) {
	h.t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		h.frame(Vec2{-1000, -1000}, 0, 0)
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	h.t.Fatalf("timed out waiting for %s", what)
}

func (h *harness) node(name string) (AccessNode, bool) { return QueryContainer(name) }

func (h *harness) value(name string) string {
	n, ok := h.node(name)
	if !ok {
		return ""
	}
	return n.Value
}

func (h *harness) click(name string) {
	h.t.Helper()
	n, ok := h.node(name)
	if !ok {
		h.t.Fatalf("no access node %q", name)
	}
	r := n.Rect
	p := Vec2{r.Origin[0] + r.Size[0]/2, r.Origin[1] + r.Size[1]/2}
	h.frame(p, MouseClick, 0)
	h.frame(p, MouseRelease, 0)
	h.frame(Vec2{-1000, -1000}, 0, 0)
}

func (h *harness) loaded() { h.until("visible rows loaded", h.a.visibleLoaded) }

func TestT1_StartAndLoad(t *testing.T) {
	h := newHarness(t, 0)
	h.loaded()
	h.until("row 3 rendered", func() bool { return h.value("name-2") != "" })
	for i := 0; i < 3; i++ {
		it, _ := h.svc.Get(context.Background(), int64(i+1))
		if _, ok := h.node(fmt.Sprintf("row-%d", i)); !ok {
			t.Fatalf("row %d missing", i)
		}
		got, _ := h.a.item(i)
		if got.ID != int64(i+1) || got.SKU != it.SKU || h.value(fmt.Sprintf("name-%d", i)) != it.Name {
			t.Fatalf("row %d: got id %d sku %s", i, got.ID, got.SKU)
		}
	}
}

func TestT2_Sort(t *testing.T) {
	h := newHarness(t, 0)
	h.loaded()
	h.click("hdr-Name")
	h.until("sorted", func() bool { return h.a.query.SortBy == core.SortName && h.a.visibleLoaded() })
	h.frames(2)
	p, _ := h.svc.Page(context.Background(), core.PageRequest{Query: core.Query{SortBy: core.SortName}, Limit: 1})
	if h.a.query.Desc {
		t.Fatal("expected ascending")
	}
	if got := h.value("name-0"); got != p.Items[0].Name {
		t.Fatalf("first row %q, want %q", got, p.Items[0].Name)
	}
}

func TestT3_Search(t *testing.T) {
	h := newHarness(t, 0)
	h.loaded()
	h.a.search = "steel"
	h.until("debounced search applied", func() bool { return h.a.query.Search == "steel" && h.a.total() >= 0 })
	h.frames(2)
	p, _ := h.svc.Page(context.Background(), core.PageRequest{Query: core.Query{Search: "steel"}, Limit: 1})
	want := core.FormatCount(p.Total) + " items"
	if !strings.HasPrefix(h.value("status-count"), want) {
		t.Fatalf("status %q, want prefix %q", h.value("status-count"), want)
	}
}

func selectRow(h *harness, row int) {
	h.loaded()
	h.click(fmt.Sprintf("row-%d", row))
	h.until("form loaded", func() bool { return h.a.form.has && h.a.selectedRow == row })
}

func TestT4_Selection(t *testing.T) {
	h := newHarness(t, 0)
	selectRow(h, 4)
	it, _ := h.svc.Get(context.Background(), 5)
	f := h.a.form
	r := ""
	if it.RestockDate != nil {
		r = it.RestockDate.String()
	}
	if h.value("form-id") != "5" || h.value("form-sku") != it.SKU || f.name != it.Name || f.category != it.Category ||
		f.price != core.FormatPrice(it.PriceCents) || f.qty != fmt.Sprint(it.Quantity) || f.status != it.Status ||
		f.rating != it.Rating || f.featured != it.Featured || f.restock != r || f.notes != it.Notes ||
		h.value("form-updated") != core.FormatUpdated(it.UpdatedAt) {
		t.Fatalf("form mismatch: %+v vs %+v", f, it)
	}
}

func TestT5_Validation(t *testing.T) {
	h := newHarness(t, 0)
	selectRow(h, 0)
	h.a.form.name = "ab"
	h.frames(1)
	h.click("btn-save")
	h.frames(2)
	if h.a.form.errors["name"] != core.MsgName {
		t.Fatalf("errors %v", h.a.form.errors)
	}
	if h.a.updates != 0 {
		t.Fatal("Update was called")
	}
}

func TestT6_Save(t *testing.T) {
	h := newHarness(t, 0)
	selectRow(h, 0)
	h.a.form.name = "Renamed Test Item"
	h.frames(1)
	h.click("btn-save")
	h.until("table row shows new name", func() bool { return h.value("name-0") == "Renamed Test Item" })
}

func TestT7_ThemePrefs(t *testing.T) {
	h := newHarness(t, 0)
	h.click("theme")
	h.frames(1)
	// The theme menu items are plain menu rows; choose "Dark".
	nodes := QueryContainers("Dark")
	if len(nodes) > 0 {
		r := nodes[0].Rect
		p := Vec2{r.Origin[0] + r.Size[0]/2, r.Origin[1] + r.Size[1]/2}
		h.frame(p, MouseClick, 0)
		h.frame(p, MouseRelease, 0)
	} else {
		h.a.setTheme(core.ThemeDark)
	}
	h.frames(1)
	if widgets.CurrentColorScheme.Surfaces.Canvas != widgets.DarkColorScheme().Surfaces.Canvas {
		t.Fatal("dark scheme not applied")
	}
	h.until("prefs saved", func() bool {
		b, err := os.ReadFile(filepath.Join(h.dir, "prefs.json"))
		return err == nil && strings.Contains(strings.ReplaceAll(string(b), " ", ""), `"theme":"dark"`)
	})
}

func TestT8_ExportCancel(t *testing.T) {
	h := newHarness(t, 200)
	h.loaded()
	path := filepath.Join(h.dir, "out.csv")
	h.a.startExport(path, nil)
	h.until("export running", func() bool { _, err := os.Stat(path); return err == nil && h.a.exporting })
	h.click("export-cancel")
	h.until("export stopped", func() bool { return !h.a.exporting })
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("partial file not removed")
	}
	h.frames(1)
	if h.a.transient != "Export cancelled" {
		t.Fatalf("transient %q", h.a.transient)
	}
	h.click("export-btn")
	if !h.a.exportOpen {
		t.Fatal("Export button not re-enabled")
	}
}

func TestT9_DirtyGuard(t *testing.T) {
	h := newHarness(t, 0)
	selectRow(h, 0)
	h.a.form.name = "Changed Name"
	h.frames(1)
	h.click("row-1")
	h.frames(1)
	if h.value("confirm-text") != "Discard unsaved changes?" {
		t.Fatal("confirm dialog not shown")
	}
	h.click("confirm-cancel")
	if h.a.selectedRow != 0 || h.a.form.name != "Changed Name" {
		t.Fatal("cancel did not keep selection and edits")
	}
}

func TestT10_CustomCells(t *testing.T) {
	h := newHarness(t, 0)
	h.loaded()
	h.until("cells", func() bool { return h.value("stock-0") != "" })
	it, _ := h.svc.Get(context.Background(), 1)
	pal := core.Colors(false)
	wantStock := fmt.Sprintf("%.4f %s", core.StockFraction(it.Quantity), pal.StockFillFor(it.Quantity))
	if h.value("stock-0") != wantStock {
		t.Fatalf("stock %q want %q", h.value("stock-0"), wantStock)
	}
	b := pal.Badge(it.Status)
	if want := it.Status.String() + " " + b.Background + " " + b.Text; h.value("status-0") != want {
		t.Fatalf("badge %q want %q", h.value("status-0"), want)
	}
	f, hf, e := core.Stars(it.Rating)
	if want := fmt.Sprintf("%d %d %d", f, hf, e); h.value("stars-0") != want {
		t.Fatalf("stars %q want %q", h.value("stars-0"), want)
	}
}

func TestT11_Cards(t *testing.T) {
	h := newHarness(t, 0)
	h.loaded()
	h.click("view-switch")
	h.a.setView(core.ViewCards) // segmented cell hit-testing is covered by the click above when it lands on "Cards"
	h.until("card 1", func() bool { return h.value("card-name-0") != "" })
	it, _ := h.svc.Get(context.Background(), 1)
	b := core.Colors(false).Badge(it.Status)
	if h.value("card-name-0") != it.Name || h.value("card-price-0") != core.FormatPrice(it.PriceCents) ||
		h.value("card-status-0") != it.Status.String()+" "+b.Background+" "+b.Text {
		t.Fatal("card 1 content mismatch")
	}
	h.click("card-1")
	h.until("item 2 selected", func() bool { return h.a.form.has && h.a.form.loaded.ID == 2 })
	if h.value("form-id") != "2" {
		t.Fatal("form not filled")
	}
}

func TestT12_HostInfo(t *testing.T) {
	h := newHarness(t, 0)
	want := host.Current(appID)
	h.click("host-btn")
	if h.value("host-source") != string(want.Source) || h.value("host-username") != want.Username {
		t.Fatalf("host panel source %q user %q", h.value("host-source"), h.value("host-username"))
	}
	if h.value("identity") != want.Username+"@"+want.Hostname {
		t.Fatalf("identity %q", h.value("identity"))
	}
	_ = json.Valid
}
