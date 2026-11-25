//go:build !js

package main

import (
	"bufio"
	"context"
	"os"
	"path/filepath"
	"time"

	"gguix/core"
	"gguix/core/bench"
	"gguix/core/host"

	g "go.hasen.dev/generic"
	. "go.hasen.dev/shirei"
	"go.hasen.dev/shirei/app"
	"go.hasen.dev/shirei/ext/window"
	. "go.hasen.dev/shirei/widgets"
)

const isWeb = false
const canImport = true
const hostActionsNote = ""

func initialHost() host.Info { return host.Current(appID) }

func runAsync(f func()) { go f() }

func run(a *App) {
	w, h := a.prefs.WindowWidth, a.prefs.WindowHeight
	if w < 1024 || h < 640 {
		w, h = 1280, 800
	}
	app.SetupWindow(appTitle, w, h)
	window.SetMinSize(1024, 640)
	g.AddExitCleanup(func() {
		p := a.prefs
		p.SelectedID = a.selectedID
		_ = a.store.Save(p)
	})
	if a.bench {
		d := &benchDriver{a: a}
		a.benchStart = func() { go bench.Run(context.Background(), a.svc, d) }
	}
	app.Run(a.frame)
}

func (a *App) quit() {
	p := a.prefs
	p.SelectedID = a.selectedID
	_ = a.store.Save(p)
	app.Quit()
}

func (a *App) recordWindowSize() {
	s := GetHost().WindowSize
	w, h := int(s[0]), int(s[1])
	if w <= 0 || h <= 0 || GetHost().HeadlessRender {
		return
	}
	if w != a.lastWinW || h != a.lastWinH {
		a.lastWinW, a.lastWinH = w, h
		if a.prefs.WindowWidth != w || a.prefs.WindowHeight != h {
			a.prefs.WindowWidth, a.prefs.WindowHeight = w, h
			if a.frames > 2 {
				a.markPrefs()
			}
		}
	}
}

// Shirei has no reveal API (only OpenURL); use the core helper.
func (a *App) reveal(path string) {
	go func() {
		if err := host.RevealInFileManager(path); err != nil {
			Post(func() { a.errorText = err.Error() })
		}
	}()
}

// beginExport opens the save "dialog": Shirei has no native save panel, so
// this is an in-app modal with a folder picker (DirectoryBrowse) and a name.
func (a *App) beginExport() {
	if a.exporting {
		return
	}
	if a.exportDir == "" {
		home, _ := os.UserHomeDir()
		a.exportDir = home
		if d := filepath.Join(home, "Downloads"); dirExists(d) {
			a.exportDir = d
		}
	}
	a.exportOpen = true
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func runExport(ctx context.Context, svc core.DataService, q core.Query, path string, progress func(int, int)) (int, error) {
	if path == "" {
		return svc.Export(ctx, q, discard{}, progress)
	}
	f, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	bw := bufio.NewWriterSize(f, 1<<16)
	n, err := svc.Export(ctx, q, bw, progress)
	if err == nil {
		err = bw.Flush()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(path)
	}
	return n, err
}

type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }

func (a *App) platformDialogs() {
	if a.exportOpen {
		Modal(560, func() { a.exportOpen = false }, func() {
			Container(Attrs(Pad(16), Gap(10), Expand), func() {
				Label("Export CSV", FontWeight(WeightBold))
				Label("Folder")
				DirectoryBrowse(&a.exportDir)
				Label("File name")
				at := inputAttrs()
				TextInputExt(&a.exportName, at)
				Container(Attrs(Row, Gap(8)), func() {
					Filler(1)
					NextButtonType(ButtonPrimary)
					NextAccessName("export-save")
					if Button(NoIcon, "Save") {
						a.exportOpen = false
						name := a.exportName
						if name == "" {
							name = "gguix-export.csv"
						}
						a.startExport(filepath.Join(a.exportDir, name), nil)
					}
					if Button(NoIcon, "Cancel") {
						a.exportOpen = false
					}
				})
			})
		})
	}
	if a.importOpen {
		var sel string
		if FileBrowserModal(&a.importOpen, &sel, FileBrowserAttrs{Title: "Import Notes", Files: true, Exts: []string{".txt"}, Start: a.importPath}) {
			a.importPath = filepath.Dir(sel)
			a.importNotesFile(sel)
		}
	}
}

func (a *App) importNotesFile(path string) {
	st, err := os.Stat(path)
	if err != nil {
		a.errorText = err.Error()
		return
	}
	if st.Size() > 64*1024 {
		a.errorText = "File is too large."
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		a.errorText = err.Error()
		return
	}
	a.applyImportedNotes(data)
}

var _ = time.Second
