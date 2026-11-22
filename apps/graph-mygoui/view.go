package main

import (
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"

	"gguix/core/graph"
)

var statusNames = func() []string {
	out := make([]string, len(graph.AllStatuses))
	for i, s := range graph.AllStatuses {
		out[i] = string(s)
	}
	return out
}()

// view builds the whole window.
func (a *app) view(c *ui.Context) {
	a.applyTheme(c)
	if a.needFit && a.graphLoaded && a.cw > 0 {
		a.fitNow()
	}
	if !a.confirmOpen && !c.FocusTakesText() {
		if c.Shortcut(0, ui.KeyEscape) {
			a.requestSelect(0)
		}
		if c.Shortcut(0, ui.KeyF) {
			a.fitNow()
		}
	}
	ui.Column(c).Fill().Children(func() {
		a.toolbar(c)
		ui.Divider(c)
		ui.SplitPercent(c, &a.split, func() { a.canvasView(c) }, func() { a.panel(c) }).Grow(1)
		ui.Divider(c)
		ui.Row(c).Padding(4, 12).Children(func() {
			ui.Text(c, a.statusText()).SingleLine().TextColor(c.Theme().TextMuted).Grow(1)
		})
	})
	if r := ui.AlertDialog(c, &a.confirmOpen, "Discard unsaved changes?", "", "Cancel", "Discard"); r != -1 {
		if r == 1 && a.confirmFn != nil {
			a.f.revert()
			a.confirmFn()
		}
		a.confirmFn = nil
	}
	if a.errText != "" {
		open := true
		if ui.AlertDialog(c, &open, "Error", a.errText, "OK") != -1 || !open {
			a.errText = ""
		}
	}
}

func (a *app) applyTheme(c *ui.Context) {
	switch a.themeSel {
	case "Light":
		c.SetTheme(ui.LightTheme().WithPreferences(c.Preferences()))
		a.dark = false
	case "Dark":
		c.SetTheme(ui.DarkTheme().WithPreferences(c.Preferences()))
		a.dark = true
	default:
		a.dark = c.Theme().Dark
	}
}

func (a *app) toolbar(c *ui.Context) {
	ui.Row(c).Gap(8).Padding(8, 12).AlignItems(ui.Center).Children(func() {
		size := a.size
		if ui.Select(c.Key("size"), &size, sizeChoices).Label("Graph size").Width(100).Changed() && size != a.size {
			a.setSize(size)
		}
		if ui.Button(c.Key("fit"), "Fit").Clicked() {
			a.fitNow()
		}
		ui.Text(c, zoomText(a.vp.Zoom)).Width(48).SingleLine()
		find := ui.TextInput(c.Key("find"), &a.find).Placeholder("Find node").Label("Find node").Width(220)
		if find.Submitted() {
			a.runFind()
		}
		ui.Spacer(c)
		prev := a.themeSel
		ui.Select(c.Key("theme"), &a.themeSel, themeChoices).Label("Theme").Width(100)
		if a.themeSel != prev {
			a.savePrefs()
			a.changed()
		}
	})
}

func (a *app) panel(c *ui.Context) {
	t := c.Theme()
	f := &a.f
	ui.Column(c).Fill().Children(func() {
		if a.selIdx < 0 {
			ui.Column(c).Padding(12).Children(func() {
				ui.Text(c, "Select a node.").TextColor(t.TextMuted)
			})
			return
		}
		n := a.g.Nodes[a.selIdx]
		ui.Scroll(c).Grow(1).Padding(12).Gap(8).Children(func() {
			ui.Text(c, n.Kind+" · "+strconv.FormatInt(n.ID, 10)).Bold().FontSize(t.FontSize + 3)
			if a.loading || !f.has {
				ui.Text(c, "Loading…").TextColor(t.TextMuted)
				return
			}
			key := func(s string) *ui.Context { return c.Key(strconv.FormatInt(f.d.ID, 10) + "/" + s) }
			ui.Form(c, func() {
				ui.Field(c, "Title", func() { ui.TextInput(key("title"), &f.cur.title) }).Error(f.errs["title"])
				ui.Field(c, "Status", func() { ui.Select(key("status"), &f.cur.status, statusNames) }).Error(f.errs["status"])
				for i, p := range f.d.Params {
					ui.Field(c, p.Name, func() { a.paramControl(c, key("p:"+p.Name), i, p) }).Error(f.errs["param:"+p.Name])
				}
				ui.Field(c, "Upstream", func() { ui.Text(c, strconv.Itoa(f.d.Upstream)) })
				ui.Field(c, "Downstream", func() { ui.Text(c, strconv.Itoa(f.d.Downstream)) })
				ui.Field(c, "Cook time", func() { ui.Text(c, graph.FormatCookMs(f.d.CookMs)) })
				ui.Field(c, "Updated", func() { ui.Text(c, f.d.Updated.Local().Format("2006-01-02 15:04")) })
				ui.Field(c, "Notes", func() { ui.TextArea(key("notes"), &f.cur.notes).Lines(3, 3) }).Error(f.errs["notes"])
			})
		})
		if a.loading || !f.has {
			return
		}
		ui.Divider(c)
		ui.Row(c).Padding(8, 12).Gap(8).AlignItems(ui.Center).Children(func() {
			dirty := f.dirty()
			ui.PrimaryButton(c, "Save").Disabled(!dirty || a.saving).OnClick(a.save)
			ui.Button(c, "Revert").Disabled(!dirty).OnClick(a.revert)
			if dirty {
				ui.Text(c, "Unsaved changes").TextColor(t.TextMuted)
			}
		})
	})
}

func (a *app) paramControl(c *ui.Context, kc *ui.Context, i int, p graph.Param) {
	f := &a.f
	switch p.Type {
	case graph.ParamFloat:
		ui.Row(kc).Gap(8).AlignItems(ui.Center).Children(func() {
			if ui.Slider(kc.Key("slider"), &f.fl[i], p.Min, p.Max).Grow(1).Label(p.Name).Changed() {
				v := math.Round(f.fl[i]*100) / 100
				f.fl[i] = v
				f.cur.vals[i] = graph.FormatFloat(v)
			}
			if ui.TextInput(kc.Key("num"), &f.cur.vals[i]).Width(90).Label(p.Name + " value").Changed() {
				if v, err := strconv.ParseFloat(f.cur.vals[i], 64); err == nil {
					f.fl[i] = math.Max(p.Min, math.Min(p.Max, v))
				}
			}
		})
	case graph.ParamBool:
		if ui.Checkbox(kc, &f.bools[i], "").Label(p.Name).Changed() {
			f.cur.vals[i] = strconv.FormatBool(f.bools[i])
		}
	case graph.ParamEnum:
		ui.Select(kc, &f.cur.vals[i], p.Options).Label(p.Name)
	default: // int and string
		ui.TextInput(kc, &f.cur.vals[i]).Label(p.Name)
	}
}
