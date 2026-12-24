package main

import (
	"context"

	"gguix/core"
	"gguix/core/bench"
)

// benchDriver runs the shared bench script against the live window.
type benchDriver struct{ a *App }

func (d benchDriver) RunOnUI(f func())      { d.a.post(f) }
func (d benchDriver) SetView(cards bool)    { d.a.setView(cards) }
func (d benchDriver) GoToRow(index int)     { d.a.goToRow(index) }
func (d benchDriver) ScrollToRow(index int) { d.a.scrollToTop(index) }
func (d benchDriver) Search(text string)    { d.a.setSearch(text) }
func (d benchDriver) Quit()                 { d.a.plat.Quit() }

func (d benchDriver) Sort(field core.SortField, desc bool) { d.a.setSort(field, desc) }

// VisibleLoaded asks the pager about the range last given to it, and wants the
// refresh for that data to have run. painted keeps "ready" from being reported before
// the window has drawn anything.
func (d benchDriver) VisibleLoaded() bool {
	a := d.a
	return a.painted.Load() && a.total >= 0 && a.pager.Total() == a.total && !a.refresh.Load() && a.viewH[a.activeID()] > 0 && a.pager.RangeLoaded(a.first, a.last)
}

func (d benchDriver) Total() int { return d.a.total }

func (d benchDriver) StartExport(path string, done func(rows int, err error)) {
	d.a.startExport(path, done)
}

func runBench(a *App) { _ = bench.Run(context.Background(), a.svc, benchDriver{a}) }
