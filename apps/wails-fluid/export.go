package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"

	"gguix/core"
)

const exportName = "gguix-export.csv"

// exportCSV asks where to save, then exports in the background.
func (a *App) exportCSV() {
	if a.exporting {
		return
	}
	go func() {
		path, err := a.plat.SaveFile(exportName)
		if err != nil || path == "" {
			return
		}
		a.post(func() { a.startExport(path, nil) })
	}()
}

// startExport writes the current query to path. done, if set, hears the result.
func (a *App) startExport(path string, done func(int, error)) {
	if a.exporting {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.cancelJob = cancel
	a.setExporting(true)
	a.exportFraction.Set(0)
	a.exportText.Set("0%")
	q := a.query
	go func() {
		n, err := writeExport(ctx, a.svc, q, path, func(row, total int) {
			f := 1.0
			if total > 0 {
				f = float64(row) / float64(total)
			}
			// Properties are safe from any goroutine; the binding crosses to the UI.
			a.exportFraction.Set(f)
			a.exportText.Set(fmt.Sprintf("%d%%", int(f*100)))
		})
		cancel()
		if done != nil {
			done(n, err)
		}
		a.post(func() { a.exportDone(path, n, err) })
	}()
}

func writeExport(ctx context.Context, svc core.DataService, q core.Query, path string, progress func(int, int)) (int, error) {
	f, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	w := bufio.NewWriterSize(f, 1<<16)
	n, err := svc.Export(ctx, q, w, progress)
	if err == nil {
		err = w.Flush()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(path)
	}
	return n, err
}

func (a *App) setExporting(on bool) {
	a.exporting = on
	a.exportOn.Set(on)
	a.exportOff.Set(!on)
	a.plat.SyncMenu(a.menuState())
}

func (a *App) cancelExport() {
	if a.cancelJob != nil {
		a.cancelJob()
	}
}

func (a *App) exportDone(path string, n int, err error) {
	a.cancelJob = nil
	if err == nil {
		a.lastExport = path
		a.canReveal.Set(a.host.Available())
	}
	a.setExporting(false)
	switch {
	case errors.Is(err, context.Canceled):
		a.flash("Export cancelled")
	case err != nil:
		a.showError(err.Error())
	case !a.bench:
		title, body := "Export complete", core.FormatCount(n)+" rows written"
		go func() {
			if a.plat.Notify(title, body) != nil {
				a.post(func() { a.toast(title, body) })
			}
		}()
	}
}

func (a *App) reveal(path string) {
	if path == "" || !a.host.Available() {
		return
	}
	go func() {
		if err := a.plat.Reveal(path); err != nil {
			a.post(func() { a.showError(err.Error()) })
		}
	}()
}
