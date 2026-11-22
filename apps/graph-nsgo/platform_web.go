//go:build js

package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
)

const windowTitle = "GGUIX Graph - NSGo"

// installPlatform sets the page title; the web target stays open after the
// bench and does not keep the window size.
func (a *app) installPlatform(cx *core.Scope) {
	desktop.SetTitle(cx, windowTitle)
}
