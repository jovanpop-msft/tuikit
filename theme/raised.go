package theme

import (
	"math"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

// RaisedStyle tints a title action without lowering its text's contrast.
func RaisedStyle(title tcell.Style) tcell.Style {
	r, g, b := title.GetBackground().RGB()
	foreground := title.GetForeground()
	fr, _, _ := foreground.RGB()
	if r < 0 || fr < 0 {
		return title.Bold(true)
	}
	bg := title.GetBackground()
	floor := min(4.5, titleContrast(bg, foreground))
	bestChange := int32(0)
	for _, target := range []int32{0, 255} {
		nr, ng, nb := (3*r+target)/4, (3*g+target)/4, (3*b+target)/4
		candidate := color.NewRGBColor(nr, ng, nb)
		if titleContrast(candidate, foreground) < floor {
			continue
		}
		change := max(nr-r, r-nr, ng-g, g-ng, nb-b, b-nb)
		if change > bestChange {
			bg, bestChange = candidate, change
		}
	}
	return On(bg, foreground).Bold(true)
}

func titleContrast(bg, fg color.Color) float64 {
	luminance := func(c color.Color) float64 {
		r, g, b := c.RGB()
		linear := func(v int32) float64 {
			x := float64(v) / 255
			if x <= 0.04045 {
				return x / 12.92
			}
			return math.Pow((x+0.055)/1.055, 2.4)
		}
		return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
	}
	a, b := luminance(bg), luminance(fg)
	return (max(a, b) + 0.05) / (min(a, b) + 0.05)
}
