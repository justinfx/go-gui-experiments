// Command web serves the GGUIX Graph GoTTH web target on
// http://localhost:$GOTTH_PORT (default 8090).
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	graphgotth "gguix/apps/graph-gotth"
	"gguix/core/backend"
)

func main() {
	svc, err := backend.OpenGraph()
	if err != nil {
		log.Fatal(err)
	}
	_, store, err := backend.Open(graphgotth.AppID)
	if err != nil {
		log.Fatal(err)
	}
	srv := graphgotth.New(graphgotth.Options{Svc: svc, Prefs: store})
	port := os.Getenv("GOTTH_PORT")
	if port == "" {
		port = "8090"
	}
	ln, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		log.Fatal(err)
	}
	hs := &http.Server{Handler: gzipMiddleware(srv.Handler(), func(*http.Request) bool { return false })}
	go func() {
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
		<-stop
		_ = srv.Flush()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = hs.Shutdown(ctx)
	}()
	fmt.Printf("GGUIX Graph GoTTH web target on http://localhost:%s\n", port)
	if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
