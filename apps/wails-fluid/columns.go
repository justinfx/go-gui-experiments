package main

import (
	"strconv"

	"gguix/core"
)

type cellKind uint8

const (
	cellText cellKind = iota
	cellStock
	cellStatus
	cellStars
)

type column struct {
	title  string
	width  float64
	right  bool
	center bool
	kind   cellKind
	sort   core.SortField
	text   func(core.Item) string
}

// tableColumns returns a fresh set, because a user resize changes the widths.
func tableColumns() []column {
	return []column{
		{title: "ID", width: 80, right: true, sort: core.SortID, text: func(it core.Item) string { return strconv.FormatInt(it.ID, 10) }},
		{title: "SKU", width: 110, sort: core.SortSKU, text: func(it core.Item) string { return it.SKU }},
		{title: "Name", width: 260, sort: core.SortName, text: func(it core.Item) string { return it.Name }},
		{title: "Category", width: 110, sort: core.SortCategory, text: func(it core.Item) string { return it.Category.String() }},
		{title: "Price", width: 100, right: true, sort: core.SortPrice, text: func(it core.Item) string { return core.FormatPrice(it.PriceCents) }},
		{title: "Qty", width: 80, right: true, sort: core.SortQuantity, text: func(it core.Item) string { return strconv.Itoa(int(it.Quantity)) }},
		{title: "Stock", width: 120, kind: cellStock, sort: core.SortQuantity, text: func(it core.Item) string { return strconv.Itoa(int(it.Quantity)) }},
		{title: "Status", width: 120, kind: cellStatus, sort: core.SortStatus, text: func(it core.Item) string { return it.Status.String() }},
		{title: "Rating", width: 110, kind: cellStars, sort: core.SortRating, text: func(it core.Item) string { return core.FormatRating(it.Rating) }},
		{title: "Updated", width: 150, sort: core.SortUpdated, text: func(it core.Item) string { return core.FormatUpdated(it.UpdatedAt) }},
		{title: "Featured", width: 80, center: true, sort: core.SortFeatured, text: func(it core.Item) string {
			if it.Featured {
				return "✓"
			}
			return ""
		}},
	}
}

func columnsWidth(cols []column) float64 {
	w := 0.0
	for _, c := range cols {
		w += c.width
	}
	return w
}

// headerLabel is a column title with the sort marker when it is active.
func headerLabel(c column, q core.Query) string {
	by := q.SortBy
	if by == "" {
		by = core.SortID
	}
	switch {
	case c.sort != by:
		return c.title
	case q.Desc:
		return c.title + " ▼"
	}
	return c.title + " ▲"
}
