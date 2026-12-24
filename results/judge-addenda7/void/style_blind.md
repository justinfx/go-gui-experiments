# Blind style judgement, seventh addenda pass (2026-12-24)

Same method as `results/judge-addenda6/style_blind.md`: sixteen desktop apps (adds `wails-fluid`), inputs `results/screenshots/<id>-desktop.png` cropped 64 px top and 80 px bottom (PIL), fresh random labels (`label_map.json`), Sonnet judge given only copies of the images and the same prompt. FluidUI shot in the same state as the others (dark, table view, nothing selected, `GGUIX_SHOT_IDENTITY=demo@workstation`). This judge used whole points.

| Label | App | Score | Notes (judge's, condensed) |
|---|---|---|---|
| S | gophics | 5 | Dense but orderly, cohesive slate and purple palette, well-aligned form and controls. Bottom row cut off; scrollbar and splitter grip overlap the Stock column. |
| F | mygoui | 5 | Calm and well spaced, clean borderless table, pinned action bar. Right-aligned labels vary in brightness. |
| P | nsgo | 4 | Crisp, native-feeling controls, consistent rows and form. A column past Stock is sliced at the pane edge. |
| V | miqt | 4 | Distinctive and consistent, good typography, no clipping. Disabled labels nearly unreadable, some off-center. |
| E | gotth | 3 | Refined controls and clear type. SKUs truncated, status radios wrap, Rating detached from its slider. |
| N | mygo | 3 | Same style and defects as E. |
| G | wails | 3 | Sharp and consistent. SKUs truncated, lower form cramped, Stock bars clipped. |
| L | gotth-glaze | 3 | Much like G: clean controls, truncated SKUs, squeezed form, clipped Stock bars. |
| A | shirei | 3 | Legible, orderly table, nothing truncated. Small boxed menu buttons, doubled sort arrow, thick splitter. |
| B | miqt-gotth | 2 | As E, plus stark white scrollbar tracks. |
| C | gogui-fit | 2 | Tidy toolbar, heavy gridlines, clipped Stock bars, crowded form. |
| X | cogent | 2 | Clean table; undersized, mismatched form controls. |
| D | iupgo | 2 | Bright boxed headers, full grid, no visible Stock column. |
| H | fyne | 2 | Stock column cut, tight spacing, illegible disabled text. |
| Z | gogui | 2 | Attractive table; the form runs off the right edge. |
| U | wails-fluid | 1 | Poor alignment, clipped Stock, invisible form fields. |

Read scores as a ranking within this pass; single-pass scores vary by about half a point to a point.
