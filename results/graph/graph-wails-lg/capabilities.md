# Capabilities: graph-wails-lg

Everything outside the canvas is the graph-wails code unchanged (toolbar, panel with the touched-only slider fix, status bar, prefs, theme, bench steps and probe, both targets). Canvas behavior is GoTTH's graph.js.

| Requirement | State | How |
|---|---|---|
| Window, toolbar, panel, status bar, prefs, both targets | done | as graph-wails |
| Canvas, grid (line grid, hidden below 30%), node and link look | done | graph.js canvas drawing with graph.Colors |
| Selection outline, selected links in Selected on top | done | graph.js |
| Click select, click empty clears, Esc, dirty guard with Cancel | done | graph.js processSelect calls the app's guard; verified headless |
| Drag node, links follow; drag/wheel pans | done | LiteGraph; verified headless |
| Zoom Ctrl/Cmd+wheel, pinch, 2-400%, Fit/F 40 px margin | done | graph.js wheel and gesture handlers; Ctrl+wheel steps are graph.js's (exp(-0.01*deltaY), about 2.7x per 100 px notch), not the 10% of graph-wails |
| Culling and LOD | done | LiteGraph culls nodes; graph.js culls links by bounding box; <40% no port names, <20% title bars only |
| Find, save updates canvas title and status | done | verified headless |

Not verified: real trackpad pinch and two-finger scroll, hands-on desktop interaction.
