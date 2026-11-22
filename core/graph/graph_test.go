package graph

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"

	"gguix/core"
)

func TestGraphShapeAndAPI(t *testing.T) {
	ctx := context.Background()
	m := NewMemory(Options{Seed: 1})
	for _, size := range []string{SizeSmall, SizeLarge} {
		g, err := m.Graph(ctx, size)
		if err != nil {
			t.Fatal(err)
		}
		if len(g.Nodes) != NodeCount(size) {
			t.Fatalf("%s: %d nodes", size, len(g.Nodes))
		}
		ids := map[int64]Node{}
		for _, n := range g.Nodes {
			ids[n.ID] = n
		}
		for _, e := range g.Edges {
			f, ok1 := ids[e.From]
			to, ok2 := ids[e.To]
			if !ok1 || !ok2 || f.Outputs[e.FromPort].Type != e.Type || to.Inputs[e.ToPort].Type != e.Type || f.X >= to.X {
				t.Fatalf("%s: bad edge %+v", size, e)
			}
		}
		t.Logf("%s: %d nodes, %d edges, bounds %.0fx%.0f", size, len(g.Nodes), len(g.Edges), g.MaxX-g.MinX, g.MaxY-g.MinY)
	}
	// Same seed, same graph.
	a, _ := NewMemory(Options{Seed: 1}).Graph(ctx, SizeLarge)
	b, _ := m.Graph(ctx, SizeLarge)
	if len(a.Edges) != len(b.Edges) || a.Nodes[4321].Title != b.Nodes[4321].Title {
		t.Fatal("not deterministic")
	}

	srv := httptest.NewServer(Handler(m))
	defer srv.Close()
	c := NewClient(srv.URL)
	d, err := c.Detail(ctx, 7)
	if err != nil || d.ID != 7 || len(d.Params) == 0 {
		t.Fatalf("detail: %+v %v", d, err)
	}
	if _, err := c.Detail(ctx, 99); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want not found, got %v", err)
	}
	p := d.Params[0]
	bad := map[string]string{p.Name: "nope"}
	if p.Type == ParamString || p.Type == ParamEnum {
		bad = map[string]string{"no such param": "1"}
	}
	_, err = c.Update(ctx, Edit{ID: 7, Title: "", Params: bad})
	var ve *core.ValidationError
	if !errors.As(err, &ve) || len(ve.Errors) != 2 {
		t.Fatalf("want 2 validation errors, got %v", err)
	}
	d2, err := c.Update(ctx, Edit{ID: 7, Title: "Hero grade", Status: StatusStale, Notes: "x"})
	if err != nil || d2.Title != "Hero grade" || d2.Status != StatusStale {
		t.Fatalf("update: %+v %v", d2, err)
	}
	g, _ := c.Graph(ctx, SizeSmall)
	if g.Nodes[6].Title != "Hero grade" {
		t.Fatal("edit not reflected in graph")
	}
}
