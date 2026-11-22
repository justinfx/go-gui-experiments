package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"gguix/core/graph"
)

func pt(v float32) core.Length { return core.Pt(core.Points(v)) }

// rootView builds the window: toolbar, canvas and properties side by side,
// status bar, and the discard dialog.
func rootView(a *app) func(cx *core.Scope) core.Node {
	return func(cx *core.Scope) core.Node {
		a.bind(cx)
		colors := ui.ColorsOf(cx)
		cx.SetAppearance(appearanceOf(a.themeSel))
		cx.OnQuit(func(context.Context) { a.flushPrefs() })
		a.installPlatform(cx)

		cx.OnKey("escape", func() {
			if a.confirmOpen {
				a.confirmAnswer(false)
				return
			}
			a.requestSelect(0)
		})
		cx.OnKey("f", a.fitView)

		if a.bench {
			startBench(cx, a)
		} else {
			a.loadGraph(a.size, a.launchSelect)
		}

		main := base.ResizablePanelGroup{
			Axis:  base.Horizontal,
			Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: pt(0)},
			Panels: []base.ResizablePanel{
				{MinSize: 400, TestID: "canvas-panel", Style: core.Style{MinWidth: pt(0)}, Children: []core.Node{canvasView(cx, a)}},
				{Size: func() core.Points { return 384 }, MinSize: 300, TestID: "props-panel", Children: []core.Node{propsView(cx, a)}},
			},
		}
		return core.View{
			Style: core.Style{FlexGrow: 1, FlexShrink: 1, Direction: core.Column, MinHeight: pt(0)},
			StyleFunc: func() core.Style {
				return core.Style{Background: colors.Background(), Color: colors.Text(), FontSize: 13}
			},
			Children: []core.Node{
				toolbarView(cx, a),
				core.View{Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: pt(0), Direction: core.Column}, Children: []core.Node{main}},
				statusBar(cx, a),
				confirmDialog(cx, a),
			},
		}
	}
}

func options(list []string) []ui.Option[string] {
	out := []ui.Option[string]{}
	for _, s := range list {
		out = append(out, ui.Option[string]{Value: s, Label: s})
	}
	return out
}

func toolbarView(cx *core.Scope, a *app) core.Node {
	colors := ui.ColorsOf(cx)
	size := ui.Select[string]{
		Options: options(sizeChoices), TestID: "size", Label: "Graph size",
		Value: func() string {
			a.rGraph.Watch()
			if a.size == graph.SizeSmall {
				return "Small"
			}
			return "Large"
		},
		OnChange: func(s string) {
			if s == "Small" {
				a.requestSize(graph.SizeSmall)
			} else {
				a.requestSize(graph.SizeLarge)
			}
			a.rGraph.Bump() // keep the dropdown on the model's size if Cancel
		},
		Style: core.Style{Width: pt(110), FlexShrink: 0},
	}
	find := ui.Input{
		Placeholder: "Find node", Label: "Find node", TestID: "find",
		Value:    func() string { a.rStat.Watch(); return a.find },
		OnChange: func(s string) { a.find = s },
		OnSubmit: func(s string) { a.find = s; a.findNode(s) },
		Style:    core.Style{Width: pt(200), FlexShrink: 0},
	}
	theme := ui.Select[string]{
		Options: options(themeChoices), TestID: "theme", Label: "Theme",
		Value:    func() string { a.rStat.Watch(); return a.themeSel },
		OnChange: a.setTheme,
		Style:    core.Style{Width: pt(110), FlexShrink: 0},
	}
	return core.View{
		TestID: "toolbar",
		Style:  core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, Padding: core.Symmetric(8, 12), FlexShrink: 0},
		StyleFunc: func() core.Style {
			return core.Style{Borders: core.Edges{Bottom: 1}, BorderColor: colors.Border()}
		},
		Children: []core.Node{
			size,
			ui.Button{Text: "Fit", TestID: "fit", Variant: ui.ButtonSecondary, OnPress: a.fitView},
			core.Text{TestID: "zoom", ContentFunc: func() string { a.rStat.Watch(); return zoomText(a.vp.Zoom) },
				Style: core.Style{Width: pt(44), FlexShrink: 0, TextAlign: core.TextAlignEnd}},
			find,
			core.View{Style: core.Style{FlexGrow: 1}},
			theme,
		},
	}
}

func statusBar(cx *core.Scope, a *app) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		TestID: "statusbar",
		Style:  core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Padding: core.Symmetric(4, 12), FlexShrink: 0, MinHeight: pt(28)},
		StyleFunc: func() core.Style {
			return core.Style{Borders: core.Edges{Top: 1}, BorderColor: colors.Border()}
		},
		Children: []core.Node{core.Text{TestID: "status-text", MaxLines: 1, Style: core.Style{FontSize: 12, MinWidth: pt(0), FlexShrink: 1},
			StyleFunc: ui.Colored(colors.Muted), ContentFunc: func() string { a.rStat.Watch(); return a.statusText() }}},
	}
}

func confirmDialog(cx *core.Scope, a *app) core.Node {
	return core.View{Style: core.Style{Position: core.Absolute, Width: pt(0), Height: pt(0)}, Children: []core.Node{
		ui.AlertDialog{
			TestID:       "confirm",
			Open:         func() bool { a.rDlg.Watch(); return a.confirmOpen },
			OnOpenChange: func(open bool, _ base.Reason) {},
			Title:        "Discard unsaved changes?",
			Actions: []ui.AlertAction{
				{Text: "Cancel", Variant: ui.ButtonSecondary, TestID: "confirm-cancel", OnPress: func() { a.confirmAnswer(false) }},
				{Text: "Discard", TestID: "confirm-discard", OnPress: func() { a.confirmAnswer(true) }},
			},
		},
	}}
}

// ---- properties panel ---------------------------------------------------------

func propsView(cx *core.Scope, a *app) core.Node {
	colors := ui.ColorsOf(cx)
	muted := ui.Colored(colors.Muted)

	errNode := func(field string) core.Node {
		return core.Show{
			When: func() bool { a.rForm.Watch(); return a.f.errs[field] != "" },
			Then: func(*core.Scope) core.Node {
				return core.Text{ContentFunc: func() string { a.rForm.Watch(); return a.f.errs[field] }, TestID: "err-" + field,
					Style: core.Style{FontSize: 12}, StyleFunc: ui.Colored(colors.Danger)}
			},
		}
	}
	row := func(label, field string, control core.Node) core.Node {
		kids := []core.Node{control}
		if field != "" {
			kids = append(kids, errNode(field))
		}
		return core.View{Style: core.Style{Direction: core.Row, Gap: 8, AlignItems: core.AlignStart}, Children: []core.Node{
			core.Text{Content: label, MaxLines: 1, Style: core.Style{Width: pt(96), FlexShrink: 0, Padding: core.Edges{Top: 6}}, StyleFunc: muted},
			core.View{Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinWidth: pt(0), Gap: 2, AlignItems: core.AlignStretch}, Children: kids},
		}}
	}
	ro := func(f func() string, id string) core.Node {
		return core.Text{ContentFunc: func() string { a.rForm.Watch(); return f() }, TestID: id, Style: core.Style{Padding: core.Edges{Top: 6}}}
	}
	statusOpts := []ui.Option[graph.Status]{}
	for _, s := range graph.AllStatuses {
		statusOpts = append(statusOpts, ui.Option[graph.Status]{Value: s, Label: string(s)})
	}

	// The loaded form: rebuilt per loaded node (its params differ).
	loaded := func(cx *core.Scope) core.Node {
		d := a.f.detail
		kids := []core.Node{
			row("Title", "title", ui.Input{Label: "Title", TestID: "f-title",
				Value:    func() string { a.rForm.Watch(); return a.f.cur.title },
				OnChange: func(s string) { a.editForm(func(f *fields) { f.title = s }) }}),
			row("Status", "status", ui.Select[graph.Status]{Options: statusOpts, Label: "Status", TestID: "f-status",
				Value:    func() graph.Status { a.rForm.Watch(); return a.f.cur.status },
				OnChange: func(s graph.Status) { a.editForm(func(f *fields) { f.status = s }) }}),
		}
		for i, p := range d.Params {
			kids = append(kids, row(p.Name, "param:"+p.Name, paramControl(a, i, p)))
		}
		kids = append(kids,
			row("Upstream", "", ro(func() string { return strconv.Itoa(a.f.detail.Upstream) }, "f-upstream")),
			row("Downstream", "", ro(func() string { return strconv.Itoa(a.f.detail.Downstream) }, "f-downstream")),
			row("Cook time", "", ro(func() string { return graph.FormatCookMs(a.f.detail.CookMs) }, "f-cook")),
			row("Updated", "", ro(func() string { return a.f.detail.Updated.Local().Format("2006-01-02 15:04") }, "f-updated")),
			row("Notes", "notes", ui.Input{Label: "Notes", TestID: "f-notes", Multiline: true,
				Value:    func() string { a.rForm.Watch(); return a.f.cur.notes },
				OnChange: func(s string) { a.editForm(func(f *fields) { f.notes = s }) }}),
		)
		dirty := func() bool { a.rForm.Watch(); return a.f.dirty() }
		kids = append(kids, core.View{Style: core.Style{Direction: core.Row, Gap: 8, AlignItems: core.AlignCenter}, Children: []core.Node{
			ui.Button{Text: "Save", TestID: "save", Disabled: func() bool { return !dirty() || a.f.saving }, OnPress: func() { a.save(nil) }},
			ui.Button{Text: "Revert", TestID: "revert", Variant: ui.ButtonSecondary, Disabled: func() bool { return !dirty() }, OnPress: a.revert},
			core.Show{When: dirty, Then: func(*core.Scope) core.Node {
				return core.Text{Content: "Unsaved changes", TestID: "unsaved", Style: core.Style{FontSize: 12}, StyleFunc: muted}
			}},
		}})
		return core.View{Style: core.Style{Gap: 10}, Children: kids}
	}

	// state: 0 nothing, 1 loading, 2 loaded (keyed by node id so a new
	// node rebuilds the form).
	key := core.NewMemo(cx, func() string {
		a.rForm.Watch()
		switch {
		case a.f.id == 0:
			return "none"
		case !a.f.has:
			return fmt.Sprintf("loading:%d", a.f.id)
		}
		return fmt.Sprintf("loaded:%d:%d", a.f.id, len(a.f.detail.Params))
	})
	body := core.Dynamic(func(cx *core.Scope) core.Node {
		k := key.Get()
		switch {
		case k == "none":
			return core.Text{Content: "Select a node.", TestID: "no-selection", StyleFunc: muted}
		case strings.HasPrefix(k, "loading"):
			return core.Text{Content: "Loading…", TestID: "loading", StyleFunc: muted}
		}
		var n core.Node
		cx.Untrack(func() { n = loaded(cx) })
		return n
	})
	header := core.Show{
		When: func() bool { a.rForm.Watch(); return a.f.id != 0 },
		Then: func(*core.Scope) core.Node {
			return core.Text{TestID: "props-header", Style: core.Style{FontSize: 15, FontWeight: core.FontWeightBold},
				ContentFunc: func() string { a.rForm.Watch(); return fmt.Sprintf("%s · %d", a.f.kind, a.f.id) }}
		},
	}
	return core.View{
		TestID: "props",
		Style:  core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: pt(0), MinWidth: pt(0)},
		StyleFunc: func() core.Style {
			return core.Style{Borders: core.Edges{Left: 1}, BorderColor: colors.Border()}
		},
		Children: []core.Node{core.Scroll{
			Style: core.Style{FlexGrow: 1, FlexShrink: 1},
			Children: []core.Node{core.View{
				Style:    core.Style{Padding: core.All(12), Gap: 10},
				Children: []core.Node{header, body},
			}},
		}},
	}
}

func paramValue(a *app, i int) string {
	a.rForm.Watch()
	if i < len(a.f.cur.params) {
		return a.f.cur.params[i]
	}
	return ""
}

// paramControl is the editor for one param, by its type.
func paramControl(a *app, i int, p graph.Param) core.Node {
	id := "f-param-" + p.Name
	switch p.Type {
	case graph.ParamFloat:
		num := func() float64 {
			v, err := strconv.ParseFloat(paramValue(a, i), 64)
			if err != nil {
				return p.Min
			}
			return v
		}
		return core.View{Style: core.Style{Direction: core.Row, Gap: 8, AlignItems: core.AlignCenter}, Children: []core.Node{
			ui.Slider{Label: p.Name, TestID: id + "-slider", Min: p.Min, Max: p.Max, Style: core.Style{FlexGrow: 1, MinWidth: pt(60)},
				Value:    num,
				OnChange: func(v float64) { a.setParam(i, graph.FormatFloat(v)) }},
			ui.Input{Label: p.Name, TestID: id, Style: core.Style{Width: pt(80), FlexShrink: 0},
				Value:    func() string { return paramValue(a, i) },
				OnChange: func(s string) { a.setParam(i, s) }},
		}}
	case graph.ParamInt:
		return ui.NumberInput{Label: p.Name, TestID: id, Min: p.Min, Max: p.Max, Step: 1,
			Format: func(v float64) string { return strconv.FormatInt(int64(v), 10) },
			Value: func() float64 {
				v, _ := strconv.ParseFloat(paramValue(a, i), 64)
				return v
			},
			OnChange: func(v float64) { a.setParam(i, strconv.FormatInt(int64(v), 10)) }}
	case graph.ParamBool:
		return ui.Checkbox{Label: p.Name, TestID: id,
			Checked:  func() bool { return paramValue(a, i) == "true" },
			OnChange: func(v bool) { a.setParam(i, strconv.FormatBool(v)) }}
	case graph.ParamEnum:
		return ui.Select[string]{Options: options(p.Options), Label: p.Name, TestID: id,
			Value:    func() string { return paramValue(a, i) },
			OnChange: func(s string) { a.setParam(i, s) }}
	}
	return ui.Input{Label: p.Name, TestID: id,
		Value:    func() string { return paramValue(a, i) },
		OnChange: func(s string) { a.setParam(i, s) }}
}
