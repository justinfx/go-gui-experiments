package graphgotth

import (
	"context"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"gguix/core"
	"gguix/core/graph"
)

func TestCurveMatchesCore(t *testing.T) {
	c := Curve()
	for _, d := range []float64{0, 10, 120, 500, 3000} {
		if got, want := max(c.Min, d*c.K), graph.CurveOffset(0, d); got != want {
			t.Fatalf("d=%v got %v want %v", d, got, want)
		}
	}
}

func TestToDTO(t *testing.T) {
	g, _ := graph.NewMemory(graph.Options{Seed: 1}).Graph(context.Background(), graph.SizeSmall)
	d := ToDTO(g)
	if len(d.Nodes) != 40 || len(d.Edges) != 48 {
		t.Fatalf("%d nodes %d edges", len(d.Nodes), len(d.Edges))
	}
	for i, n := range g.Nodes {
		dn := d.Nodes[i]
		if dn.W != n.Width() || dn.H != n.Height() {
			t.Fatal("size")
		}
		for j := range n.Inputs {
			if _, y := n.InputPos(j); dn.In[j].DY != y-n.Y {
				t.Fatal("input pos")
			}
		}
		for j := range n.Outputs {
			if _, y := n.OutputPos(j); dn.Out[j].DY != y-n.Y {
				t.Fatal("output pos")
			}
		}
	}
}

type memPrefs struct{ p core.Prefs }

func (m *memPrefs) Load() (core.Prefs, error) { return core.DefaultPrefs(), nil }
func (m *memPrefs) Save(p core.Prefs) error   { m.p = p; return nil }

func TestSaveValidationAndSuccess(t *testing.T) {
	s := New(Options{Svc: graph.NewMemory(graph.Options{Seed: 1}), Prefs: &memPrefs{}})
	h := s.Handler()
	r := httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest("GET", "/panel/1", nil))
	if r.Code != 200 || r.Header().Get("X-Node-Id") != "1" {
		t.Fatal(r.Code)
	}
	post := func(title string) *httptest.ResponseRecorder {
		f := url.Values{"title": {title}, "status": {"ok"}, "notes": {""}}
		req := httptest.NewRequest("POST", "/panel/1", strings.NewReader(f.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
	w := post("")
	if !strings.Contains(w.Body.String(), "Title is required.") || !strings.Contains(w.Body.String(), `data-dirty="true"`) {
		t.Fatal("validation error not shown")
	}
	w = post("New title")
	if w.Header().Get("X-Node-Title") != "New%20title" || !strings.Contains(w.Body.String(), `data-saved="true"`) {
		t.Fatal("save reply")
	}
}

func TestEditFromFormBoolLastWins(t *testing.T) {
	d := graph.Detail{Params: []graph.Param{{Name: "on", Type: graph.ParamBool}}}
	e := EditFromForm(1, d, map[string][]string{"p:on": {"false", "true"}, "title": {"x"}})
	if e.Params["on"] != "true" || e.Title != "x" {
		t.Fatal(e)
	}
}
