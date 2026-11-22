package main

import (
	"context"
	"errors"
	"slices"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"gguix/core"
	"gguix/core/graph"
)

const appID = "graph-mygoui"

var (
	sizeChoices  = []string{"Small", "Large"}
	themeChoices = []string{"System", "Light", "Dark"}
)

// fields is everything the properties form edits, compared with the
// snapshot taken on load for the dirty state.
type fields struct {
	title, status, notes string
	vals                 []string // one per param, as text
}

func (f fields) equal(o fields) bool {
	return f.title == o.title && f.status == o.status && f.notes == o.notes && slices.Equal(f.vals, o.vals)
}

func (f fields) clone() fields {
	f.vals = slices.Clone(f.vals)
	return f
}

type form struct {
	d     graph.Detail
	has   bool
	cur   fields
	snap  fields
	fl    []float64 // slider values of float params
	bools []bool    // checkbox values of bool params
	errs  map[string]string
}

func (f *form) load(d graph.Detail) {
	f.d, f.has = d, true
	f.cur = fields{title: d.Title, status: string(d.Status), notes: d.Notes}
	f.fl = make([]float64, len(d.Params))
	f.bools = make([]bool, len(d.Params))
	for i, p := range d.Params {
		f.cur.vals = append(f.cur.vals, p.Value)
		switch p.Type {
		case graph.ParamFloat:
			f.fl[i], _ = strconv.ParseFloat(p.Value, 64)
		case graph.ParamBool:
			f.bools[i] = p.Value == "true"
		}
	}
	f.snap = f.cur.clone()
	f.errs = nil
}

func (f *form) revert() {
	if f.has {
		f.load(f.d)
	}
}

func (f *form) dirty() bool { return f.has && !f.cur.equal(f.snap) }

func (f *form) edit() graph.Edit {
	e := graph.Edit{ID: f.d.ID, Title: f.cur.title, Status: graph.Status(f.cur.status), Notes: f.cur.notes, Params: map[string]string{}}
	for i, p := range f.d.Params {
		e.Params[p.Name] = f.cur.vals[i]
	}
	return e
}

func errMap(ve *core.ValidationError) map[string]string {
	m := map[string]string{}
	for _, fe := range ve.Errors {
		if p, ok := m[fe.Field]; ok {
			m[fe.Field] = p + " " + fe.Message
		} else {
			m[fe.Field] = fe.Message
		}
	}
	return m
}

// app is the whole state. Everything is touched on the UI thread only,
// except the atomics the bench driver reads.
type app struct {
	svc   graph.Service
	store core.PrefsStore
	prefs core.Prefs
	bench bool

	post func(f func()) // run on the UI thread and draw
	wake func()         // draw a frame

	// Graph.
	g           graph.Graph
	idx         map[int64]int
	adj         [][]int // edge indexes by node index
	size        string  // "Small" | "Large"
	graphLoaded bool
	graphGen    int
	vp          viewport
	cw, ch      float64 // canvas size from the last paint
	needFit     bool

	// Selection and details.
	selID     int64
	selIdx    int
	f         form
	loading   bool
	detailGen int
	lastFetch time.Duration
	saving    bool

	// Toolbar.
	find     string
	themeSel string
	dark     bool
	split    float32

	// Discard dialog.
	confirmOpen bool
	confirmFn   func()

	// Pointer gesture on the canvas.
	press struct {
		on, moved  bool
		node       int // index of the node being dragged, -1 for a pan
		x0, y0     float32
		lastX, lastY float32
	}

	// Bench: viewGen counts view changes, painted is the viewGen of the
	// last finished paint, visibleDrawn the nodes in it.
	viewGen      atomic.Uint64
	painted      atomic.Uint64
	visibleDrawn atomic.Int64
	detailShown  atomic.Int64 // id whose details are in the panel

	prefMu    sync.Mutex
	prefTimer *time.Timer
	errText   string
}

func newApp(svc graph.Service, store core.PrefsStore, bench bool) *app {
	a := &app{svc: svc, store: store, bench: bench, selIdx: -1, split: 70, size: "Large", themeSel: "System",
		post: func(f func()) { f() }, wake: func() {}}
	a.vp.Zoom = 1
	p, err := store.Load()
	if err != nil {
		p = core.DefaultPrefs()
	}
	a.prefs = p
	switch p.Theme {
	case core.ThemeLight:
		a.themeSel = "Light"
	case core.ThemeDark:
		a.themeSel = "Dark"
	}
	// core.Prefs has no graph size field, so it rides in Search.
	if p.Search == "size:small" {
		a.size = "Small"
	}
	if bench {
		a.size = "Large"
	}
	return a
}

func sizeKey(s string) string { return strings.ToLower(s) }

// savePrefs writes the size and theme now and the window size (debounced
// by setWindowSize). Not in bench mode.
func (a *app) savePrefs() {
	if a.bench {
		return
	}
	a.prefMu.Lock()
	a.prefs.Theme = strings.ToLower(a.themeSel)
	a.prefs.Search = "size:" + sizeKey(a.size)
	p := a.prefs
	a.prefMu.Unlock()
	_ = a.store.Save(p)
}

func (a *app) setWindowSize(w, h int) {
	if a.bench {
		return
	}
	a.prefMu.Lock()
	a.prefs.WindowWidth, a.prefs.WindowHeight = w, h
	if a.prefTimer != nil {
		a.prefTimer.Stop()
	}
	a.prefTimer = time.AfterFunc(400*time.Millisecond, func() {
		a.prefMu.Lock()
		p := a.prefs
		a.prefMu.Unlock()
		_ = a.store.Save(p)
	})
	a.prefMu.Unlock()
}

// changed marks the view as changed for the bench's "drawn" checks.
func (a *app) changed() uint64 {
	n := a.viewGen.Add(1)
	a.wake()
	return n
}

// ---- graph -------------------------------------------------------------

// loadGraph fetches the graph for the current size, clears the selection
// and fits once it arrives.
func (a *app) loadGraph() {
	a.graphGen++
	gen := a.graphGen
	a.graphLoaded = false
	a.clearSelection()
	size := sizeKey(a.size)
	go func() {
		g, err := a.svc.Graph(context.Background(), size)
		a.post(func() {
			if gen != a.graphGen {
				return
			}
			if err != nil {
				a.errText = err.Error()
				return
			}
			a.setGraph(g)
		})
	}()
}

func (a *app) setGraph(g graph.Graph) {
	a.g = g
	a.idx = make(map[int64]int, len(g.Nodes))
	for i, n := range g.Nodes {
		a.idx[n.ID] = i
	}
	a.adj = make([][]int, len(g.Nodes))
	for i, e := range g.Edges {
		if fi, ok := a.idx[e.From]; ok {
			a.adj[fi] = append(a.adj[fi], i)
		}
		if ti, ok := a.idx[e.To]; ok {
			a.adj[ti] = append(a.adj[ti], i)
		}
	}
	a.graphLoaded = true
	a.needFit = true
	if id, ok := findNode(g.Nodes, os.Getenv("GGUIX_DEMO_SELECT")); ok && !a.bench {
		a.selectNode(id) // screenshot hook
	}
	a.changed()
}

func (a *app) fitNow() {
	if !a.graphLoaded || a.cw <= 0 {
		a.needFit = true
		a.changed()
		return
	}
	a.vp.fit(a.g.MinX, a.g.MinY, a.g.MaxX, a.g.MaxY, a.cw, a.ch)
	a.needFit = false
	a.changed()
}

func (a *app) setSize(s string) {
	a.guard(func() {
		a.size = s
		a.savePrefs()
		a.loadGraph()
	}, nil)
}

// ---- selection ---------------------------------------------------------

// guard runs ok now, or after "Discard" when the form has edits; cancel
// runs on "Cancel".
func (a *app) guard(ok func(), cancel func()) {
	if !a.f.dirty() {
		ok()
		return
	}
	a.confirmOpen = true
	a.confirmFn = ok
	_ = cancel
	a.wake()
}

// requestSelect selects id (0 clears), asking first while dirty.
func (a *app) requestSelect(id int64) {
	if id == a.selID {
		return
	}
	a.guard(func() { a.selectNode(id) }, nil)
}

func (a *app) clearSelection() {
	a.selID, a.selIdx = 0, -1
	a.f = form{}
	a.loading = false
	a.detailGen++
	a.detailShown.Store(0)
	a.changed()
}

// selectNode shows the header and "Loading…" now, then the details; a
// reply for a node no longer selected is dropped.
func (a *app) selectNode(id int64) {
	a.clearSelection()
	i, ok := a.idx[id]
	if id == 0 || !ok {
		return
	}
	a.selID, a.selIdx = id, i
	a.loading = true
	gen := a.detailGen
	go func() {
		t0 := time.Now()
		d, err := a.svc.Detail(context.Background(), id)
		dur := time.Since(t0)
		a.post(func() {
			if gen != a.detailGen || a.selID != id {
				return // late reply for another selection
			}
			a.lastFetch = dur
			a.loading = false
			if err != nil {
				a.errText = err.Error()
				return
			}
			a.f.load(d)
			a.detailShown.Store(id)
			a.changed()
		})
	}()
}

// findNode returns the first node whose title contains s, ignoring case.
func findNode(nodes []graph.Node, s string) (int64, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return 0, false
	}
	for _, n := range nodes {
		if strings.Contains(strings.ToLower(n.Title), s) {
			return n.ID, true
		}
	}
	return 0, false
}

func (a *app) runFind() {
	id, ok := findNode(a.g.Nodes, a.find)
	if !ok {
		return
	}
	a.guard(func() {
		a.selectNode(id)
		a.centerOn(id, a.vp.Zoom)
	}, nil)
}

func (a *app) centerOn(id int64, zoom float64) {
	i, ok := a.idx[id]
	if !ok {
		return
	}
	n := &a.g.Nodes[i]
	a.vp.centerOn(n.X+n.Width()/2, n.Y+n.Height()/2, zoom, a.cw, a.ch)
	a.changed()
}

// ---- save --------------------------------------------------------------

func (a *app) save() {
	if !a.f.has || a.saving {
		return
	}
	e := a.f.edit()
	id, gen := a.selID, a.detailGen
	a.saving = true
	go func() {
		t0 := time.Now()
		d, err := a.svc.Update(context.Background(), e)
		dur := time.Since(t0)
		a.post(func() {
			a.saving = false
			a.lastFetch = dur
			var ve *core.ValidationError
			if errors.As(err, &ve) {
				if gen == a.detailGen {
					a.f.errs = errMap(ve)
				}
				return
			}
			if err != nil {
				a.errText = err.Error()
				return
			}
			if i, ok := a.idx[d.ID]; ok {
				a.g.Nodes[i].Title = d.Title
				a.g.Nodes[i].Status = d.Status
			}
			if gen == a.detailGen && a.selID == id {
				a.f.load(d)
			}
			a.changed()
		})
	}()
}

func (a *app) revert() {
	a.guard(func() { a.f.revert() }, nil)
}

func (a *app) statusText() string {
	sel := "nothing selected"
	if a.selIdx >= 0 && a.selIdx < len(a.g.Nodes) {
		sel = a.g.Nodes[a.selIdx].Title
	}
	return strconv.Itoa(len(a.g.Nodes)) + " nodes · " + strconv.Itoa(len(a.g.Edges)) + " links · zoom " + zoomText(a.vp.Zoom) +
		" · " + sel + " · last fetch " + strconv.FormatInt(a.lastFetch.Milliseconds(), 10) + " ms"
}

func zoomText(z float64) string { return strconv.Itoa(int(z*100+0.5)) + "%" }
