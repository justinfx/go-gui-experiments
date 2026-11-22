# Capabilities: graph-wails

| Requirement | State | How |
|---|---|---|
| Title, 1280x800, min 1024x640 | done | Wails window options |
| Toolbar: size, Fit, zoom %, Find, theme | done | shadcn Select/Button/Input; Find (Enter) selects first case-insensitive match and centers it |
| Canvas 70 / panel 30 with divider | done | paneforge Resizable |
| Status bar | done | |
| Canvas bg + dot grid, hidden below 30% | done | Svelte Flow Background, graph.Colors |
| Node look (header Kind, status dot, ports, names) | done | custom Svelte node type; exact handle positions from layout constants |
| Link 2 px bezier, CurveOffset | done | custom edge; graph.PortY and graph.CurveOffset mirrored in geom.ts (one-liners, needed per frame while dragging); heights come from Go Node.Height() |
| Selection outline + links in Selected and on top | done | selection flag in the affected node/edge data only; selected links zIndex 1 |
| Click select / click empty clears / Esc | done | verified headless |
| Drag node, links follow | done | verified headless |
| Pan by drag, wheel/two-finger | done | panOnScroll; drag verified headless |
| Zoom pinch / Cmd or Ctrl+wheel, 2-400%, Fit + F with 40 px margin | done | own wheel handler, about 10% per notch about the pointer; F verified headless; pinch and real wheel not verified |
| Culling + LOD | done | onlyRenderVisibleElements; <40% no port names (CSS); <20% a cheap node variant: box and title bar color only |
| Fit on launch, size switch reloads/clears/fits | done | |
| Panel: Select a node., header + Loading…, late replies ignored | done | sequence token per selection |
| Fields incl. float slider+text, int, bool, enum, string, counts, cook, updated, notes 3 lines | done | |
| Dirty, Save/Revert, validation errors, canvas update | done | verified headless (empty title error, rename shows on canvas) |
| Discard dialog on Revert / other selection | done | Cancel keeps edits verified headless |
| Prefs: size, theme, window size (desktop) | done | graph-prefs.json; web keeps none |
| desktop + web targets | done | Wails desktop and server mode |
| Bench both targets | done | |

Not verified by hand: real trackpad pinch and two-finger scroll, desktop-window interaction (no screen control used; checks were headless Chrome against the same UI, plus desktop bench and screenshots).
Large graph stays interactive when panning, but zooming out past the view of thousands of nodes stalls once (about 8 s desktop, 2 s Chrome) while Svelte Flow mounts them: partial on smoothness.
