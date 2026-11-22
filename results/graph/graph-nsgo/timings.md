# Timings (provisional, other agents running)

## Desktop run 1 (`make bench`)
```
GGUIX_METRIC {"event":"ready","ms":696.2}
GGUIX_METRIC {"event":"center","ms":51.2}
GGUIX_METRIC {"event":"pan","max_gap_ms":0.8,"p95_gap_ms":0,"total_ms":3282.4}
GGUIX_METRIC {"event":"zoom_out","max_gap_ms":0.8,"p95_gap_ms":0.1,"total_ms":1000,"visible_nodes":65}
GGUIX_METRIC {"event":"select","max_ms":53.1,"median_ms":52.3}
GGUIX_METRIC {"event":"save","ms":57.6}
GGUIX_METRIC {"event":"done"}
```
## Desktop run 2
Not taken (GUI work stopped).

## Web runs 1 and 2 (headless Chrome, `--virtual-time-budget`, distorted)
```
ready 610.1 / 584.5 ms; center 400.5 / 51 ms
pan total 10449 / 3684 ms, gaps 0
zoom_out total 13681 / 2321 ms, gaps 0, visible_nodes 26
select median 51 / 52.5, max 54.1
save 53.9 / 52344.4 ms (virtual time artifact)
```

Notes: the probe posts a no-op to NSGo's engine goroutine (cx.Post), not the AppKit main thread where NSGo replays drawings, so gaps understate main-thread stalls; on the web it is not a setInterval drift probe. "Drawn" is the next RequestAnimationFrame after the Draw that read the change. visible_nodes is low because the pan step moves the view toward the graph's edge before zooming out.

## Desktop run after spec fix (zoom 2%..400%, zoom_out recentered, 100% to 5%, main-thread probe)
```
GGUIX_METRIC {"event":"ready","ms":1906.7}
GGUIX_METRIC {"event":"center","ms":51.2}
GGUIX_METRIC {"event":"pan","max_gap_ms":29.7,"p95_gap_ms":4.8,"total_ms":3291.8}
GGUIX_METRIC {"event":"zoom_out","max_gap_ms":605.2,"p95_gap_ms":541.5,"total_ms":1502.1,"visible_nodes":4896}
GGUIX_METRIC {"event":"select","max_ms":52.3,"median_ms":52.1}
GGUIX_METRIC {"event":"save","ms":1364.1}
GGUIX_METRIC {"event":"done"}
```
The probe now uses dispatch_async_f on the macOS main queue (purego), so it sees the main thread's replay of each drawing: with nearly all 5,000 nodes and 7,500 links visible, a frame costs about 0.5 s there, which also slows ready (whole graph fitted) and save (waits for a frame). The earlier engine-goroutine numbers hid this. Web probe is now setInterval drift (not rerun).

## After the performance pass (batches of 200 subpaths; plain rects below 20%)
Desktop run A / run B (before = the spec-fix run above):

| step | before | after A | after B |
|---|---|---|---|
| ready ms | 1906.7 | 435.1 | 433.1 |
| center ms | 51.2 | 51.2 | 51.1 |
| pan total / max / p95 | 3291.8 / 29.7 / 4.8 | 3290.6 / 27.3 / 1.1 | 3307.3 / 11.9 / 0.3 |
| zoom_out total / max / p95 | 1502.1 / 605.2 / 541.5 | 1001.1 / 69.6 / 22.3 | 1001.8 / 73.4 / 24.5 |
| visible_nodes | 4896 | 4896 | 4896 |
| select median / max | 52.1 / 52.3 | 52.2 / 52.8 | 52.2 / 52.4 |
| save ms | 1364.1 | 61.8 | 71.3 |

Web, after (headless Chrome in real time, no virtual-time flag; setInterval drift probe):
```
ready 728 ms; center 79.1 ms
pan total 3491.9, max 14.2, p95 2.7
zoom_out total 2106.3, max 1494, p95 20.7, visible_nodes 4300
select median 76, max 79.6; save 67.9 ms
```
There is no comparable web "before": earlier web runs used virtual time. The single 1.5 s web stall during zoom_out has not been investigated; headless Chrome may render in software.
