package main

import (
	"gguix/core"
	"gguix/core/bench"

	. "go.hasen.dev/shirei"
	"go.hasen.dev/shirei/widgets"
)

// benchDriver implements bench.Driver for both desktop and web.
type benchDriver struct{ a *App }

var _ bench.Driver = (*benchDriver)(nil)

func (d *benchDriver) RunOnUI(f func()) { Post(f) }

func (d *benchDriver) SetView(cards bool) {
	if cards {
		d.a.setView(core.ViewCards)
	} else {
		d.a.setView(core.ViewTable)
	}
}

func (d *benchDriver) GoToRow(i int)     { d.a.goToIndex(i, true) }
func (d *benchDriver) ScrollToRow(i int) { d.a.scrollToIndex(i) }

func (d *benchDriver) Sort(f core.SortField, desc bool) {
	for i, cf := range columnFields {
		if cf == f {
			d.a.tableSort = widgets.TableSortState{Column: i, Desc: desc}
		}
	}
	d.a.prefs.SortBy, d.a.prefs.SortDesc = f, desc
	d.a.applyQuery()
}

func (d *benchDriver) Search(text string) {
	d.a.search = text
	d.a.searchSeen = text
	d.a.applyQuery()
}

func (d *benchDriver) VisibleLoaded() bool { return d.a.visibleLoaded() }
func (d *benchDriver) Total() int          { return d.a.total() }

func (d *benchDriver) StartExport(path string, done func(int, error)) {
	if isWeb {
		path = ""
	}
	d.a.startExport(path, done)
}

func (d *benchDriver) Quit() { d.a.quit() }
