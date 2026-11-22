# Graph test: author hands-on notes (macOS)

## MyGo native UI
- Check 1 (canvas: pan, trackpad scroll, pinch and Cmd+scroll zoom, node drag, select/clear, Fit and F, size switch, look): everything smooth and working.
- Check 2 (properties: loading state, rapid selection, param controls, dirty state, validation, save renames node, discard dialog, Find, themes): works great.

## GoTTH + LiteGraph
- Canvas and properties checks: everything ran great.

## NSGo
- Everything worked; the only problem: scrolling (panning) lags with the whole large graph in view.

## Wails + Svelte Flow
- Slow to start.
- Lag with the whole large graph in view, like NSGo, and a little while zooming in until close enough; after that the same as the others.
- Bug: clicking around nodes sometimes asks "Discard unsaved changes?" with nothing changed (the false dirty state the agent fixed for the bench, which it also hid in bench mode, so the bench never showed it).
- The only app that did not open on the active screen (with the mouse); it opened on the primary screen.
- After the coordinator's fix (slider edits only while touched; fresh controls per node): recheck passed, no false prompt.

## Style
- The author could not see style differences between the four apps. Expected: the canvas is drawn from the same core layout and palette in all four, and the toolbar and panel are a small part of the window.

## Wails + LiteGraph (controlled variant)
- Absolutely smooth, including the whole large graph in view.
