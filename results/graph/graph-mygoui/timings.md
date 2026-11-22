# Timings (provisional, taken with other agents running)

## Desktop run 1
```
GGUIX_METRIC {"event":"ready","ms":302.3}
GGUIX_METRIC {"event":"center","ms":54}
GGUIX_METRIC {"event":"pan","max_gap_ms":2.5,"p95_gap_ms":1.1,"total_ms":3210.6}
GGUIX_METRIC {"event":"zoom_out","max_gap_ms":4,"p95_gap_ms":2.5,"total_ms":977.3,"visible_nodes":52}
GGUIX_METRIC {"event":"select","max_ms":53.6,"median_ms":52.2}
GGUIX_METRIC {"event":"save","ms":51.8}
GGUIX_METRIC {"event":"done"}
```
## Desktop run 2
```
GGUIX_METRIC {"event":"ready","ms":308.4}
GGUIX_METRIC {"event":"center","ms":53.8}
GGUIX_METRIC {"event":"pan","max_gap_ms":2.6,"p95_gap_ms":1.3,"total_ms":3204.1}
GGUIX_METRIC {"event":"zoom_out","max_gap_ms":5.9,"p95_gap_ms":2.3,"total_ms":978.5,"visible_nodes":52}
GGUIX_METRIC {"event":"select","max_ms":53.4,"median_ms":51.9}
GGUIX_METRIC {"event":"save","ms":51.8}
GGUIX_METRIC {"event":"done"}
```
## Web run 1 (headless Chrome)
```
GGUIX_METRIC {"event":"ready","ms":986.9}
GGUIX_METRIC {"event":"center","ms":70.2}
GGUIX_METRIC {"event":"pan","max_gap_ms":1.7,"p95_gap_ms":1.4,"total_ms":3206.6}
GGUIX_METRIC {"event":"zoom_out","max_gap_ms":5.7,"p95_gap_ms":1.9,"total_ms":977.5,"visible_nodes":26}
GGUIX_METRIC {"event":"select","max_ms":69.2,"median_ms":66.7}
GGUIX_METRIC {"event":"save","ms":66.7}
GGUIX_METRIC {"event":"done"}
```
## Web run 2 (headless Chrome)
```
GGUIX_METRIC {"event":"ready","ms":579.6}
GGUIX_METRIC {"event":"center","ms":70.8}
GGUIX_METRIC {"event":"pan","max_gap_ms":3.4,"p95_gap_ms":1.3,"total_ms":3206.6}
GGUIX_METRIC {"event":"zoom_out","max_gap_ms":2.2,"p95_gap_ms":2,"total_ms":978.1,"visible_nodes":26}
GGUIX_METRIC {"event":"select","max_ms":69.6,"median_ms":66.6}
GGUIX_METRIC {"event":"save","ms":68.2}
GGUIX_METRIC {"event":"done"}
```

Notes:
- "Drawn" = the canvas Draw callback has finished painting for the view generation in question (the bench polls an atomic set at the end of the paint). MyGo exposes no after-present hook.
- Desktop tick probe: `mygo.RunOnMain` no-op every 16 ms, delay until it runs. Web: `setInterval(16)` drift via syscall/js.
- `visible_nodes` is low (52 desktop, 26 web) because after the pan step the view center sits near the graph edge, so zooming about it to 10% shows only part of the graph. Web is lower because headless Chrome's canvas is smaller than the desktop window (Retina vs 1x does not matter; DIPs).
- Headless Chrome may be software-rendered; the coordinator's rerun in a real Chrome is the number to use.

## Desktop run after spec fix (zoom 2% to 400%; zoom_out recenters on bounds at 100%, then 100% to 5%)
```
GGUIX_METRIC {"event":"ready","ms":306.2}
GGUIX_METRIC {"event":"center","ms":53.7}
GGUIX_METRIC {"event":"pan","max_gap_ms":2.1,"p95_gap_ms":1.5,"total_ms":3218.1}
GGUIX_METRIC {"event":"zoom_out","max_gap_ms":10.4,"p95_gap_ms":8.6,"total_ms":968.3,"visible_nodes":4698}
GGUIX_METRIC {"event":"select","max_ms":67.9,"median_ms":61}
GGUIX_METRIC {"event":"save","ms":53.8}
GGUIX_METRIC {"event":"done"}
```
The runs above predate the fix; the web build was not rerun.
