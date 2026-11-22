# Graph test: clean bench reruns (2026-11-22)

Coordinator, one app at a time, nothing else running. Desktop: `make bench`. Web: real Chrome, fresh temporary profile, 1280x800 window. Two runs each, shown as run 1 / run 2.

## Desktop (macOS)

| | MyGo native UI | GoTTH + LiteGraph | NSGo | Wails + Svelte Flow |
|---|---|---|---|---|
| Ready (ms) | 289.5 / 285.1 | 580 / 562 | 467.1 / 325 | 2602 / 2567 |
| Center node (ms) | 73.3 / 54.1 | 62 / 62 | 51.2 / 154.1 | 1335 / 1358 |
| Pan max gap (ms) | 4.8 / 4.7 | 9 / 7 | 10 / 15.2 | 30 / 23 |
| Pan p95 gap (ms) | 2.4 / 2.4 | 6 / 6 | 1 / 0.8 | 6 / 5 |
| Zoom-out max gap (ms) | 8.1 / 9.4 | 8 / 7 | 28.1 / 56.1 | 7873 / 8001 |
| Zoom-out p95 gap (ms) | 7.4 / 8.9 | 5 / 6 | 10.4 / 24 | 7873 / 8001 |
| Visible nodes at 5% | 4698 / 4698 | 4626 / 4626 | 4896 / 4896 | 4996 / 4996 |
| Select median (ms) | 62.2 / 62.2 | 58 / 58 | 52.2 / 52.1 | 244 / 250 |
| Save (ms) | 62.4 / 62.7 | 83 / 83 | 72.5 / 72.9 | 155 / 155 |

## Web (Chrome)

| | MyGo native UI | GoTTH + LiteGraph | NSGo | Wails + Svelte Flow |
|---|---|---|---|---|
| Ready (ms) | 723.7 / 689.2 | 384.3 / 378.5 | 788.1 / 720.9 | 1681.9 / 1407.5 |
| Center node (ms) | 80.9 / 72.2 | 67 / 67.2 | 80.3 / 81.6 | 445.3 / 404.8 |
| Pan max gap (ms) | 2.1 / 1.8 | 1.9 / 5.8 | 10.8 / 13.8 | 4.2 / 3.4 |
| Pan p95 gap (ms) | 1 / 1.2 | 1.2 / 2.3 | 2.4 / 2.1 | 1.7 / 1.5 |
| Zoom-out max gap (ms) | 110.2 / 93 | 3.7 / 4.9 | 1377.9 / 1403.1 | 2332.5 / 1955.1 |
| Zoom-out p95 gap (ms) | 66.2 / 68.7 | 1.3 / 1.8 | 18.5 / 24.5 | 33 / 22.2 |
| Visible nodes at 5% | 4300 / 4300 | 4299 / 4299 | 4300 / 4300 | 4541 / 4541 |
| Select median (ms) | 85 / 84.2 | 55.4 / 55.3 | 79.8 / 78.6 | 90.8 / 87.2 |
| Save (ms) | 84.3 / 102.9 | 69.5 / n/a | 67.7 / 68.8 | 72.3 / 74.9 |

GoTTH web run 2: the save step timed out because the web server kept run 1's edit, so the title was already `Bench edit` and the canvas did not change. Not an app failure.

## Controlled check: Wails with LiteGraph (graph-wails-lg)

Same Wails app, Svelte panel and bench as graph-wails; only the canvas is swapped for GoTTH's LiteGraph code (graph.js and geom.js reused, one 3-line hook added). Coordinator clean runs, run 1 / run 2.

| | Wails + LiteGraph desktop | Wails + LiteGraph web |
|---|---|---|
| Ready (ms) | 647 / 613 | 384 / 382 |
| Center node (ms) | 57 / 65 | 57 / 56 |
| Pan max gap (ms) | 5 / 9 | 4.6 / 6.1 |
| Pan p95 gap (ms) | 5 / 6 | 1.8 / 1.7 |
| Zoom-out max gap (ms) | 10 / 9 | 2.6 / 1.7 |
| Zoom-out p95 gap (ms) | 8 / 7 | 1.5 / 1.6 |
| Visible nodes at 5% | 4899 / 4899 | 4300 / 4300 |
| Select median (ms) | 67.5 / 75 | 66.7 / 66.7 |
| Save (ms) | 69 / 65 | 67 / 67 |

Wails + LiteGraph lands with GoTTH + LiteGraph on every row (desktop ready 613 to 647 vs 562 to 580; zoom-out max gap 9 to 10 vs 7 to 8; select 68 to 75 vs 58). The graph-wails slowness is Svelte Flow's one-component-per-node design, not Wails.
