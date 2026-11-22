# Capabilities: graph-nsgo

Legend: done (seen working), done-unverified (built, not driven by hand), partial, gap.

## 4.1 Window and layout
- Title, 1280x800 default, 1024x640 min: done (window shot).
- Toolbar Small/Large, Fit, zoom %, Find, theme: done (seen); Find Enter: done-unverified.
- Canvas 70% / panel 30% with draggable divider (`base.ResizablePanelGroup`): done (seen; drag of divider unverified).
- Status bar text: done (seen).

## 4.2 Canvas
- Background, dot grid (hidden below 30%), nodes with title bar, status dot, ports, port names, links as beziers in palette colors: done (seen, light and dark).
- Selection outline and selected links on top: done-unverified.
- Click select / empty clear / Esc: done-unverified (bench selection path works).
- Drag node, drag pan, wheel pan, Cmd/Ctrl+wheel zoom, pinch zoom about pointer, 10% to 400%: done-unverified. Wheel direction not checked by hand.
- Fit button and F key, 40 px margin: done (Fit on launch seen). Zoom range 2% to 400%; Fit shows the whole large graph.
- Culling and simplification: nodes and links outside the viewport are skipped (link culled by the bezier hull box). Below 40% no port names; below 20% no text, no ports, no status dots, and bodies and title bars drawn as plain rectangles without borders. Same-color shapes are drawn in paths of 200 subpaths (see the friction.md performance pass). Grid off below 30%. Drawing batched into one path per color.
- Launch fit, size switch reloads, clears selection, fits: done (launch seen); switch done-unverified.

## 4.3 Properties panel
- Select a node. / header + Loading… / Detail, late replies dropped by a selection generation: done (bench select step), visual unverified.
- Fields per param type (float slider + text, int NumberInput, bool checkbox, enum dropdown, string field), counts, cook time, updated, notes multiline: done-unverified. The int NumberInput clamps to Min..Max, so an out-of-range int error cannot be typed.
- Save / Revert, Unsaved changes, validation messages in Danger color, canvas title update: save path done (bench save step); visuals unverified.
- Discard dialog with Discard/Cancel: done-unverified.

## 4.4 Preferences
- Theme, window size, size via core.PrefsStore (size in Prefs.Search): done (prefs file honored at launch, seen in screenshots).

## 4.5 Targets
- desktop and web from one codebase: done. Web seen in headless Chrome.

## Screenshots
- graph-small-light.png, web-graph.png: taken.
- graph-large-dark.png, graph-selected-dark.png: taken (GGUIX_SELECT_ID env hook selects a node at launch).
