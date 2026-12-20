package theme

import (
	"math"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

// minTextContrast is WCAG AA's floor for body text.
const minTextContrast = 4.5

func TestRaisedStylePreservesTitleContrastAndDefaultColors(t *testing.T) {
	saved := *Active()
	t.Cleanup(func() { SetPalette(saved) })
	for _, p := range []Palette{Default, Light, MC, MCRetro} {
		SetPalette(p)
		for _, title := range []tcell.Style{StyleTitleActive(), StyleTitleInactive()} {
			raised := RaisedStyle(title)
			floor := min(4.5, contrastRatio(title.GetBackground(), title.GetForeground()))
			if contrastRatio(raised.GetBackground(), raised.GetForeground()) < floor ||
				raised.GetForeground() != title.GetForeground() || raised != raised.Bold(true) {
				t.Fatal("raised title action lost contrast, foreground or emphasis")
			}
		}
	}
	if got := RaisedStyle(tcell.StyleDefault); got != tcell.StyleDefault.Bold(true) {
		t.Fatal("terminal-default colors must keep their identity")
	}
}

// paletteFloor lowers the floor for a palette that reproduces a terminal's own
// colours. MC is mc in the Tango palette, where nothing dark is black: Tango's
// black on its green (mc's found-match pair) is 3.58:1 and on its cyan 3.59:1,
// so 4.5 is out of reach for any faithful mc skin there. The floor is still
// that pair, so a style reading worse than mc itself does — white on the cyan
// status bar, 3.52:1 — fails.
var paletteFloor = map[string]float64{
	"MC": contrastRatio(tangoColors.Black, tangoColors.Green),
}

// Retro intentionally matches MC's white-on-cyan menus (3.188:1). This fixed
// criterion applies only to these new menu pairs, never other text or palettes.
var paletteStyleFloor = map[[2]string]float64{
	{"MCRetro", "StyleMenuBarOpen"}:       3.18,
	{"MCRetro", "StylePopupMenu"}:         3.18,
	{"MCRetro", "StylePopupMenuShortcut"}: 3.18,
}

// contrastExempt names the styles whose foreground is not text to be read, so
// the floor does not apply: disabled controls (WCAG exempts inactive UI),
// frame lines and the chart's dot grid, which recede on purpose.
var contrastExempt = map[string]bool{
	"StyleBorder":          true,
	"StyleActiveBorder":    true,
	"StyleDisabled":        true,
	"StyleControlDisabled": true,
	"StyleDialogLine":      true,
	"StyleMenuLine":        true,
	"StyleScrollThumb":     true,
	"StyleButtonDisabled":  true,
	"StyleChartGrid":       true,
	"StyleTooltipBorder":   true,
}

// styleFuncs is every Style* function, by name. A new one belongs here: the
// contrast test only checks what it is given.
var styleFuncs = map[string]func() tcell.Style{
	"StyleDefault":              StyleDefault,
	"StylePanel":                StylePanel,
	"StyleBorder":               StyleBorder,
	"StyleActiveBorder":         StyleActiveBorder,
	"StyleMenuBar":              StyleMenuBar,
	"StyleMenuBarOpen":          StyleMenuBarOpen,
	"StylePopupMenu":            StylePopupMenu,
	"StylePopupMenuShortcut":    StylePopupMenuShortcut,
	"StyleDisabled":             StyleDisabled,
	"StyleStatusBar":            StyleStatusBar,
	"StyleStatusBarButton":      StyleStatusBarButton,
	"StyleSelected":             StyleSelected,
	"StyleTreeSelected":         StyleTreeSelected,
	"StyleTreeCurrent":          StyleTreeCurrent,
	"StyleTreeCurrentSelected":  StyleTreeCurrentSelected,
	"StyleMenuSelected":         StyleMenuSelected,
	"StyleMenuBarEmphasis":      StyleMenuBarEmphasis,
	"StyleAlert":                StyleAlert,
	"StyleSearchMatch":          StyleSearchMatch,
	"StyleDialog":               StyleDialog,
	"StyleButton":               StyleButton,
	"StyleButtonActive":         StyleButtonActive,
	"StyleInput":                StyleInput,
	"StyleToolbarInput":         StyleToolbarInput,
	"StyleControlDisabled":      StyleControlDisabled,
	"StyleDialogDim":            StyleDialogDim,
	"StyleDialogLine":           StyleDialogLine,
	"StyleDialogAccent":         StyleDialogAccent,
	"StyleDialogError":          StyleDialogError,
	"StyleMenuDim":              StyleMenuDim,
	"StyleMenuLine":             StyleMenuLine,
	"StyleActiveBlock":          StyleActiveBlock,
	"StyleScrollThumb":          StyleScrollThumb,
	"StyleButtonDisabled":       StyleButtonDisabled,
	"StyleGridHeader":           StyleGridHeader,
	"StyleGridRow":              StyleGridRow,
	"StyleGridRowAlt":           StyleGridRowAlt,
	"StyleGridItem":             StyleGridItem,
	"StyleGridEmphasis":         StyleGridEmphasis,
	"StyleGridSelected":         StyleGridSelected,
	"StyleGridInactiveSelected": StyleGridInactiveSelected,
	"StyleEditorCurrentLine":    StyleEditorCurrentLine,
	"StyleGridStatus":           StyleGridStatus,
	"StyleChartPlot":            StyleChartPlot,
	"StyleChartGrid":            StyleChartGrid,
	"StyleChartAxis":            StyleChartAxis,
	"StyleTooltip":              StyleTooltip,
	"StyleTooltipBorder":        StyleTooltipBorder,
	"StyleChartSection":         StyleChartSection,
	"StyleChartSectionText":     StyleChartSectionText,
	"StyleChartTitle":           StyleChartTitle,
}

var palettes = map[string]Palette{"Default": Default, "Light": Light, "MC": MC, "MCRetro": MCRetro}

// relativeLuminance is WCAG 2's relative luminance of an RGB colour.
func relativeLuminance(c color.Color) float64 {
	r, g, b := c.RGB()
	lin := func(v int32) float64 {
		s := float64(v) / 255
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}

// contrastRatio is WCAG 2's contrast ratio of two colours, 1 to 21.
func contrastRatio(a, b color.Color) float64 {
	la, lb := relativeLuminance(a), relativeLuminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

func TestContrastRatioMatchesWCAG(t *testing.T) {
	black, white := tcell.NewRGBColor(0, 0, 0), tcell.NewRGBColor(255, 255, 255)
	if got := contrastRatio(black, white); math.Abs(got-21) > 0.01 {
		t.Errorf("black on white = %.2f, want 21", got)
	}
	// VGA cyan under white: B1 of the 2026-11-04 review.
	if got := contrastRatio(white, tcell.NewRGBColor(0, 170, 170)); math.Abs(got-2.9) > 0.05 {
		t.Errorf("white on VGA cyan = %.2f, want about 2.9", got)
	}
}

// Every text style, in every palette, must read: a foreground hard-coded
// instead of taken from the palette (white on the mc themes' cyan status bar,
// grid selection and active button) passes in Default and fails here.
func TestEveryStyleMeetsTheContrastFloor(t *testing.T) {
	saved := *Active()
	defer SetPalette(saved)

	for pname, p := range palettes {
		SetPalette(p)
		for sname, f := range styleFuncs {
			st := f()
			fg, bg := st.GetForeground(), st.GetBackground()
			if r, _, _ := fg.RGB(); r < 0 {
				t.Errorf("%s/%s: foreground %v has no RGB value", pname, sname, fg)
				continue
			}

			if r, _, _ := bg.RGB(); r < 0 {
				t.Errorf("%s/%s: background %v has no RGB value", pname, sname, bg)
				continue
			}
			if contrastExempt[sname] {
				continue
			}
			floor := minTextContrast
			if f, ok := paletteFloor[pname]; ok {
				floor = f
			}
			if f, ok := paletteStyleFloor[[2]string{pname, sname}]; ok {
				floor = f
			}
			got := contrastRatio(fg, bg)
			if got < floor {
				t.Errorf("%s/%s: contrast %.3f:1, want at least %.3f:1", pname, sname, got, floor)
			}
		}
	}
}

func TestStatusButtonFieldsContrastWithTheFooterBase(t *testing.T) {
	saved := *Active()
	defer SetPalette(saved)
	for name, p := range palettes {
		t.Run(name, func(t *testing.T) {
			SetPalette(p)
			base, button := StyleStatusBar(), StyleStatusBarButton()
			if got := contrastRatio(base.GetBackground(), button.GetBackground()); got < 3 {
				t.Fatalf("number and action fields merge: background contrast %.3f:1, want >=3:1", got)
			}
		})
	}
}
