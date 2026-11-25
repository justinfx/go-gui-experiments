# Fix pass 1 (Shirei)

### 1. Table scrollbars and unreachable columns
- Cause: app. The table sat inside a fixed-width (about 1450 px) box in a scrolling viewport, so the Table's own vertical scrollbar (stock `ScrollBars` overlay in its VirtualList) was at the box's right edge, off-screen. The wrapper had no horizontal scrollbar, and horizontal wheel input never reached it.
- Fix: the table is now as wide as the pane, so Shirei's own vertical scrollbar is visible. Below it is a 12 px strip with Shirei's `ScrollBarExt{Horizontal: true}`, which also takes trackpad horizontal scrolling over the table. Its offset picks the first visible column (`columns[startCol:]`). Header and body come from the same column slice, so they move together; the sort index is remapped. Compromise: horizontal scrolling moves a whole column at a time, not pixel by pixel, because Shirei's `Table` cannot scroll sideways. Column resize is still a gap (framework).

### 2. Stars too small
- Cause: app. The text glyph "★" at FontSize(12) has ink much smaller than its 12 px em box.
- Fix: use Shirei's bundled Typicons `TypStar` icon at 12 px; icon glyphs fill the em. The half star is still a clipped overlay.

### 3. Cards to Table scrolled to row 1
- Cause: app (driven by framework behavior). `TableAttrs.ScrollOffset` restores `*ScrollOffset` when the Table remounts. That restore beat the posted scroll command, so the remounted table went to the stale offset 0 and loaded from the top.
- Fix: `setView` now writes the target offset (selected row × row height) into the table and cards offsets before the new view mounts. Checked headless: the visible range stays on the selected row from the first frame, and row 0 is never built.

### 4. Form shifted or clipped when a field gets focus
- Cause: app. Text inputs default to a minimum width of about 10em, plus a fixed slider and a non-wrapping radio row. In a narrow panel the form was wider than its scroll viewport. Focusing a field scrolled the viewport sideways to reveal the caret, and the offset stayed.
- Fix: input min width 60 px, slider 140 px, radio row wraps. The form viewport resets any horizontal offset to 0 every frame, so it only ever scrolls vertically.

### 5. Export progress width jump
- Cause: app. The percentage label was content-sized.
- Fix: the label sits in a fixed 40 px right-aligned box; the bar was already fixed at 200 px.

### 6. Harsh light theme
- Cause: our choice of a framework role. The near-white buttons are Shirei's default `LightColorScheme` button colors (widgets/theme.go). The dark bluish strip behind them was Shirei's `SurfaceToolbar` role (`214,24,27`), which the app opted into for the menu row, toolbar and status bar. Shirei's documented default app background is `SurfaceCanvas` (tutorial §6, Appearance).
- Fix: the menu row, toolbar and status bar no longer use `UseSurface(SurfaceToolbar)` and inherit the default Canvas surface. Buttons are unchanged: they are the framework's default look.

Verification: `make test` gives `GGUIX_TESTS passed=12 failed=0 not_feasible=0`. A desktop bench completed. Screenshot: `screenshots/table-fixpass1.png`.

# Fix pass 2 (Shirei)

### 4 (again). Form text inputs grow with the panel but never shrink
- Cause: Shirei's behavior, exposed by the app's layout. A default `TextInput` fills its parent (`Expand`/`Grow`) but is not extrinsic, and lays out its inner content at its own previous frame's resolved width (`GetResolvedSize()` in widgets/textinput.go `ProcessTextInput`). That content then counts toward the field's intrinsic width, so after the panel widens the field's content keeps the wide width and the field cannot shrink below it. The panel and form rows themselves did shrink correctly: a headless probe showed the Name row going 358, 673, 358 px while the input went 318, 1154, 1154 px.
- Fix (app): each form row reads its own resolved width, which tracks the panel, and the fields are pinned to that width with `TextInputAttrs{MinWidth: rowWidth - label, FixedWidth: true}`. FixedWidth also disables the self-feeding fill. Restock reserves room for its Clear button; Notes uses the same width.
- Test: `TestFormInputsTrackPanelWidth` (apps/shirei/form_width_test.go) renders headlessly at window widths 1100, 2000, 1100 and checks that the Name and Notes fields grow, then return to the narrow width, and stay equal. Result: 254, 569, 254 px. It failed before the fix (318, 1154, 1154).
- `make test`: `GGUIX_TESTS passed=13 failed=0 not_feasible=0` (T1 to T12 plus this regression test).
