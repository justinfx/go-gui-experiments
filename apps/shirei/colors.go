package main

import (
	"gguix/core"

	. "go.hasen.dev/shirei"
)

// hexColor converts a core palette hex string ("#2563EB") to Shirei's HSLA
// color vector (hue 0..360, saturation 0..100, lightness 0..100, alpha 0..1).
func hexColor(hex string) Vec4 {
	c := core.HexColor(hex)
	r, g, b := float32(c.R)/255, float32(c.G)/255, float32(c.B)/255
	mx := max(r, g, b)
	mn := min(r, g, b)
	l := (mx + mn) / 2
	var h, s float32
	if mx != mn {
		d := mx - mn
		if l > 0.5 {
			s = d / (2 - mx - mn)
		} else {
			s = d / (mx + mn)
		}
		switch mx {
		case r:
			h = (g - b) / d
			if g < b {
				h += 6
			}
		case g:
			h = (b-r)/d + 2
		default:
			h = (r-g)/d + 4
		}
		h *= 60
	}
	return Vec4{h, s * 100, l * 100, 1}
}
