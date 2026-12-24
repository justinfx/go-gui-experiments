# Blind style judgement, seventh addenda pass (2026-12-24)

Method as in `results/judge-addenda6/style_blind.md`: sixteen desktop apps (adds `wails-fluid`), inputs `results/screenshots/<id>-desktop.png` cropped 64 px top and 80 px bottom (PIL), fresh random labels (`label_map.json`). FluidUI shot in the same state as the others (dark, table view, nothing selected, `GGUIX_SHOT_IDENTITY=demo@workstation`).

Two changes, after a first attempt had to be thrown out (`void/`): each label is printed on a strip above its image, and the judge (`claude-sonnet-5-5`) ran as a separate process that could only read the images, with no project or conversation context.

| Label | App | Score | Notes (judge's) |
|---|---|---|---|
| H | mygoui | 5 | Clean and consistent. The labels are aligned, the stock bars and sort header are tidy, and the Save button is a clear primary action. The form controls are well sized. Only the "Select an item" text crowds the ID row slightly. |
| Q | wails-fluid | 4 | Cohesive navy theme with a good calendar field and a full-width form. Dense rows and a stray handle by the scrollbar. |
| S | nsgo | 4 | Polished controls, including the primary Table button, the date field with its icon, and a blue Save. The Stock column is clipped on the right, with stray characters visible. |
| J | mygo | 3.5 | Refined controls and no clipping in the form. SKU values are truncated with "…" in some rows. Form rows are cramped and the labels are bold. |
| K | wails | 3.5 | Nearly identical to J. It has the same truncated SKUs and tight form spacing, with good control quality otherwise. |
| R | gotth-glaze | 3 | Tidy toolbar and table. The form has awkward wrapping of the Discontinued radio and the slider sits ambiguously between rows. SKUs are truncated. |
| F | miqt-gotth | 3 | Same layout as R. The truncated SKUs, the wrapped radio and the misaligned slider hold it back. |
| D | gotth | 3 | Same as R and F, plus a menu bar. SKUs are truncated and the form wraps. |
| Y | shirei | 3 | Consistent navy theme and a complete form. The menu buttons are tiny, the sort header shows an odd arrow, and there is no Category dropdown arrow. Buttons are small and weak. |
| G | gophics | 3 | The orange accent and rounded segmented toggle look stylish. Form labels are very dim and Save is almost unreadable. Header text is low contrast and the Category dropdown is empty. |
| T | gogui | 2.5 | Good table and styling, but the right form panel is clipped. The Discontinued option and the Clear button are cut off and the inputs run off-screen. |
| Z | gogui-fit | 2.5 | Stacked labels are consistent, but the Stock bars are heavy and garish. A footer "Offset / Jump" bar is crude, and the checkbox is oddly placed. |
| X | fyne | 2.5 | Vibrant blue Table button, but the Stock column is clipped to a sliver. The disabled buttons are nearly invisible and the layout feels cramped. |
| L | miqt | 2 | Mixed, native-looking controls, including a thin Name input and a tiny date field. Inconsistent form widths and tiny table headers. |
| C | iupgo | 2 | Table with heavy grid lines and a focus ring left on the search box. Form text is very dim and the Status radios spill past the panel edge. The Rating slider and the Restock date control are inconsistent. |
| M | cogent | 1.5 | Visibly broken. The Stock header is truncated ("Stoc"), the rating value is cut off ("0.(") and the Clear button is clipped. Form fields have no visible borders and the Notes box is unclear. |

Read scores as a ranking within this pass; single-pass scores vary by about half a point to a point. Author hands-on: FluidUI 5.
