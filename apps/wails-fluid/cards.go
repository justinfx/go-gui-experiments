package main

import (
	"gguix/core"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	cardH, cardGap = 96.0, 8.0
	cardPad        = 12.0
	cardRowH       = cardH + cardGap
	cardRightW     = 160.0
)

// cardModel is the text a card shows, so tests read what the painter draws.
type cardModel struct {
	name, sub, notes, price, stock, initial string
	status                                  badge
	featured                                bool
	bar                                     stockBar
	stars                                   starRow
}

func cardFor(it core.Item, dark bool) cardModel {
	return cardModel{
		name: it.Name, sub: it.SKU + " · " + it.Category.String(), notes: core.NotesPreview(it.Notes),
		price: core.FormatPrice(it.PriceCents), stock: core.StockLabel(it.Quantity), initial: core.CategoryInitial(it.Category),
		status: statusBadgeFor(it.Status, dark), featured: it.Featured,
		bar: stockBarFor(it.Quantity, dark), stars: starsFor(it.Rating, dark),
	}
}

func (a *App) paintCard(r *fluidui.Renderer, i int, b fluidui.Rect, s fluidui.VirtualRowState) {
	t := &r.Theme
	card := fluidui.Rect{X: b.X, Y: b.Y, W: b.W, H: cardH}
	radius := t.Corner(fluidui.RadiusLG)
	r.Fill(card, radius, t.Card)
	if i == a.selRow {
		r.Border(card, radius, 2, t.Primary)
	} else {
		r.Border(card, radius, 1, t.Border)
	}
	in := card.Inset(cardPad)
	it, ok := a.pager.Row(i)
	if !ok {
		drawFitted(r, fluidui.Rect{X: in.X + 60, Y: in.Y, W: in.W - 60, H: 18}, "Loading…", 14, 700, t.CardForeground)
		return
	}
	k, m := inksFor(t.Dark), cardFor(it, t.Dark)

	tile := fluidui.Rect{X: in.X, Y: in.Y + (in.H-48)/2, W: 48, H: 48}
	r.Fill(tile, 10, k.tiles[it.Category])
	r.Text(tile, m.initial, 20, 700, k.tileText, true)

	right := in.X + in.W
	mid := fluidui.Rect{X: tile.X + 60, Y: in.Y - 2, H: 18}
	mid.W = max(0, right-cardRightW-12-mid.X)
	drawFitted(r, mid, m.name, 14, 700, t.CardForeground)
	drawFitted(r, fluidui.Rect{X: mid.X, Y: in.Y + 17, W: mid.W, H: 16}, m.sub, 12, 400, t.MutedForeground)
	drawFitted(r, fluidui.Rect{X: mid.X, Y: in.Y + 34, W: mid.W, H: 16}, m.notes, 12, 400, t.MutedForeground)
	chipY := in.Y + 63
	w := drawBadge(r, mid.X, chipY, 11, m.status)
	if m.featured {
		drawBadge(r, mid.X+w+6, chipY, 11, featuredChip(t.Dark))
	}

	drawRight(r, right, in.Y-2, 22, m.price, 17, 700, t.CardForeground)
	sw := starsWidth + 4 + textWidth(r, m.stars.text, 12, 400)
	drawStars(r, right-sw, in.Y+34, 12, m.stars, t.CardForeground)
	drawStockBar(r, right-stockBarW, in.Y+62, m.bar)
	drawRight(r, right-stockBarW-6, in.Y+53, 18, m.stock, 12, 400, t.CardForeground)
}
