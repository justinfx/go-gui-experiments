package graph

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"
)

// Options configure the in-process service.
type Options struct {
	Latency time.Duration // added once per Graph, Detail and Update call
	Seed    uint64
}

// DefaultOptions: 50 ms latency, seed 1. GGUIX_LATENCY_MS overrides the
// latency, as for the item service.
func DefaultOptions() Options {
	o := Options{Latency: 50 * time.Millisecond, Seed: 1}
	if n, err := strconv.Atoi(os.Getenv("GGUIX_LATENCY_MS")); err == nil && n >= 0 {
		o.Latency = time.Duration(n) * time.Millisecond
	}
	return o
}

// ID ranges keep the two graphs apart: small 1..40, large 100001..105000.
const largeBase = 100000

type kindSpec struct {
	in, out []Port
	params  func(r *rng) []Param
}

var kinds = []string{"Read", "Transform", "Grade", "Blur", "Keyer", "Merge", "Switch", "Write"}

var specs = map[string]kindSpec{
	"Read": {out: []Port{{"out", "image"}}, params: func(r *rng) []Param {
		return []Param{
			{Name: "file", Type: ParamString, Value: fmt.Sprintf("plates/sh%03d/plate.####.exr", r.intn(400)+10)},
			{Name: "colorspace", Type: ParamEnum, Value: pick(r, "ACEScg", "sRGB", "linear", "ACEScg"), Options: []string{"ACEScg", "sRGB", "linear"}},
			{Name: "first frame", Type: ParamInt, Value: strconv.Itoa(1001), Min: 0, Max: 100000},
			{Name: "last frame", Type: ParamInt, Value: strconv.Itoa(1001 + 24 + r.intn(200)), Min: 0, Max: 100000},
		}
	}},
	"Write": {in: []Port{{"in", "image"}}, params: func(r *rng) []Param {
		return []Param{
			{Name: "file", Type: ParamString, Value: fmt.Sprintf("renders/comp_v%03d.####.exr", r.intn(40)+1)},
			{Name: "format", Type: ParamEnum, Value: pick(r, "exr", "png", "tiff"), Options: []string{"exr", "png", "tiff"}},
			{Name: "quality", Type: ParamInt, Value: strconv.Itoa(80 + r.intn(21)), Min: 1, Max: 100},
		}
	}},
	"Merge": {in: []Port{{"A", "image"}, {"B", "image"}, {"mask", "mask"}}, out: []Port{{"out", "image"}}, params: func(r *rng) []Param {
		return []Param{
			{Name: "operation", Type: ParamEnum, Value: pick(r, "over", "plus", "multiply", "screen"), Options: []string{"over", "plus", "multiply", "screen"}},
			{Name: "mix", Type: ParamFloat, Value: frac(r, 0, 1), Min: 0, Max: 1},
		}
	}},
	"Grade": {in: []Port{{"in", "image"}, {"mask", "mask"}}, out: []Port{{"out", "image"}}, params: func(r *rng) []Param {
		return []Param{
			{Name: "gain", Type: ParamFloat, Value: frac(r, 0.5, 2), Min: 0, Max: 4},
			{Name: "gamma", Type: ParamFloat, Value: frac(r, 0.6, 1.6), Min: 0.2, Max: 5},
			{Name: "lift", Type: ParamFloat, Value: frac(r, -0.1, 0.1), Min: -1, Max: 1},
			{Name: "clamp", Type: ParamBool, Value: pick(r, "true", "false")},
		}
	}},
	"Blur": {in: []Port{{"in", "image"}, {"mask", "mask"}}, out: []Port{{"out", "image"}}, params: func(r *rng) []Param {
		return []Param{
			{Name: "size", Type: ParamFloat, Value: frac(r, 0, 40), Min: 0, Max: 200},
			{Name: "filter", Type: ParamEnum, Value: pick(r, "gaussian", "box", "triangle"), Options: []string{"gaussian", "box", "triangle"}},
			{Name: "quality", Type: ParamInt, Value: strconv.Itoa(1 + r.intn(15)), Min: 1, Max: 15},
		}
	}},
	"Transform": {in: []Port{{"in", "image"}}, out: []Port{{"out", "image"}}, params: func(r *rng) []Param {
		return []Param{
			{Name: "translate x", Type: ParamFloat, Value: frac(r, -200, 200), Min: -10000, Max: 10000},
			{Name: "translate y", Type: ParamFloat, Value: frac(r, -200, 200), Min: -10000, Max: 10000},
			{Name: "rotate", Type: ParamFloat, Value: frac(r, -45, 45), Min: -360, Max: 360},
			{Name: "scale", Type: ParamFloat, Value: frac(r, 0.5, 2), Min: 0.01, Max: 100},
		}
	}},
	"Keyer": {in: []Port{{"in", "image"}}, out: []Port{{"out", "image"}, {"matte", "mask"}}, params: func(r *rng) []Param {
		return []Param{
			{Name: "channel", Type: ParamEnum, Value: pick(r, "luminance", "green", "blue"), Options: []string{"luminance", "green", "blue"}},
			{Name: "low", Type: ParamFloat, Value: frac(r, 0, 0.3), Min: 0, Max: 1},
			{Name: "high", Type: ParamFloat, Value: frac(r, 0.7, 1), Min: 0, Max: 1},
			{Name: "invert", Type: ParamBool, Value: pick(r, "false", "true")},
		}
	}},
	"Switch": {in: []Port{{"0", "image"}, {"1", "image"}}, out: []Port{{"out", "image"}}, params: func(r *rng) []Param {
		return []Param{{Name: "which", Type: ParamInt, Value: strconv.Itoa(r.intn(2)), Min: 0, Max: 1}}
	}},
}

// Memory is the in-process Service.
type Memory struct {
	opts Options

	mu     sync.Mutex
	graphs map[string]*built
	edits  map[int64]Edit // applied edits by node id
	upd    map[int64]time.Time
}

type built struct {
	g      Graph
	index  map[int64]int     // node id -> index
	ins    map[int64][]int64 // upstream neighbor ids
	outs   map[int64][]int64
	params map[int64][]Param // generated defaults
}

// NewMemory returns the in-process service.
func NewMemory(o Options) *Memory {
	return &Memory{opts: o, graphs: map[string]*built{}, edits: map[int64]Edit{}, upd: map[int64]time.Time{}}
}

func (m *Memory) sleep(ctx context.Context) error {
	if m.opts.Latency <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(m.opts.Latency)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Graph returns the whole topology for size, with edited titles and statuses.
func (m *Memory) Graph(ctx context.Context, size string) (Graph, error) {
	if NodeCount(size) == 0 {
		return Graph{}, fmt.Errorf("unknown graph size %q", size)
	}
	m.mu.Lock()
	b := m.buildLocked(size)
	g := b.g
	g.Nodes = append([]Node(nil), b.g.Nodes...)
	for i := range g.Nodes {
		if e, ok := m.edits[g.Nodes[i].ID]; ok {
			g.Nodes[i].Title = e.Title
			g.Nodes[i].Status = e.Status
		}
	}
	g.Edges = append([]Edge(nil), b.g.Edges...)
	m.mu.Unlock()
	return g, m.sleep(ctx)
}

// Detail returns one node's details.
func (m *Memory) Detail(ctx context.Context, id int64) (Detail, error) {
	m.mu.Lock()
	d, err := m.detailLocked(id)
	m.mu.Unlock()
	if err != nil {
		return Detail{}, err
	}
	return d, m.sleep(ctx)
}

// Update validates and applies an edit, returning the new details.
func (m *Memory) Update(ctx context.Context, e Edit) (Detail, error) {
	m.mu.Lock()
	d, err := m.detailLocked(e.ID)
	if err == nil {
		if e.Status == "" {
			e.Status = d.Status
		}
		err = Validate(d, e)
	}
	if err == nil {
		merged := Edit{ID: e.ID, Title: trim(e.Title), Status: e.Status, Notes: e.Notes, Params: map[string]string{}}
		if prev, ok := m.edits[e.ID]; ok {
			for k, v := range prev.Params {
				merged.Params[k] = v
			}
		}
		for k, v := range e.Params {
			merged.Params[k] = trim(v)
		}
		m.edits[e.ID] = merged
		m.upd[e.ID] = time.Now().UTC().Truncate(time.Second)
		d, err = m.detailLocked(e.ID)
	}
	m.mu.Unlock()
	if err != nil {
		return Detail{}, err
	}
	return d, m.sleep(ctx)
}

func sizeOf(id int64) string {
	switch {
	case id >= 1 && id <= int64(NodeCount(SizeSmall)):
		return SizeSmall
	case id > largeBase && id <= largeBase+int64(NodeCount(SizeLarge)):
		return SizeLarge
	}
	return ""
}

func (m *Memory) detailLocked(id int64) (Detail, error) {
	size := sizeOf(id)
	if size == "" {
		return Detail{}, ErrNotFound
	}
	b := m.buildLocked(size)
	n := b.g.Nodes[b.index[id]]
	params := append([]Param(nil), b.params[id]...)
	notes := ""
	updated := baseTime.Add(time.Duration(id%5000) * time.Minute)
	if e, ok := m.edits[id]; ok {
		n.Title, n.Status, notes = e.Title, e.Status, e.Notes
		for i := range params {
			if v, ok := e.Params[params[i].Name]; ok {
				params[i].Value = v
			}
		}
		updated = m.upd[id]
	}
	r := newRNG(uint64(id)*7919 + m.opts.Seed)
	return Detail{
		Node:       n,
		Params:     params,
		Upstream:   reach(id, b.ins),
		Downstream: reach(id, b.outs),
		CookMs:     float64(int(r.float()*4000)) / 10,
		Notes:      notes,
		Updated:    updated,
	}, nil
}

var baseTime = time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)

func reach(id int64, adj map[int64][]int64) int {
	seen := map[int64]bool{id: true}
	stack := []int64{id}
	for len(stack) > 0 {
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, w := range adj[v] {
			if !seen[w] {
				seen[w] = true
				stack = append(stack, w)
			}
		}
	}
	return len(seen) - 1
}

// buildLocked generates the graph for size once: a layered DAG laid out in
// columns, Reads in the first column and Writes in the last, links mostly
// between nearby rows of the previous one to three columns.
func (m *Memory) buildLocked(size string) *built {
	if b, ok := m.graphs[size]; ok {
		return b
	}
	n := NodeCount(size)
	base := int64(0)
	if size == SizeLarge {
		base = largeBase
	}
	cols := 8
	if size == SizeLarge {
		cols = 50
	}
	rows := (n + cols - 1) / cols
	const colW, rowH = 280.0, 150.0
	r := newRNG(m.opts.Seed*1_000_003 + uint64(n))
	b := &built{index: map[int64]int{}, ins: map[int64][]int64{}, outs: map[int64][]int64{}, params: map[int64][]Param{}}
	g := Graph{Size: size}
	counters := map[string]int{}
	grid := make([][]int, cols) // node indexes per column, by row
	for i := 0; i < n; i++ {
		col, row := i/rows, i%rows
		kind := kinds[1+r.intn(len(kinds)-2)]
		switch {
		case col == 0:
			kind = "Read"
		case col == cols-1:
			kind = "Write"
		}
		counters[kind]++
		sp := specs[kind]
		id := base + int64(i) + 1
		st := StatusOK
		switch v := r.intn(100); {
		case v < 4:
			st = StatusError
		case v < 12:
			st = StatusStale
		case v < 15:
			st = StatusDisabled
		}
		jx, jy := r.float()*40-20, r.float()*30-15
		g.Nodes = append(g.Nodes, Node{
			ID: id, Kind: kind, Title: kind + strconv.Itoa(counters[kind]),
			X: float64(col)*colW + jx, Y: float64(row)*rowH + jy,
			Inputs: sp.in, Outputs: sp.out, Status: st,
		})
		b.index[id] = i
		b.params[id] = sp.params(newRNG(uint64(id)*31 + m.opts.Seed))
		grid[col] = append(grid[col], i)
	}
	// Links.
	var eid int64
	for i := range g.Nodes {
		nd := g.Nodes[i]
		col, row := i/rows, i%rows
		if col == 0 {
			continue
		}
		for pi, p := range nd.Inputs {
			if pi > 0 && r.intn(100) < 35 { // optional extra inputs
				continue
			}
			var cands []int
			for back := 1; back <= 3 && col-back >= 0; back++ {
				for _, j := range grid[col-back] {
					if d := j%rows - row; d >= -4 && d <= 4 && outPort(g.Nodes[j], p.Type) >= 0 {
						cands = append(cands, j)
					}
				}
			}
			if len(cands) == 0 {
				continue
			}
			j := cands[r.intn(len(cands))]
			src := g.Nodes[j]
			eid++
			g.Edges = append(g.Edges, Edge{ID: base + eid, From: src.ID, FromPort: outPort(src, p.Type), To: nd.ID, ToPort: pi, Type: p.Type})
			b.ins[nd.ID] = append(b.ins[nd.ID], src.ID)
			b.outs[src.ID] = append(b.outs[src.ID], nd.ID)
		}
	}
	g.MinX, g.MinY = g.Nodes[0].X, g.Nodes[0].Y
	g.MaxX, g.MaxY = g.MinX, g.MinY
	for _, nd := range g.Nodes {
		g.MinX, g.MinY = min(g.MinX, nd.X), min(g.MinY, nd.Y)
		g.MaxX, g.MaxY = max(g.MaxX, nd.X+nd.Width()), max(g.MaxY, nd.Y+nd.Height())
	}
	b.g = g
	m.graphs[size] = b
	return b
}

func outPort(n Node, typ string) int {
	for i, p := range n.Outputs {
		if p.Type == typ {
			return i
		}
	}
	return -1
}

type rng struct{ s uint64 }

func newRNG(seed uint64) *rng { return &rng{s: seed} }

func (r *rng) next() uint64 { // splitmix64
	r.s += 0x9e3779b97f4a7c15
	z := r.s
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}
func (r *rng) intn(n int) int { return int(r.next() % uint64(n)) }
func (r *rng) float() float64 { return float64(r.next()>>11) / (1 << 53) }

func pick(r *rng, opts ...string) string { return opts[r.intn(len(opts))] }

func frac(r *rng, lo, hi float64) string {
	v := lo + r.float()*(hi-lo)
	return FormatFloat(float64(int(v*100)) / 100)
}

func trim(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t') {
		s = s[:len(s)-1]
	}
	return s
}
