# Timings (provisional, taken with other agents running)

Spec as of the 2% to 400% fix; zoom_out centers on the graph, then 100% to 5%.

## Desktop before performance pass (1 run)
```
ready 2258 · center 1594 · pan total 3220 max 20 p95 6 · zoom_out total 11190 max 10941 p95 10941 visible 4996 · select median 350.5 max 478 · save 175
```

## Desktop after (2 runs)
```
GGUIX_METRIC {"event":"ready","ms":2054}
GGUIX_METRIC {"event":"center","ms":1365}
GGUIX_METRIC {"event":"pan","max_gap_ms":6,"p95_gap_ms":5,"total_ms":3218}
GGUIX_METRIC {"event":"zoom_out","max_gap_ms":8481,"p95_gap_ms":8481,"total_ms":8787,"visible_nodes":4996}
GGUIX_METRIC {"event":"select","max_ms":475,"median_ms":341}
GGUIX_METRIC {"event":"done"}
GGUIX_METRIC {"event":"save","ms":221}
GGUIX_METRIC {"event":"ready","ms":2047}
GGUIX_METRIC {"event":"center","ms":1359}
GGUIX_METRIC {"event":"pan","max_gap_ms":7,"p95_gap_ms":6,"total_ms":3226}
GGUIX_METRIC {"event":"zoom_out","max_gap_ms":7931,"p95_gap_ms":7931,"total_ms":8411,"visible_nodes":4996}
GGUIX_METRIC {"event":"select","max_ms":550,"median_ms":249}
GGUIX_METRIC {"event":"save","ms":163}
GGUIX_METRIC {"event":"done"}
```

## Web, headless Chrome, after (1 run)
```
GGUIX_METRIC {"event":"ready","ms":1209.2}
GGUIX_METRIC {"event":"center","ms":411.4}
GGUIX_METRIC {"event":"pan","total_ms":3227.4,"max_gap_ms":2.3,"p95_gap_ms":1}
GGUIX_METRIC {"event":"zoom_out","total_ms":2621.3,"max_gap_ms":2153.2,"p95_gap_ms":13.6,"visible_nodes":4996}
GGUIX_METRIC {"event":"select","median_ms":88.9,"max_ms":261.6}
GGUIX_METRIC {"event":"save","ms":72.5}
GGUIX_METRIC {"event":"done"}
```

No web run at the new spec before the pass. Experiment, web without culling: zoom_out max 346 ms, pan p95 31 ms, ready 1751 ms (rejected, culling is required).
