# Report: graph-nsgo

Lines of Go: viewport.go 130, canvas.go 360, model.go 520, view.go 330, bench.go 180, platform/main ~110, tests 130 (about 1,800 total). Makefile ~60.

Minutes: desktop about 60, web about 10 (same code, `nsgo build -target web` just worked), results 15.

What fought me: Canvas takes only presses, so all gestures live on a wrapping View; core.Prefs has no slot for the graph size; UI automation needed a bundled .app; headless Chrome virtual time made web timings meaningless. NSGo's Drawing API itself (RoundRect, CubicTo, Arc, FillText, batching paths) was easy and fast enough that the large graph pans with no measurable engine stall.
