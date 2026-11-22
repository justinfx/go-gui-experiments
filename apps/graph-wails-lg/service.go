package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"runtime"
	"runtime/debug"

	"gguix/core"
	"gguix/core/graph"
)

const appID = "graph-wails-lg"

// GraphService is the Go side the Svelte UI calls through Wails bindings.
type GraphService struct {
	gs    graph.Service
	prefs *prefsFile
	bench bool
	plat  platform
}

func newGraphService(gs graph.Service, p *prefsFile, bench bool) *GraphService {
	return &GraphService{gs: gs, prefs: p, bench: bench}
}

// ServiceName names the service in the bindings.
func (s *GraphService) ServiceName() string { return "GraphService" }

// AppInfo describes the build and target.
type AppInfo struct {
	Target         string `json:"target"` // "desktop" or "web"
	Framework      string `json:"framework"`
	GoVersion      string `json:"goVersion"`
	Bench          bool   `json:"bench"`
	ProcessStartMs int64  `json:"processStartMs"`
	// SelectID (env GGUIX_SELECT) selects a node after launch, for screenshots.
	SelectID int64 `json:"selectId"`
}

func (s *GraphService) AppInfo() AppInfo {
	fw := ""
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, d := range bi.Deps {
			if d.Path == "github.com/wailsapp/wails/v3" {
				fw = "Wails " + d.Version
			}
		}
	}
	sel, _ := strconv.ParseInt(os.Getenv("GGUIX_SELECT"), 10, 64)
	return AppInfo{Target: s.plat.Target(), Framework: fw, GoVersion: runtime.Version(),
		Bench: s.bench, ProcessStartMs: core.ProcessStart.UnixMilli(), SelectID: sel}
}

// PaletteSet is graph.Colors for both themes.
type PaletteSet struct {
	Light graph.Palette `json:"light"`
	Dark  graph.Palette `json:"dark"`
}

func (s *GraphService) Palette() PaletteSet {
	return PaletteSet{Light: graph.Colors(false), Dark: graph.Colors(true)}
}

// Statuses is graph.AllStatuses in display order.
func (s *GraphService) Statuses() []graph.Status { return graph.AllStatuses }

// Layout carries the graph layout constants so the UI does not hard-code them.
type Layout struct {
	NodeWidth   float64 `json:"nodeWidth"`
	NodeHeaderH float64 `json:"nodeHeaderH"`
	PortRowH    float64 `json:"portRowH"`
	NodePadding float64 `json:"nodePadding"`
	PortRadius  float64 `json:"portRadius"`
}

func (s *GraphService) Layout() Layout {
	return Layout{graph.NodeWidth, graph.NodeHeaderH, graph.PortRowH, graph.NodePadding, graph.PortRadius}
}

// Curve gives graph.CurveOffset as max(Min, |dx| * K), measured from the core
// function, for the canvas code shared with the GoTTH app.
type Curve struct {
	Min float64 `json:"min"`
	K   float64 `json:"k"`
}

func (s *GraphService) Curve() Curve {
	return Curve{Min: graph.CurveOffset(0, 0), K: graph.CurveOffset(0, 1e6) / 1e6}
}

func (s *GraphService) LoadPrefs() GraphPrefs {
	p := s.prefs.Load()
	if s.bench {
		p.Size = "large"
	}
	return p
}

// SavePrefs stores the size and theme. The web target keeps nothing: the
// server is shared by every browser.
func (s *GraphService) SavePrefs(size, theme string) error {
	if s.plat.Target() != "desktop" {
		return nil
	}
	return s.prefs.Update(func(p *GraphPrefs) { p.Size, p.Theme = size, theme })
}

func (s *GraphService) noteWindowSize(w, h int) {
	_ = s.prefs.Update(func(p *GraphPrefs) { p.WindowWidth, p.WindowHeight = w, h })
}

// GraphView is the topology plus each node's drawn height (Node.Height).
type GraphView struct {
	Graph   graph.Graph `json:"graph"`
	Heights []float64   `json:"heights"`
}

func (s *GraphService) Graph(ctx context.Context, size string) (GraphView, error) {
	if s.bench {
		size = graph.SizeLarge
	}
	g, err := s.gs.Graph(ctx, size)
	if err != nil {
		return GraphView{}, err
	}
	h := make([]float64, len(g.Nodes))
	for i, n := range g.Nodes {
		h[i] = n.Height()
	}
	return GraphView{Graph: g, Heights: h}, nil
}

// DetailView is a Detail plus its display strings, formatted by core.
type DetailView struct {
	Detail      graph.Detail `json:"detail"`
	CookText    string       `json:"cookText"`
	UpdatedText string       `json:"updatedText"`
}

func view(d graph.Detail) DetailView {
	v := DetailView{Detail: d, CookText: graph.FormatCookMs(d.CookMs),
		UpdatedText: d.Updated.Local().Format("2006-01-02 15:04")}
	return v
}

func (s *GraphService) Detail(ctx context.Context, id int64) (DetailView, error) {
	d, err := s.gs.Detail(ctx, id)
	if err != nil {
		return DetailView{}, err
	}
	return view(d), nil
}

// UpdateResult is either the new detail or the field errors.
type UpdateResult struct {
	OK     bool              `json:"ok"`
	Detail DetailView        `json:"detail"`
	Errors []core.FieldError `json:"errors"`
}

func (s *GraphService) Update(ctx context.Context, e graph.Edit) (UpdateResult, error) {
	d, err := s.gs.Update(ctx, e)
	if err != nil {
		var ve *core.ValidationError
		if errors.As(err, &ve) {
			return UpdateResult{Errors: ve.Errors}, nil
		}
		return UpdateResult{}, err
	}
	return UpdateResult{OK: true, Detail: view(d)}, nil
}

// EmitMetric forwards a bench metric line to stdout through core.EmitMetric.
func (s *GraphService) EmitMetric(event string, fieldsJSON string) {
	var fields map[string]any
	if err := json.Unmarshal([]byte(fieldsJSON), &fields); err != nil {
		fields = map[string]any{"raw": fieldsJSON}
	}
	core.EmitMetric(event, fields)
}

// Quit ends the desktop app (bench "done").
func (s *GraphService) Quit() { s.plat.Quit() }

type platform interface {
	Target() string
	Quit()
}
