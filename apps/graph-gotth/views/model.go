// Package views holds the templ components: the page shell and the
// properties panel fragment.
package views

import (
	"strconv"

	"gguix/core"
	"gguix/core/graph"
)

// PageVM is the full page.
type PageVM struct {
	Size     string
	Theme    string
	Desktop  bool
	Bench    bool
	Palettes string // JSON {"light": Palette, "dark": Palette}
	Statuses []graph.Status
	StartMs  int64 // desktop: process start, Unix ms
}

// ParamVM is one param row.
type ParamVM struct {
	graph.Param
	Error string
	Step  string
}

// PanelVM is the properties panel for one node.
type PanelVM struct {
	D       graph.Detail
	Title   string
	Status  string
	Notes   string
	Params  []ParamVM
	Errors  map[string]string
	Dirty   bool // a rejected edit: the panel keeps the user's values
	Saved   bool // the reply to a successful save
	FetchMs float64
}

// NewPanelVM shows a Detail as it is.
func NewPanelVM(d graph.Detail, ms float64) PanelVM {
	vm := PanelVM{D: d, Title: d.Title, Status: string(d.Status), Notes: d.Notes, Errors: map[string]string{}, FetchMs: ms}
	for _, p := range d.Params {
		vm.Params = append(vm.Params, ParamVM{Param: p, Step: step(p)})
	}
	return vm
}

// ApplyEdit puts the rejected edit's values and the field errors on the panel.
func (vm *PanelVM) ApplyEdit(e graph.Edit, ve *core.ValidationError) {
	vm.Title, vm.Status, vm.Notes, vm.Dirty = e.Title, string(e.Status), e.Notes, true
	for i := range vm.Params {
		if v, ok := e.Params[vm.Params[i].Name]; ok {
			vm.Params[i].Value = v
		}
		vm.Params[i].Error = ve.For("param:" + vm.Params[i].Name)
	}
	for _, f := range []string{"title", "status", "notes"} {
		vm.Errors[f] = ve.For(f)
	}
}

func step(p graph.Param) string {
	if p.Type != graph.ParamFloat {
		return "1"
	}
	return "any"
}

// Updated formats the Updated time as YYYY-MM-DD HH:MM.
func (vm PanelVM) Updated() string { return vm.D.Updated.Local().Format("2006-01-02 15:04") }

func itoa(i int) string     { return strconv.Itoa(i) }
func i64(i int64) string    { return strconv.FormatInt(i, 10) }
func boolStr(b bool) string { return strconv.FormatBool(b) }
func ftoa(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

func themeClass(theme string) string {
	if theme == core.ThemeDark {
		return "dark"
	}
	return ""
}
