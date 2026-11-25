package main

import (
	"strconv"

	"gguix/core"

	. "go.hasen.dev/shirei"
	. "go.hasen.dev/shirei/widgets"
)

// rows returns the Table's row slice: result row indexes 0..Total-1. The
// Table widget wants a []T; T is the row index and cells read the pager.
func (a *App) rows() []int {
	t := a.total()
	if t <= 0 {
		return nil
	}
	if len(a.rowIdx) < t {
		n := len(a.rowIdx)
		a.rowIdx = append(a.rowIdx, make([]int, t-n)...)
		for i := n; i < t; i++ {
			a.rowIdx[i] = i
		}
	}
	return a.rowIdx[:t]
}

func (a *App) item(row int) (core.Item, bool) { return a.pager.Row(row) }

type colSpec struct {
	label string
	width float32
	align Alignment
	cell  func(a *App, it core.Item, row int)
}

func textCell(s string) { Label(s) }

var colSpecs = []colSpec{
	{"ID", 80, AlignEnd, func(a *App, it core.Item, row int) { textCell(strconv.FormatInt(it.ID, 10)) }},
	{"SKU", 110, AlignStart, func(a *App, it core.Item, row int) { textCell(it.SKU) }},
	{"Name", 260, AlignStart, func(a *App, it core.Item, row int) {
		valueLabel("name-"+strconv.Itoa(row), it.Name)
	}},
	{"Category", 110, AlignStart, func(a *App, it core.Item, row int) { textCell(it.Category.String()) }},
	{"Price", 100, AlignEnd, func(a *App, it core.Item, row int) { textCell(core.FormatPrice(it.PriceCents)) }},
	{"Qty", 80, AlignEnd, func(a *App, it core.Item, row int) { textCell(strconv.Itoa(int(it.Quantity))) }},
	{"Stock", 120, AlignStart, func(a *App, it core.Item, row int) {
		stockBar(stockOf(it, a.palette()), "stock-"+strconv.Itoa(row), "")
	}},
	{"Status", 120, AlignStart, func(a *App, it core.Item, row int) {
		badge(badgeOf(it.Status, a.palette()), "status-"+strconv.Itoa(row))
	}},
	{"Rating", 110, AlignStart, func(a *App, it core.Item, row int) {
		stars(starsOf(it.Rating, a.palette()), "stars-"+strconv.Itoa(row))
	}},
	{"Updated", 150, AlignStart, func(a *App, it core.Item, row int) { textCell(core.FormatUpdated(it.UpdatedAt)) }},
	{"Featured", 80, AlignMiddle, func(a *App, it core.Item, row int) {
		if it.Featured {
			textCell("✓")
		}
	}},
}

// startColumn maps the horizontal scroll offset to the first shown column.
func (a *App) startColumn() int {
	x := float32(0)
	for i, cs := range colSpecs {
		if x+cs.width/2 > a.hscroll || i == len(colSpecs)-1 {
			return i
		}
		x += cs.width + 13
	}
	return 0
}

const tableContentW = 80 + 110 + 260 + 110 + 100 + 80 + 120 + 120 + 110 + 150 + 80 + 11*12 + 10 + 16 + 8 + 20

func (a *App) columns() []TableColumn[int] {
	cols := make([]TableColumn[int], len(colSpecs))
	for i, cs := range colSpecs {
		cs := cs
		label := cs.label
		if columnFields[i] != "" && a.tableSort.Column == i {
			if a.tableSort.Desc {
				label += " ▼"
			} else {
				label += " ▲"
			}
		}
		col := TableColumn[int]{
			Label: label, AccessName: "hdr-" + cs.label, Alignment: cs.align, Width: cs.width,
			Cell: func(row int) {
				it, ok := a.item(row)
				if !ok {
					Label("…")
					return
				}
				cs.cell(a, it, row)
			},
		}
		if columnFields[i] != "" {
			// Server-side sort: OrderRows returns rows as-is; Less only marks
			// the header clickable.
			col.Less = func(x, y int) bool { return x < y }
		}
		cols[i] = col
	}
	return cols
}

func (a *App) table() {
	Container(Attrs(Viewport), func() {
		ModAttrs(Focusable)
		FocusOnClick()
		if HasFocusWithin() {
			switch GetFrameInput().Key {
			case KeyUp:
				a.moveSelection(-1)
			case KeyDown:
				a.moveSelection(1)
			}
		}
		viewH := GetResolvedHeight()
		t := a.total()
		if t == 0 {
			Container(Attrs(Viewport, Center), func() { valueLabel("empty", "No items match.") })
			return
		}
		// Shirei's Table has no horizontal scrolling (and its vertical scrollbar
		// sits at the table's right edge), so the table stays pane-wide and
		// horizontal scrolling picks the first visible column. Header and body
		// move together because both are built from the same column slice.
		startCol := a.startColumn()
		tableHovered := false
		Container(Attrs(Grow(1), Expand, Extrinsic, Clip), func() {
			tableHovered = IsHovered()
			all := a.columns()
			local := TableSortState{Column: a.tableSort.Column - startCol, Desc: a.tableSort.Desc}
			before := local
			TableExt("table", TableAttrs[int]{
				RowHeight: tableRowH,
				SortState: &local,
				OrderRows: func(rows []int, column int, desc bool) []int { return rows },
				OnRow: func(index int, row int) {
					NextAccessName("row-" + strconv.Itoa(row))
					AssignAccess()
					if row == a.selectedRow {
						ModAttrs(BackgroundVec(CurrentColorScheme.List.Selected.Background))
					} else if IsHovered() {
						ModAttrs(BackgroundVec(CurrentColorScheme.List.Hovered.Background))
					}
					if IsClicked() {
						a.requestSelectRow(row)
					}
				},
				ScrollOffset: &a.tableScroll,
			}, all[startCol:], a.rows(), func(r int) any { return r })
			if local != before {
				col := local.Column + startCol
				if columnFields[col] != "" {
					a.tableSort = TableSortState{Column: col, Desc: local.Desc}
					a.prefs.SortBy = columnFields[col]
					a.prefs.SortDesc = local.Desc
					a.applyQuery()
				}
			}
		})
		// horizontal scrollbar (the framework's own ScrollBarExt, horizontal)
		Container(Attrs(Expand, FixHeight(12), Extrinsic, Clip), func() {
			ScrollOnInput()
			off := GetScrollOffset()
			maxX := max(0, tableContentW-GetResolvedWidth())
			if a.setH >= 0 {
				off[0] = min(a.setH, maxX)
				a.setH = -1
				SetScrollOffset(off)
			} else if tableHovered && GetFrameInput().Scroll[0] != 0 {
				off[0] = max(0, min(maxX, off[0]+GetFrameInput().Scroll[0]))
				SetScrollOffset(off)
			}
			a.hscroll = off[0]
			ScrollBarExt(ScrollBarAttrs{Horizontal: true})
			Element(Attrs(FixSize(tableContentW, 1)))
		})
		a.afterList(a.tableScroll, tableRowH, viewH-42)
	})
}

// --- cards ---

func (a *App) cardsList() {
	Container(Attrs(Viewport), func() {
		ModAttrs(Focusable)
		FocusOnClick()
		if HasFocusWithin() {
			switch GetFrameInput().Key {
			case KeyUp:
				a.moveSelection(-1)
			case KeyDown:
				a.moveSelection(1)
			}
		}
		viewH := GetResolvedHeight()
		t := a.total()
		if t == 0 {
			Container(Attrs(Viewport, Center), func() { valueLabel("empty", "No items match.") })
			return
		}
		Container(Attrs(Viewport, Pad4(8, 8, 0, 8)), func() {
			VirtualListViewExt(a.cardsKey, VirtualListAttrs{
				ItemCount:       max(t, 0),
				ItemKey:         func(i int) any { return i },
				ItemHeight:      func(i int, w float32) float32 { return cardSlotH },
				ItemView:        func(i int, w float32) { a.card(i) },
				OutScrollOffset: &a.cardsScroll,
			})
		})
		a.afterList(a.cardsScroll, cardSlotH, viewH-8)
	})
}

func (a *App) card(row int) {
	it, ok := a.item(row)
	pal := a.palette()
	sch := CurrentColorScheme
	Container(Attrs(Expand, FixHeight(cardSlotH), Pad4(0, 0, cardGap, 0)), func() {
		Container(Attrs(Row, Expand, FixHeight(cardH), Pad(12), Gap(12), CrossMid, Corners(8),
			BorderWidth(1), BorderColorVec(sch.Surfaces.Panel.Border), BackgroundVec(sch.Surfaces.Panel.Background)), func() {
			NextAccessName("card-" + strconv.Itoa(row))
			AssignAccess()
			selected := ok && row == a.selectedRow
			if selected {
				ModAttrs(BorderWidth(2), BorderColorVec(sch.FocusRing))
			}
			if IsClicked() {
				a.requestSelectRow(row)
			}
			if !ok {
				Label("Loading…", FontWeight(WeightBold))
				return
			}
			// category tile
			Container(Attrs(FixSize(48, 48), Corners(8), Center, BackgroundVec(hexColor(pal.Tile(it.Category)))), func() {
				Label(core.CategoryInitial(it.Category), FontWeight(WeightBold), FontSize(18), TextColorVec(hexColor(pal.TileText)))
			})
			// middle column
			Container(Attrs(Grow(1), Expand, Extrinsic, Clip, Gap(2)), func() {
				valueLabel("card-name-"+strconv.Itoa(row), it.Name, FontWeight(WeightBold))
				Label(it.SKU+" · "+it.Category.String(), TextColorVec(sch.List.Muted), FontSize(12))
				Container(Attrs(Expand, Clip), func() {
					Label(core.NotesPreview(it.Notes), TextColorVec(sch.List.Muted), FontSize(12))
				})
				Container(Attrs(Row, Gap(6), CrossMid), func() {
					badge(badgeOf(it.Status, pal), "card-status-"+strconv.Itoa(row))
					if it.Featured {
						chip("Featured", pal.Featured)
					}
				})
			})
			// right column
			Container(Attrs(FixWidth(170), Gap(4), CrossAlign(AlignEnd)), func() {
				valueLabel("card-price-"+strconv.Itoa(row), core.FormatPrice(it.PriceCents), FontWeight(WeightBold), FontSize(16))
				stars(starsOf(it.Rating, pal), "")
				stockBar(stockOf(it, pal), "", core.StockLabel(it.Quantity))
			})
		})
	})
}
