# Capabilities: graph-gotth

Verified on web by `tests/browser/ui.mjs` (headless Chrome, 32 checks pass) and on desktop by bench mode and screenshots. No hands-on clicking was done in the desktop window.

| Requirement | State | How |
|---|---|---|
| 4.1 title, 1280x800, min 1024x640 | done | webview SetSize with HintNone and HintMin |
| Toolbar: size, Fit, zoom %, Find, theme | done | shadcn ToggleGroup, Button, Input, NativeSelect |
| Canvas 70% / panel 30%, divider | done | shadcn Resizable |
| Status bar | done | counts, zoom, selection title, last Detail/Update ms |
| Grid, pans and zooms, hidden < 30% | done | 20-unit line grid in `onDrawBackground` |
| Node look, ports, status dot | done | custom `drawNode`, geometry from Go (Width, Height, InputPos, OutputPos) |
| Links 2 px bezier, CurveOffset | done | Go sends CurveOffset measured as max(min, k*dx), checked by a Go test; one Path2D per color |
| Selection outline, selected links on top | done | selected links stroked last in Selected; selected node brought to front |
| Click select, click empty / Esc clear | done (web verified) | |
| Drag node, links follow | done (web verified) | LiteGraph node drag |
| Drag pan, wheel pan, Ctrl/Cmd wheel zoom about pointer, 2% to 400% | done (web verified) | |
| Pinch | partial | Chrome pinch (ctrl+wheel) path tested via ctrl+wheel; WKWebView `gesturechange` path untested by hand |
| Fit and F, 40 px margin | done | |
| Large graph culling / simplification | done | nodes culled by LiteGraph (CSS-pixel visible area), links culled by control-polygon box; below 40% no port names, below 20% title bars only (plain rects, no text, no ports) |
| Launch fitted; size switch reloads, clears, fits | done | |
| 4.3 panel: empty, header + Loading, late replies ignored | done | `X-Node-Id` header checked in `htmx:beforeSwap` |
| Fields and controls | done | float: native range + text kept in sync; int number; bool shadcn checkbox; enum select; string input |
| Dirty, Save, validation errors, reload, canvas update | done (web verified) | errors re-rendered by templ under each field in destructive color |
| Revert / reselect while dirty asks Discard/Cancel | done (web verified) | shadcn AlertDialog; bench never triggers it (bench selects without the guard) |
| 4.4 prefs: size, theme, window size | done | core.PrefsStore `graph-gotth`; size in Prefs.Search (see friction); window size posted from JS on resize (not verified by hand) |
| 4.5 desktop and web targets | done | |
| Bench both targets | done | |

Not verified: hands-on trackpad and pinch in the desktop window, divider drag, window-size persistence across desktop runs.
