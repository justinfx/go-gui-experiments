package main

import (
	"flag"
	"fmt"
	"os"

	"gguix/core/backend"

	. "go.hasen.dev/shirei"
	"go.hasen.dev/shirei/ext/darkmode"
)

const shireiVersion = "v0.10.0"

func osDark() bool { return darkmode.OSDarkMode() }

func main() {
	png := flag.String("png", "", "render one settled frame to PATH and exit (headless)")
	flag.Parse()
	svc, store, err := backend.Open(appID)
	if err != nil {
		fmt.Fprintln(os.Stderr, "backend:", err)
		os.Exit(1)
	}
	a := newApp(svc, store, initialHost())
	if *png != "" {
		for i := 0; i < 40 && !a.visibleLoaded(); i++ {
			RenderToImage(1280, 800, a.frame)
		}
		if err := RenderToPNG(*png, 1280, 800, a.frame); err != nil {
			fmt.Fprintln(os.Stderr, "render:", err)
			os.Exit(1)
		}
		return
	}
	run(a)
}
