//go:build server

package main

// Web target: Wails server mode serves the same UI and bindings over HTTP.
// WAILS_SERVER_PORT overrides the port (default 8090).

import (
	"net/http"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type webPlatform struct{}

func (webPlatform) Target() string { return "web" }
func (webPlatform) Quit()          {}

func configureTarget(o *application.Options) {
	o.Server = application.ServerOptions{Port: 8090}
}

func setupTarget(_ *application.App, svc *GraphService) { svc.plat = webPlatform{} }

func assetMiddleware() application.Middleware {
	return func(next http.Handler) http.Handler { return gzipMiddleware(next, nil) }
}
