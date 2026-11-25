package main

import (
	"fmt"
	"strconv"

	"gguix/core"

	. "go.hasen.dev/shirei"
	. "go.hasen.dev/shirei/widgets"
)

// Custom cell models. The render functions below draw exactly these values,
// and expose them through access names/values so tests can read them back
// from Shirei's access tree.

type stockModel struct {
	Fraction float64
	Track    string
	Fill     string
	Qty      int32
}

func stockOf(it core.Item, pal core.Palette) stockModel {
	return stockModel{
		Fraction: core.StockFraction(it.Quantity),
		Track:    pal.StockTrack,
		Fill:     pal.StockFillFor(it.Quantity),
		Qty:      it.Quantity,
	}
}

type badgeModel struct {
	Text       string
	Background string
	Color      string
}

func badgeOf(s core.Status, pal core.Palette) badgeModel {
	b := pal.Badge(s)
	return badgeModel{Text: s.String(), Background: b.Background, Color: b.Text}
}

type starsModel struct {
	Full, Half, Empty int
	Filled, EmptyCol  string
	Text              string
}

func starsOf(r float32, pal core.Palette) starsModel {
	f, h, e := core.Stars(r)
	return starsModel{Full: f, Half: h, Empty: e, Filled: pal.StarFilled, EmptyCol: pal.StarEmpty, Text: core.FormatRating(r)}
}

const stockBarW, stockBarH = 80, 8

// stockBar draws the track + fill bar. label is drawn left (cards) or the
// quantity right (table).
func stockBar(m stockModel, accessName string, labelLeft string) {
	Container(Attrs(Row, CrossMid, Gap(6), NoAnimate), func() {
		if accessName != "" {
			NextAccessName(accessName)
			NextAccessValue(strconv.FormatFloat(m.Fraction, 'f', 4, 64) + " " + m.Fill)
			AssignAccess()
		}
		if labelLeft != "" {
			Label(labelLeft)
		}
		Container(Attrs(FixSize(stockBarW, stockBarH), Corners(stockBarH/2), BackgroundVec(hexColor(m.Track)), Clip), func() {
			w := float32(m.Fraction) * stockBarW
			if w > 0 {
				Element(Attrs(FixSize(max(w, stockBarH), stockBarH), Corners(stockBarH/2), BackgroundVec(hexColor(m.Fill))))
			}
		})
		if labelLeft == "" {
			Label(strconv.Itoa(int(m.Qty)))
		}
	})
}

func badge(m badgeModel, accessName string) {
	Container(Attrs(Pad2(1, 8), Corners(999), BackgroundVec(hexColor(m.Background))), func() {
		if accessName != "" {
			NextAccessName(accessName)
			NextAccessValue(m.Text + " " + m.Background + " " + m.Color)
			AssignAccess()
		}
		Label(m.Text, FontSize(11), TextColorVec(hexColor(m.Color)))
	})
}

func chip(text string, c core.BadgeColors) {
	Container(Attrs(Pad2(1, 8), Corners(999), BackgroundVec(hexColor(c.Background))), func() {
		Label(text, FontSize(11), TextColorVec(hexColor(c.Text)))
	})
}

// Stars use the bundled Typicons star (icon glyphs fill the em box, so
// FontSize(12) draws a 12 px star; the text "★" glyph drew much smaller).
const starFont = 12

func stars(m starsModel, accessName string) {
	Container(Attrs(Row, CrossMid, Gap(1), NoAnimate), func() {
		if accessName != "" {
			NextAccessName(accessName)
			NextAccessValue(fmt.Sprintf("%d %d %d", m.Full, m.Half, m.Empty))
			AssignAccess()
		}
		filled := hexColor(m.Filled)
		empty := hexColor(m.EmptyCol)
		for i := 0; i < 5; i++ {
			switch {
			case i < m.Full:
				Icon(TypStar, FontSize(starFont), TextColorVec(filled))
			case i < m.Full+m.Half:
				// Half star: empty star with the left half of a filled star
				// floated over it and clipped.
				Container(Attrs(NoAnimate), func() {
					Icon(TypStar, FontSize(starFont), TextColorVec(empty))
					w := GetResolvedWidth()
					h := GetResolvedHeight()
					if w > 0 {
						Container(Attrs(Float(0, 0), FixSize(w/2, h), Clip, NoAnimate), func() {
							Icon(TypStar, FontSize(starFont), TextColorVec(filled))
						})
					}
				})
			default:
				Icon(TypStar, FontSize(starFont), TextColorVec(empty))
			}
		}
		Label(" " + m.Text)
	})
}
