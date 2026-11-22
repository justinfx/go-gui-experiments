// Package graph is the shared backend for the GGUIX node graph test: a
// generated, deterministic node graph (a layered DAG of compositing-style
// operators), per-node details with simulated latency, and validated edits.
//
// The topology (nodes, ports, edges, positions) is fetched once with Graph.
// Details are fetched per node with Detail, and edited with Update. Graph,
// Detail and Update each add the configured latency once, like the item
// service, so a UI must handle slow replies.
//
// Everything here is pure Go and builds for GOOS=js GOARCH=wasm.
package graph

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"gguix/core"
)

// Sizes accepted by Graph.
const (
	SizeSmall = "small" // 40 nodes, for the look
	SizeLarge = "large" // 5,000 nodes, for scale
)

// NodeCount returns the node count for a size, or 0 for an unknown size.
func NodeCount(size string) int {
	switch size {
	case SizeSmall:
		return 40
	case SizeLarge:
		return 5000
	}
	return 0
}

// Layout constants, in graph units (1 unit = 1 px at zoom 1).
const (
	NodeWidth   = 180.0
	NodeHeaderH = 28.0 // title bar height
	PortRowH    = 22.0 // one port row
	NodePadding = 8.0  // below the last port row
	PortRadius  = 5.0
)

// NodeHeight returns the drawn height of a node with n port rows.
func NodeHeight(inputs, outputs int) float64 {
	return NodeHeaderH + float64(max(inputs, outputs, 1))*PortRowH + NodePadding
}

// PortY returns the y offset of port row i from the node's top edge.
func PortY(i int) float64 { return NodeHeaderH + (float64(i)+0.5)*PortRowH }

// Status is a node's processing state.
type Status string

const (
	StatusOK       Status = "ok"
	StatusStale    Status = "stale"
	StatusError    Status = "error"
	StatusDisabled Status = "disabled"
)

// AllStatuses in display order.
var AllStatuses = []Status{StatusOK, StatusStale, StatusError, StatusDisabled}

// Port is a named, typed input or output.
type Port struct {
	Name string `json:"name"`
	Type string `json:"type"` // "image", "mask", "number"
}

// Node is the topology record: everything needed to draw it.
type Node struct {
	ID      int64   `json:"id"`
	Kind    string  `json:"kind"`
	Title   string  `json:"title"`
	X       float64 `json:"x"` // top-left, graph units
	Y       float64 `json:"y"`
	Inputs  []Port  `json:"inputs"`
	Outputs []Port  `json:"outputs"`
	Status  Status  `json:"status"`
}

// Width and Height of the node's drawn box.
func (n Node) Width() float64  { return NodeWidth }
func (n Node) Height() float64 { return NodeHeight(len(n.Inputs), len(n.Outputs)) }

// InputPos and OutputPos return a port's center in graph units: inputs on
// the left edge, outputs on the right edge.
func (n Node) InputPos(i int) (x, y float64)  { return n.X, n.Y + PortY(i) }
func (n Node) OutputPos(i int) (x, y float64) { return n.X + NodeWidth, n.Y + PortY(i) }

// Edge connects an output port to an input port.
type Edge struct {
	ID       int64  `json:"id"`
	From     int64  `json:"from"`
	FromPort int    `json:"fromPort"`
	To       int64  `json:"to"`
	ToPort   int    `json:"toPort"`
	Type     string `json:"type"` // the port type it carries
}

// Graph is the whole topology.
type Graph struct {
	Size  string `json:"size"`
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
	// Bounds of all nodes, graph units.
	MinX, MinY, MaxX, MaxY float64
}

// Edge link curve: a cubic bezier from (x1,y1) to (x2,y2) with control
// points offset horizontally by CurveOffset(x1, x2).
func CurveOffset(x1, x2 float64) float64 {
	return max(60, math.Abs(x2-x1)*0.5)
}

// ParamType is the editor control a parameter needs.
type ParamType string

const (
	ParamFloat  ParamType = "float"  // slider or numeric field, Min..Max
	ParamInt    ParamType = "int"    // integer field, Min..Max
	ParamBool   ParamType = "bool"   // checkbox
	ParamEnum   ParamType = "enum"   // dropdown of Options
	ParamString ParamType = "string" // single-line text
)

// Param is one editable parameter. Value is always a string so every UI
// edits the same text; ValidateParam parses it.
type Param struct {
	Name    string    `json:"name"`
	Type    ParamType `json:"type"`
	Value   string    `json:"value"`
	Min     float64   `json:"min,omitempty"`
	Max     float64   `json:"max,omitempty"`
	Options []string  `json:"options,omitempty"`
}

// Detail is what the properties view shows for one node.
type Detail struct {
	Node
	Params     []Param   `json:"params"`
	Upstream   int       `json:"upstream"`   // nodes feeding this one, transitively
	Downstream int       `json:"downstream"` // nodes fed by this one, transitively
	CookMs     float64   `json:"cookMs"`     // simulated last processing time
	Notes      string    `json:"notes"`
	Updated    time.Time `json:"updated"`
}

// Edit is the request Update takes: a new title, status and param values,
// matched by name. Params not listed keep their values.
type Edit struct {
	ID     int64             `json:"id"`
	Title  string            `json:"title"`
	Status Status            `json:"status"`
	Params map[string]string `json:"params"`
	Notes  string            `json:"notes"`
}

// Service is the graph backend. Every method adds the configured latency.
type Service interface {
	Graph(ctx context.Context, size string) (Graph, error)
	Detail(ctx context.Context, id int64) (Detail, error)
	Update(ctx context.Context, e Edit) (Detail, error)
}

// ErrNotFound is returned for an unknown node id.
var ErrNotFound = errors.New("node not found")

// Validate checks an edit against a node's current detail and returns a
// *core.ValidationError (field names: "title", "status", "notes",
// "param:<name>") or nil.
func Validate(d Detail, e Edit) error {
	var errs []core.FieldError
	t := strings.TrimSpace(e.Title)
	switch {
	case t == "":
		errs = append(errs, core.FieldError{Field: "title", Message: "Title is required."})
	case len([]rune(t)) > 40:
		errs = append(errs, core.FieldError{Field: "title", Message: "Title must be 40 characters or fewer."})
	}
	if e.Status != "" && !validStatus(e.Status) {
		errs = append(errs, core.FieldError{Field: "status", Message: "Unknown status."})
	}
	if len([]rune(e.Notes)) > 500 {
		errs = append(errs, core.FieldError{Field: "notes", Message: "Notes must be 500 characters or fewer."})
	}
	for _, p := range d.Params {
		v, ok := e.Params[p.Name]
		if !ok {
			continue
		}
		if msg := ValidateParam(p, v); msg != "" {
			errs = append(errs, core.FieldError{Field: "param:" + p.Name, Message: msg})
		}
	}
	for name := range e.Params {
		if !hasParam(d.Params, name) {
			errs = append(errs, core.FieldError{Field: "param:" + name, Message: "Unknown parameter."})
		}
	}
	if len(errs) > 0 {
		return &core.ValidationError{Errors: errs}
	}
	return nil
}

// ValidateParam returns "" if v is a valid value for p, else a message.
func ValidateParam(p Param, v string) string {
	v = strings.TrimSpace(v)
	switch p.Type {
	case ParamFloat:
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return "Enter a number."
		}
		if f < p.Min || f > p.Max {
			return fmt.Sprintf("Must be between %s and %s.", FormatFloat(p.Min), FormatFloat(p.Max))
		}
	case ParamInt:
		n, err := strconv.Atoi(v)
		if err != nil {
			return "Enter a whole number."
		}
		if float64(n) < p.Min || float64(n) > p.Max {
			return fmt.Sprintf("Must be between %d and %d.", int(p.Min), int(p.Max))
		}
	case ParamBool:
		if v != "true" && v != "false" {
			return "Must be true or false."
		}
	case ParamEnum:
		for _, o := range p.Options {
			if o == v {
				return ""
			}
		}
		return "Choose one of the options."
	case ParamString:
		if len([]rune(v)) > 80 {
			return "Must be 80 characters or fewer."
		}
	}
	return ""
}

// FormatFloat formats a float param value the same way in every UI.
func FormatFloat(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

// FormatCookMs formats Detail.CookMs, e.g. "12.4 ms".
func FormatCookMs(ms float64) string { return strconv.FormatFloat(ms, 'f', 1, 64) + " ms" }

func validStatus(s Status) bool {
	for _, a := range AllStatuses {
		if a == s {
			return true
		}
	}
	return false
}

func hasParam(ps []Param, name string) bool {
	for _, p := range ps {
		if p.Name == name {
			return true
		}
	}
	return false
}
