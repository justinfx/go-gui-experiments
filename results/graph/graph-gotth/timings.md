# Timings: graph-gotth (provisional, other agents running)

## Desktop run 1
```
GGUIX_METRIC {"event":"ready","ms":593}
GGUIX_METRIC {"event":"center","ms":62}
GGUIX_METRIC {"event":"pan","max_gap_ms":8,"p95_gap_ms":6,"total_ms":3957}
GGUIX_METRIC {"event":"zoom_out","max_gap_ms":6,"p95_gap_ms":5,"total_ms":1160,"visible_nodes":52}
GGUIX_METRIC {"event":"select","max_ms":64,"median_ms":60.5}
GGUIX_METRIC {"event":"save","ms":65}
GGUIX_METRIC {"event":"done"}
```
## Desktop run 2
```
GGUIX_METRIC {"event":"ready","ms":580}
GGUIX_METRIC {"event":"center","ms":63}
GGUIX_METRIC {"event":"pan","max_gap_ms":10,"p95_gap_ms":6,"total_ms":3976}
GGUIX_METRIC {"event":"zoom_out","max_gap_ms":6,"p95_gap_ms":5,"total_ms":1159,"visible_nodes":52}
GGUIX_METRIC {"event":"select","max_ms":65,"median_ms":60.5}
GGUIX_METRIC {"event":"save","ms":82}
GGUIX_METRIC {"event":"done"}
```
## Web run 1 (headless Chrome)
```
GGUIX_METRIC {"event":"ready","ms":174.5}
GGUIX_METRIC {"event":"center","ms":67.4}
GGUIX_METRIC {"event":"pan","total_ms":3348.2,"max_gap_ms":1.8,"p95_gap_ms":0.9}
GGUIX_METRIC {"event":"zoom_out","total_ms":999.9,"max_gap_ms":2.6,"p95_gap_ms":1,"visible_nodes":65}
GGUIX_METRIC {"event":"select","median_ms":56.1,"max_ms":57.2}
GGUIX_METRIC {"event":"save","ms":63.5}
GGUIX_METRIC {"event":"done"}
```
## Web run 2
```
GGUIX_METRIC {"event":"ready","ms":179.6}
GGUIX_METRIC {"event":"center","ms":66.8}
GGUIX_METRIC {"event":"pan","total_ms":3366.5,"max_gap_ms":6.3,"p95_gap_ms":1.3}
GGUIX_METRIC {"event":"zoom_out","total_ms":1021.6,"max_gap_ms":2.7,"p95_gap_ms":0.9,"visible_nodes":65}
GGUIX_METRIC {"event":"select","median_ms":56.5,"max_ms":60.1}
GGUIX_METRIC {"event":"save","ms":61.4}
GGUIX_METRIC {"event":"done"}
```

WebKit timers report whole milliseconds. visible_nodes is low because after the pan the view center sits near the graph's right edge.

## Spec update (zoom 2% to 400%, zoom_out from bounds center to 5%), desktop run
```
zoom_out total_ms 1154, max_gap_ms 7, p95_gap_ms 6, visible_nodes 4626; other steps: ready 660, center 62, pan 3945, select median 57, save 80
```
