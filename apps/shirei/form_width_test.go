package main

import (
	"testing"

	. "go.hasen.dev/shirei"
)

func (h *harness) frameAt(w, hgt float32) {
	GetHost().WindowSize = Vec2{w, hgt}
	GetInputState().MousePoint = Vec2{-1000, -1000}
	GetFrameInput().Mouse = 0
	GetFrameInput().Key = 0
	GetFrameInput().Scroll = Vec2{}
	GetFrameInput().Motion = Vec2{}
	RunFrameFn(h.a.frame)
}

// The form's text inputs must track the panel width when it grows and shrinks.
func TestFormInputsTrackPanelWidth(t *testing.T) {
	h := newHarness(t, 0)
	selectRow(h, 0)
	width := func(w float32) float32 {
		for i := 0; i < 6; i++ {
			h.frameAt(w, 800)
		}
		n, ok := QueryContainer("form-name")
		m, ok2 := QueryContainer("form-notes")
		if !ok || !ok2 {
			t.Fatal("no form-name/form-notes")
		}
		if d := n.Bounds.Size[0] - m.Bounds.Size[0]; d > 1 || d < -1 {
			t.Fatalf("name %v and notes %v widths differ", n.Bounds.Size[0], m.Bounds.Size[0])
		}
		return n.Bounds.Size[0]
	}
	narrow := width(1100)
	wide := width(2000)
	back := width(1100)
	t.Logf("narrow %v wide %v back %v", narrow, wide, back)
	if wide <= narrow+50 {
		t.Fatalf("input did not grow: %v -> %v", narrow, wide)
	}
	if back > narrow+1 {
		t.Fatalf("input did not shrink back: narrow %v, after wide %v", narrow, back)
	}
}
