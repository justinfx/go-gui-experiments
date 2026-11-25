# Blind style judgement, sixth addenda pass (2026-11-25)

Same method as `results/judge-addenda5/style_blind.md`: fifteen desktop apps (adds `shirei`), inputs `results/screenshots/<id>-desktop.png` cropped 64 px top and 80 px bottom (PIL), fresh random labels (`label_map.json`), Sonnet judge given only copies of the images. Shirei shot in the same state as the others (dark, table view, nothing selected, `GGUIX_SHOT_IDENTITY=demo@workstation`). This judge used half points.

| Label | App | Score | Notes (judge's, condensed) |
|---|---|---|---|
| Y | mygoui | 4.5 | Fully aligned form, nothing truncated, steppers and date controls match the theme. |
| E | gophics | 4 | Cohesive accent, even rows, no clipping; category shows only an arrow. |
| F | mygo | 4 | Aligned; SKU truncated, labels slightly high. |
| K | shirei | 3.5 | Consistent tinted-slate palette, tidy form, rating value shown; small type, boxy menu buttons, odd sort badge on ID, category dropdown shrunk to a chip. |
| W | nsgo | 3.5 | Strong form; Stock column cut off at the panel edge. |
| V | wails | 3.5 | Clean toolbar; labels above fields, SKU truncated, flat Save. |
| B | gotth-glaze | 3 | SKU truncated, wrapped radios, cramped rating. |
| H | gotth | 3 | As B, plus a plain menu bar. |
| T | gogui-fit | 3 | Heavy table borders, dense stacking. |
| N | miqt-gotth | 2.5 | As B, plus a white scrollbar track. |
| U | iupgo | 2.5 | Heavy gridlines, mixed native look. |
| S | miqt | 2.5 | Mixed, unfinished native feel, tiny fields. |
| L | fyne | 2.5 | Stock column cut off, clashing blue button. |
| A | cogent | 2 | Clipping, ghosted form, inconsistent styling. |
| Q | gogui | 2 | Form runs off the right edge, low-contrast labels. |

Read scores as a ranking within this pass. Compared with pass 5, Gophics moved up (3 to 4) and NSGo down (4 to 3.5), so single-pass scores vary by about half a point to a point. Shirei places in the group just below the top three, tied with NSGo and Wails. Author hands-on: Shirei 3.5, "or almost 4".
