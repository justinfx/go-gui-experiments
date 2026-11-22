package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/core"

	gx "gguix/core"
	"gguix/core/graph"
)

const appID = "graph-nsgo"

var (
	sizeChoices  = []string{"Small", "Large"}
	themeChoices = []string{"System", "Light", "Dark"}
)

// rev is a revision counter signal: a binding that Watches it re-runs when
// the model Bumps it. All Bumps happen on the engine goroutine.
type rev struct{ s *core.Signal[int] }

func newRev(cx *core.Scope) rev { return rev{core.NewSignal(cx, 0)} }
func (r rev) Watch()           { r.s.Get() }
func (r rev) Bump()            { r.s.Update(func(n int) int { return n + 1 }) }

// fields is what the properties form edits.
type fields struct {
	title  string
	status graph.Status
	notes  string
	params []string // values, in Detail.Params order
}

func fieldsOf(d graph.Detail) fields {
	f := fields{title: d.Title, status: d.Status, notes: d.Notes}
	for _, p := range d.Params {
		f.params = append(f.params, p.Value)
	}
	return f
}

func (f fields) equal(o fields) bool {
	if f.title != o.title || f.status != o.status || f.notes != o.notes || len(f.params) != len(o.params) {
		return false
	}
	for i := range f.params {
		if f.params[i] != o.params[i] {
			return false
		}
	}
	return true
}

// form is the properties panel's state.
type form struct {
	id      int64 // the node shown, 0 for none
	kind    string
	loading bool
	has     bool // detail is loaded
	saving  bool
	detail  graph.Detail
	cur     fields
	snap    fields
	errs    map[string]string
}

func (f *form) dirty() bool { return f.has && !f.cur.equal(f.snap) }

func (f *form) load(d graph.Detail) {
	f.id, f.kind, f.detail, f.has, f.loading = d.ID, d.Kind, d, true, false
	f.cur = fieldsOf(d)
	f.snap = fieldsOf(d)
	f.errs = nil
}

// edit is the Update request the form describes.
func (f *form) edit() graph.Edit {
	e := graph.Edit{ID: f.id, Title: f.cur.title, Status: f.cur.status, Notes: f.cur.notes, Params: map[string]string{}}
	for i, p := range f.detail.Params {
		if i < len(f.cur.params) {
			e.Params[p.Name] = f.cur.params[i]
		}
	}
	return e
}

func errorsOf(ve *gx.ValidationError) map[string]string {
	errs := map[string]string{}
	for _, fe := range ve.Errors {
		if prev, ok := errs[fe.Field]; ok {
			errs[fe.Field] = prev + " " + fe.Message
		} else {
			errs[fe.Field] = fe.Message
		}
	}
	return errs
}

// app is the model. It is touched only on the engine goroutine, except the
// prefs fields under prefMu.
type app struct {
	cx    *core.Scope
	svc   graph.Service
	store gx.PrefsStore
	bench bool

	// rView: viewport or node positions. rGraph: graph data. rSel:
	// selection. rForm: the form. rDlg: dialogs. rStat: status bar extras.
	rView, rGraph, rSel, rForm, rDlg, rStat rev

	size     string // graph.SizeSmall or graph.SizeLarge
	themeSel string
	g        graph.Graph
	idx      map[int64]int
	links    map[int64][]int // edge indices touching a node
	loading  bool
	loadGen  int
	vp       viewport
	sized    bool // the canvas has reported its size
	wantFit  bool
	sel      int64
	selGen   int
	f        form
	lastMs   float64
	find     string
	errMsg   string

	// drawn counts frames; drawnNodes is the nodes the last Draw drew.
	drawnNodes int
	frameWait  []func()

	quit func()

	confirmOpen bool
	confirmFn   func()

	prefMu    sync.Mutex
	prefs     gx.Prefs
	prefTimer *time.Timer
	prefDirty bool
}

func newApp(svc graph.Service, store gx.PrefsStore, bench bool) *app {
	a := &app{svc: svc, store: store, bench: bench, size: graph.SizeLarge, themeSel: "System", vp: viewport{Zoom: 1}}
	a.loadPrefs()
	return a
}

func (a *app) bind(cx *core.Scope) {
	a.cx = cx
	a.rView, a.rGraph, a.rSel, a.rForm, a.rDlg, a.rStat = newRev(cx), newRev(cx), newRev(cx), newRev(cx), newRev(cx), newRev(cx)
}

func (a *app) post(f func()) { a.cx.Post(f) }

// ---- prefs ---------------------------------------------------------------

// The graph size has no field in core.Prefs; it is kept in Prefs.Search as
// "size=small" (see friction.md).
const sizePrefix = "size="

func (a *app) loadPrefs() {
	p := gx.DefaultPrefs()
	if a.store != nil {
		if lp, err := a.store.Load(); err == nil {
			p = lp
		}
	}
	a.prefs = p
	if a.bench {
		return
	}
	switch p.Theme {
	case "light":
		a.themeSel = "Light"
	case "dark":
		a.themeSel = "Dark"
	}
	if strings.HasPrefix(p.Search, sizePrefix) && p.Search[len(sizePrefix):] == graph.SizeSmall {
		a.size = graph.SizeSmall
	}
}

func (a *app) savePrefs(mut func(p *gx.Prefs)) {
	if a.bench || a.store == nil {
		return
	}
	a.prefMu.Lock()
	defer a.prefMu.Unlock()
	before := fmt.Sprint(a.prefs)
	mut(&a.prefs)
	if fmt.Sprint(a.prefs) == before {
		return
	}
	a.prefDirty = true
	if a.prefTimer != nil {
		a.prefTimer.Stop()
	}
	a.prefTimer = time.AfterFunc(400*time.Millisecond, a.flushPrefs)
}

func (a *app) flushPrefs() {
	a.prefMu.Lock()
	defer a.prefMu.Unlock()
	if !a.prefDirty || a.store == nil {
		return
	}
	a.prefDirty = false
	_ = a.store.Save(a.prefs)
}

func (a *app) setWindowSize(w, h int) {
	if w < 200 || h < 200 {
		return
	}
	a.savePrefs(func(p *gx.Prefs) { p.WindowWidth, p.WindowHeight = w, h })
}

func (a *app) setTheme(s string) {
	a.themeSel = s
	a.cx.SetAppearance(appearanceOf(s))
	a.rStat.Bump()
	a.savePrefs(func(p *gx.Prefs) { p.Theme = strings.ToLower(s) })
}

func appearanceOf(s string) core.Appearance {
	switch s {
	case "Dark":
		return core.AppearanceDark
	case "Light":
		return core.AppearanceLight
	}
	return core.AppearanceSystem
}

// ---- graph loading ---------------------------------------------------------

// loadGraph fetches the graph for size; done (optional) runs once it is
// applied. The selection and form are cleared and the view fits on arrival.
func (a *app) loadGraph(size string, done func()) {
	a.size = size
	a.loading = true
	a.loadGen++
	gen := a.loadGen
	a.clearSelection()
	a.rGraph.Bump()
	a.rStat.Bump()
	a.savePrefs(func(p *gx.Prefs) { p.Search = sizePrefix + size })
	go func() {
		g, err := a.svc.Graph(context.Background(), size)
		a.post(func() {
			if gen != a.loadGen {
				return
			}
			a.loading = false
			if err != nil {
				a.errMsg = "Loading the graph failed: " + err.Error()
				a.rStat.Bump()
				return
			}
			a.setGraph(g)
			a.fitView()
			if done != nil {
				done()
			}
		})
	}()
}

func (a *app) setGraph(g graph.Graph) {
	a.g = g
	a.idx = make(map[int64]int, len(g.Nodes))
	for i, n := range g.Nodes {
		a.idx[n.ID] = i
	}
	a.links = make(map[int64][]int, len(g.Nodes))
	for i, e := range g.Edges {
		a.links[e.From] = append(a.links[e.From], i)
		if e.To != e.From {
			a.links[e.To] = append(a.links[e.To], i)
		}
	}
	a.rGraph.Bump()
	a.rView.Bump()
	a.rStat.Bump()
}

// requestSize is the size dropdown.
func (a *app) requestSize(s string) {
	if s == a.size && !a.loading {
		return
	}
	a.guard(func() { a.loadGraph(s, nil) })
}

// ---- viewport ---------------------------------------------------------------

func (a *app) viewChanged() {
	a.rView.Bump()
	a.rStat.Bump()
}

func (a *app) fitView() {
	if len(a.g.Nodes) == 0 {
		return
	}
	if !a.sized {
		a.wantFit = true
		return
	}
	a.vp.fit(a.g.MinX, a.g.MinY, a.g.MaxX, a.g.MaxY)
	a.viewChanged()
}

func (a *app) setCanvasSize(w, h float64) {
	if w <= 0 || h <= 0 {
		return
	}
	if a.sized {
		// Keep the center where it is as the canvas resizes.
		cx, cy := a.vp.toGraph(a.vp.W/2, a.vp.H/2)
		a.vp.W, a.vp.H = w, h
		a.vp.centerOn(cx, cy)
	} else {
		a.vp.W, a.vp.H = w, h
		a.sized = true
	}
	if a.wantFit {
		a.wantFit = false
		a.vp.fit(a.g.MinX, a.g.MinY, a.g.MaxX, a.g.MaxY)
	}
	a.viewChanged()
}

func (a *app) zoomAbout(z, sx, sy float64) {
	a.vp.zoomAbout(z, sx, sy)
	a.viewChanged()
}

func (a *app) pan(dx, dy float64) {
	a.vp.panScreen(dx, dy)
	a.viewChanged()
}

// centerNode centers node id, at zoom z when z > 0.
func (a *app) centerNode(id int64, z float64) {
	i, ok := a.idx[id]
	if !ok {
		return
	}
	n := a.g.Nodes[i]
	if z > 0 {
		a.vp.Zoom = clampZoom(z)
	}
	a.vp.centerOn(n.X+n.Width()/2, n.Y+n.Height()/2)
	a.viewChanged()
}

// afterFrame runs f once the next Draw has been handed to the platform and
// the frame after it has begun.
func (a *app) afterFrame(f func()) {
	a.frameWait = append(a.frameWait, f)
	a.rView.Bump()
}

// drew is called at the end of each Draw.
func (a *app) drew(nodes int) {
	a.drawnNodes = nodes
	if len(a.frameWait) == 0 {
		return
	}
	w := a.frameWait
	a.frameWait = nil
	a.cx.Post(func() {
		a.cx.RequestAnimationFrame(func(time.Time) {
			for _, f := range w {
				f()
			}
		})
	})
}

// moveNode moves a node locally (not saved).
func (a *app) moveNode(i int, dx, dy float64) {
	a.g.Nodes[i].X += dx
	a.g.Nodes[i].Y += dy
	a.rView.Bump()
}

// ---- selection ---------------------------------------------------------------

// guard runs f, asking first when the form has unsaved edits.
func (a *app) guard(f func()) {
	if a.f.dirty() {
		a.confirmOpen = true
		a.confirmFn = f
		a.rDlg.Bump()
		return
	}
	f()
}

func (a *app) confirmAnswer(discard bool) {
	if !a.confirmOpen {
		return
	}
	fn := a.confirmFn
	a.confirmOpen, a.confirmFn = false, nil
	a.rDlg.Bump()
	if discard && fn != nil {
		a.f.cur = a.f.snap
		a.f.errs = nil
		a.rForm.Bump()
		fn()
	}
}

// requestSelect is a click or Find: it selects id (0 clears), asking first
// when there are unsaved edits. Selecting the shown node again does nothing.
func (a *app) requestSelect(id int64) {
	if id == a.sel {
		return
	}
	a.guard(func() { a.selectNode(id, nil) })
}

func (a *app) clearSelection() {
	a.sel = 0
	a.selGen++
	a.f = form{}
	a.rSel.Bump()
	a.rForm.Bump()
	a.rView.Bump()
	a.rStat.Bump()
}

// selectNode selects id and fetches its detail; shown (optional) runs once
// the detail is in the panel. A reply for a node no longer selected is
// dropped.
func (a *app) selectNode(id int64, shown func()) {
	if id == 0 {
		a.clearSelection()
		return
	}
	i, ok := a.idx[id]
	if !ok {
		return
	}
	a.sel = id
	a.selGen++
	gen := a.selGen
	a.f = form{id: id, kind: a.g.Nodes[i].Kind, loading: true}
	a.rSel.Bump()
	a.rForm.Bump()
	a.rView.Bump()
	a.rStat.Bump()
	go func() {
		t0 := time.Now()
		d, err := a.svc.Detail(context.Background(), id)
		ms := float64(time.Since(t0).Microseconds()) / 1000
		a.post(func() {
			if gen != a.selGen || a.sel != id {
				return // late reply for an earlier selection
			}
			a.lastMs = ms
			a.rStat.Bump()
			if err != nil {
				a.f.loading = false
				a.errMsg = "Loading node failed: " + err.Error()
				a.rForm.Bump()
				return
			}
			a.f.load(d)
			a.rForm.Bump()
			if shown != nil {
				shown()
			}
		})
	}()
}

// findNode selects and centers the first node whose title contains text.
func (a *app) findNode(text string) {
	t := strings.ToLower(strings.TrimSpace(text))
	if t == "" {
		return
	}
	for _, n := range a.g.Nodes {
		if strings.Contains(strings.ToLower(n.Title), t) {
			id := n.ID
			if id == a.sel {
				a.centerNode(id, 0)
				return
			}
			a.guard(func() {
				a.selectNode(id, nil)
				a.centerNode(id, 0)
			})
			return
		}
	}
}

// ---- editing ---------------------------------------------------------------

func (a *app) editForm(fn func(f *fields)) {
	if !a.f.has {
		return
	}
	fn(&a.f.cur)
	a.rForm.Bump()
}

func (a *app) setParam(i int, v string) {
	a.editForm(func(f *fields) {
		if i < len(f.params) {
			f.params[i] = v
		}
	})
}

// save sends the edit; done (optional) runs once the reply is applied.
func (a *app) save(done func()) {
	if !a.f.has || a.f.saving {
		return
	}
	e := a.f.edit()
	if err := graph.Validate(a.f.detail, e); err != nil {
		var ve *gx.ValidationError
		if errors.As(err, &ve) {
			a.f.errs = errorsOf(ve)
			a.rForm.Bump()
			return
		}
	}
	a.f.saving = true
	a.f.errs = nil
	a.rForm.Bump()
	id, gen := a.f.id, a.selGen
	go func() {
		t0 := time.Now()
		d, err := a.svc.Update(context.Background(), e)
		ms := float64(time.Since(t0).Microseconds()) / 1000
		a.post(func() {
			a.lastMs = ms
			a.rStat.Bump()
			if gen != a.selGen || a.f.id != id {
				// The selection moved on; still apply the canvas change.
				if err == nil {
					a.applyNode(d)
				}
				return
			}
			a.f.saving = false
			if err != nil {
				var ve *gx.ValidationError
				if errors.As(err, &ve) {
					a.f.errs = errorsOf(ve)
				} else {
					a.errMsg = "Save failed: " + err.Error()
					a.rStat.Bump()
				}
				a.rForm.Bump()
				return
			}
			a.f.load(d)
			a.rForm.Bump()
			a.applyNode(d)
			if done != nil {
				a.afterFrame(done)
			}
		})
	}()
}

// applyNode puts a saved node's title and status on the canvas.
func (a *app) applyNode(d graph.Detail) {
	if i, ok := a.idx[d.ID]; ok {
		a.g.Nodes[i].Title = d.Title
		a.g.Nodes[i].Status = d.Status
		a.rView.Bump()
		a.rStat.Bump()
	}
}

func (a *app) revert() {
	if !a.f.dirty() {
		return
	}
	a.guard(func() {})
}

// ---- status ---------------------------------------------------------------

func zoomText(z float64) string { return fmt.Sprintf("%d%%", int(z*100+0.5)) }

func (a *app) statusText() string {
	sel := "nothing selected"
	if a.sel != 0 {
		if i, ok := a.idx[a.sel]; ok {
			sel = a.g.Nodes[i].Title
		}
	}
	s := fmt.Sprintf("%d nodes · %d links · zoom %s · %s · last fetch %s ms",
		len(a.g.Nodes), len(a.g.Edges), zoomText(a.vp.Zoom), sel, fmtMs(a.lastMs))
	if a.loading {
		s = "Loading graph… · " + s
	}
	if a.errMsg != "" {
		s += " · " + a.errMsg
	}
	return s
}

func fmtMs(ms float64) string {
	if ms == 0 {
		return "0"
	}
	return fmt.Sprintf("%.0f", ms)
}
