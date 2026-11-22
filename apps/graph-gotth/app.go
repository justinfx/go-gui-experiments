// Package graphgotth is the GGUIX Graph app on GoTTH: one Go server renders
// the page (templ), drives the properties panel (htmx fragments) and serves
// the topology as JSON to the LiteGraph canvas island (static/graph.js).
package graphgotth

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/a-h/templ"

	"gguix/apps/graph-gotth/assets"
	"gguix/apps/graph-gotth/static"
	"gguix/apps/graph-gotth/views"
	"gguix/core"
	"gguix/core/graph"
)

// AppID is the prefs id (backend.Open("graph-gotth")).
const AppID = "graph-gotth"

// Options configures a Server.
type Options struct {
	Svc   graph.Service
	Prefs core.PrefsStore
	// Desktop is true inside the webview shell.
	Desktop bool
	// Bench turns bench mode on for every page (desktop). The web target
	// turns it on per page with ?bench=1.
	Bench bool
	Quit  func()
	// StartMs is the process start (Unix ms), for the desktop bench "ready".
	StartMs int64
}

// Server is the HTTP state: one user, one set of prefs.
type Server struct {
	opts Options
	mux  *http.ServeMux

	mu       sync.Mutex
	prefs    core.Prefs
	saveTime *time.Timer
	unsaved  bool

	cacheMu sync.Mutex
	cache   map[int64]graph.Detail // last Detail seen per node, to re-render a rejected edit

	benchDone atomic.Bool
}

// New creates the server and loads the prefs.
func New(opts Options) *Server {
	p, err := opts.Prefs.Load()
	if err != nil {
		p = core.DefaultPrefs()
	}
	s := &Server{opts: opts, prefs: p.Sanitize(), cache: map[int64]graph.Detail{}}
	s.mux = http.NewServeMux()
	s.routes()
	return s
}

// Handler returns the HTTP handler.
func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) routes() {
	m := s.mux
	m.HandleFunc("GET /{$}", s.handleIndex)
	m.HandleFunc("GET /graph.json", s.handleGraph)
	m.HandleFunc("GET /panel/{id}", s.handlePanel)
	m.HandleFunc("POST /panel/{id}", s.handleSave)
	m.HandleFunc("POST /prefs", s.handlePrefs)
	m.HandleFunc("POST /bench/metric", s.handleBenchMetric)
	m.Handle("GET /assets/", http.StripPrefix("/assets/", noCache(fileServer(assets.Assets, "assets"))))
	m.Handle("GET /static/", http.StripPrefix("/static/", noCache(fileServer(static.FS, "static"))))
}

func fileServer(efs fs.FS, dir string) http.Handler {
	if os.Getenv("GOTTH_DEV") == "1" {
		return http.FileServer(http.Dir(dir))
	}
	return http.FileServer(http.FS(efs))
}

func noCache(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		h.ServeHTTP(w, r)
	})
}

// ---------------------------------------------------------------- prefs
//
// core.Prefs has no field for the graph size, so it is kept in Prefs.Search
// (a free string Sanitize leaves alone). See friction.md.

// Size returns the saved graph size.
func SizeOf(p core.Prefs) string {
	if p.Search == graph.SizeSmall {
		return graph.SizeSmall
	}
	return graph.SizeLarge
}

// Prefs returns a copy of the current prefs.
func (s *Server) Prefs() core.Prefs {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.prefs
}

func (s *Server) update(f func(p *core.Prefs)) {
	if s.opts.Bench {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	f(&s.prefs)
	s.unsaved = true
	if s.saveTime != nil {
		s.saveTime.Stop()
	}
	s.saveTime = time.AfterFunc(300*time.Millisecond, func() { _ = s.Flush() })
}

// Flush saves the prefs now if they changed.
func (s *Server) Flush() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.saveTime != nil {
		s.saveTime.Stop()
		s.saveTime = nil
	}
	if !s.unsaved {
		return nil
	}
	s.unsaved = false
	return s.opts.Prefs.Save(s.prefs)
}

func (s *Server) handlePrefs(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	s.update(func(p *core.Prefs) {
		switch v := r.Form.Get("theme"); v {
		case core.ThemeSystem, core.ThemeLight, core.ThemeDark:
			p.Theme = v
		}
		switch v := r.Form.Get("size"); v {
		case graph.SizeSmall, graph.SizeLarge:
			p.Search = v
		}
		if ww, err := strconv.Atoi(r.Form.Get("w")); err == nil && ww >= 1024 {
			p.WindowWidth = ww
		}
		if hh, err := strconv.Atoi(r.Form.Get("h")); err == nil && hh >= 640 {
			p.WindowHeight = hh
		}
	})
	w.WriteHeader(http.StatusNoContent)
}

// ---------------------------------------------------------------- page

func (s *Server) benchOn(r *http.Request) bool {
	return s.opts.Bench || r.URL.Query().Get("bench") == "1"
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	p := s.Prefs()
	bench := s.benchOn(r)
	size := SizeOf(p)
	theme := p.Theme
	if bench {
		size = graph.SizeLarge
	}
	pal, _ := json.Marshal(map[string]graph.Palette{"light": graph.Colors(false), "dark": graph.Colors(true)})
	render(w, r, views.Page(views.PageVM{
		Size:     size,
		Theme:    theme,
		Desktop:  s.opts.Desktop,
		Bench:    bench,
		Palettes: string(pal),
		Statuses: graph.AllStatuses,
		StartMs:  s.opts.StartMs,
	}))
}

// ---------------------------------------------------------------- topology

// PortDTO is a port as the canvas draws it: name, type and the y offset of
// its center from the node's top edge (from Node.InputPos/OutputPos).
type PortDTO struct {
	Name string  `json:"n"`
	Type string  `json:"t"`
	DY   float64 `json:"dy"`
}

// NodeDTO is one node for the canvas.
type NodeDTO struct {
	ID     int64     `json:"id"`
	Kind   string    `json:"k"`
	Title  string    `json:"ti"`
	Status string    `json:"s"`
	X      float64   `json:"x"`
	Y      float64   `json:"y"`
	W      float64   `json:"w"`
	H      float64   `json:"h"`
	In     []PortDTO `json:"in"`
	Out    []PortDTO `json:"out"`
}

// EdgeDTO is one link: output port of From to input port of To.
type EdgeDTO struct {
	From     int64  `json:"f"`
	FromPort int    `json:"fp"`
	To       int64  `json:"to"`
	ToPort   int    `json:"tp"`
	Type     string `json:"t"`
}

// CurveDTO describes graph.CurveOffset as max(Min, |x2-x1|*K), measured
// from the function itself so the canvas can follow a dragged node live.
type CurveDTO struct {
	Min float64 `json:"min"`
	K   float64 `json:"k"`
}

// GraphDTO is the whole topology for the canvas.
type GraphDTO struct {
	Size       string    `json:"size"`
	Nodes      []NodeDTO `json:"nodes"`
	Edges      []EdgeDTO `json:"edges"`
	Bounds     [4]float64 `json:"bounds"` // minX, minY, maxX, maxY
	HeaderH    float64   `json:"headerH"`
	PortRadius float64   `json:"portR"`
	Curve      CurveDTO  `json:"curve"`
	FetchMs    float64   `json:"fetchMs"`
}

// Curve measures graph.CurveOffset: its floor at x1 == x2 and its slope far
// beyond the floor.
func Curve() CurveDTO {
	min := graph.CurveOffset(0, 0)
	k := (graph.CurveOffset(0, 1e6) - graph.CurveOffset(0, 5e5)) / 5e5
	return CurveDTO{Min: min, K: k}
}

// ToDTO maps a graph.Graph to the canvas JSON. All geometry comes from the
// core: Width, Height, InputPos, OutputPos.
func ToDTO(g graph.Graph) GraphDTO {
	d := GraphDTO{
		Size:       g.Size,
		Nodes:      make([]NodeDTO, len(g.Nodes)),
		Edges:      make([]EdgeDTO, len(g.Edges)),
		Bounds:     [4]float64{g.MinX, g.MinY, g.MaxX, g.MaxY},
		HeaderH:    graph.NodeHeaderH,
		PortRadius: graph.PortRadius,
		Curve:      Curve(),
	}
	for i, n := range g.Nodes {
		nd := NodeDTO{ID: n.ID, Kind: n.Kind, Title: n.Title, Status: string(n.Status), X: n.X, Y: n.Y, W: n.Width(), H: n.Height(),
			In: make([]PortDTO, len(n.Inputs)), Out: make([]PortDTO, len(n.Outputs))}
		for j, p := range n.Inputs {
			_, y := n.InputPos(j)
			nd.In[j] = PortDTO{Name: p.Name, Type: p.Type, DY: y - n.Y}
		}
		for j, p := range n.Outputs {
			_, y := n.OutputPos(j)
			nd.Out[j] = PortDTO{Name: p.Name, Type: p.Type, DY: y - n.Y}
		}
		d.Nodes[i] = nd
	}
	for i, e := range g.Edges {
		d.Edges[i] = EdgeDTO{From: e.From, FromPort: e.FromPort, To: e.To, ToPort: e.ToPort, Type: e.Type}
	}
	return d
}

func (s *Server) handleGraph(w http.ResponseWriter, r *http.Request) {
	size := r.URL.Query().Get("size")
	if size != graph.SizeSmall {
		size = graph.SizeLarge
	}
	if !s.benchOn(r) {
		s.update(func(p *core.Prefs) { p.Search = size })
	}
	t0 := time.Now()
	g, err := s.opts.Svc.Graph(r.Context(), size)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	d := ToDTO(g)
	d.FetchMs = core.Ms(time.Since(t0))
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(d)
}

// ---------------------------------------------------------------- panel

func (s *Server) remember(d graph.Detail) {
	s.cacheMu.Lock()
	s.cache[d.ID] = d
	s.cacheMu.Unlock()
}

func (s *Server) cached(id int64) (graph.Detail, bool) {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	d, ok := s.cache[id]
	return d, ok
}

func nodeID(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}

func (s *Server) handlePanel(w http.ResponseWriter, r *http.Request) {
	id := nodeID(r)
	t0 := time.Now()
	d, err := s.opts.Svc.Detail(r.Context(), id)
	ms := core.Ms(time.Since(t0))
	if err != nil {
		code := http.StatusInternalServerError
		if errors.Is(err, graph.ErrNotFound) {
			code = http.StatusNotFound
		}
		http.Error(w, err.Error(), code)
		return
	}
	s.remember(d)
	w.Header().Set("X-Node-Id", strconv.FormatInt(id, 10))
	render(w, r, views.Panel(views.NewPanelVM(d, ms)))
}

// EditFromForm builds the Update request from the posted panel form. A bool
// param posts a hidden "false" before its checkbox, so the last value wins.
func EditFromForm(id int64, d graph.Detail, form map[string][]string) graph.Edit {
	last := func(k string) string {
		v := form[k]
		if len(v) == 0 {
			return ""
		}
		return v[len(v)-1]
	}
	e := graph.Edit{ID: id, Title: last("title"), Status: graph.Status(last("status")), Notes: last("notes"), Params: map[string]string{}}
	for _, p := range d.Params {
		if _, ok := form["p:"+p.Name]; ok {
			e.Params[p.Name] = last("p:" + p.Name)
		}
	}
	return e
}

func (s *Server) handleSave(w http.ResponseWriter, r *http.Request) {
	id := nodeID(r)
	_ = r.ParseForm()
	d, ok := s.cached(id)
	if !ok {
		var err error
		if d, err = s.opts.Svc.Detail(r.Context(), id); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	e := EditFromForm(id, d, r.PostForm)
	t0 := time.Now()
	nd, err := s.opts.Svc.Update(r.Context(), e)
	ms := core.Ms(time.Since(t0))
	w.Header().Set("X-Node-Id", strconv.FormatInt(id, 10))
	if ve := core.AsValidationError(err); ve != nil {
		vm := views.NewPanelVM(d, ms)
		vm.ApplyEdit(e, ve)
		render(w, r, views.Panel(vm))
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.remember(nd)
	w.Header().Set("X-Node-Title", url.PathEscape(nd.Title))
	w.Header().Set("X-Node-Status", string(nd.Status))
	vm := views.NewPanelVM(nd, ms)
	vm.Saved = true
	render(w, r, views.Panel(vm))
}

// ---------------------------------------------------------------- bench

// handleBenchMetric receives one GGUIX_METRIC line from the page (desktop)
// and writes it to stdout; "done" quits the shell.
func (s *Server) handleBenchMetric(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(io.LimitReader(r.Body, 1<<16))
	line := strings.TrimPrefix(strings.TrimSpace(string(b)), core.MetricPrefix)
	var fields map[string]any
	if err := json.Unmarshal([]byte(line), &fields); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ev, _ := fields["event"].(string)
	delete(fields, "event")
	w.WriteHeader(http.StatusNoContent)
	if s.benchDone.Load() {
		return
	}
	core.EmitMetric(ev, fields)
	if ev == "done" && s.opts.Quit != nil {
		s.benchDone.Store(true)
		go s.opts.Quit()
	}
}

// BenchWatchdog quits the desktop bench if it has not finished in time.
func (s *Server) BenchWatchdog(d time.Duration) {
	time.AfterFunc(d, func() {
		if s.benchDone.Swap(true) {
			return
		}
		core.EmitMetric("error", map[string]any{"message": fmt.Sprintf("bench did not finish in %s", d)})
		core.EmitMetric("done", nil)
		if s.opts.Quit != nil {
			s.opts.Quit()
		}
	})
}

// ---------------------------------------------------------------- helpers

func render(w http.ResponseWriter, r *http.Request, c templ.Component) {
	var buf bytes.Buffer
	if err := c.Render(r.Context(), &buf); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(buf.Bytes())
}
