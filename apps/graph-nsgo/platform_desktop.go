//go:build !js

package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
)

const windowTitle = "GGUIX Graph - NSGo"

// installPlatform sets the title, remembers the window size and gives the
// bench a way to quit.
func (a *app) installPlatform(cx *core.Scope) {
	desktop.SetTitle(cx, windowTitle)
	a.quit = func() { cx.Quit() }
	cx.Effect(func() {
		f := desktop.Frame(cx)
		if f.Width > 0 && f.Height > 0 {
			cx.Untrack(func() { a.setWindowSize(int(f.Width), int(f.Height)) })
		}
	})
}
