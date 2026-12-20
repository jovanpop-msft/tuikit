package theme

import (
	"reflect"
	"testing"

	"github.com/gdamore/tcell/v3"
)

// SetPalette must be seen through Active's pointer; returning a copy would
// leave callers reading the old colours.
func TestSetPaletteReplacesWhatActiveReads(t *testing.T) {
	saved := *Active()
	defer SetPalette(saved)

	before := Active()
	custom := saved
	custom.Background = tcell.NewRGBColor(1, 2, 3)
	custom.MenuBar = tcell.NewRGBColor(4, 5, 6)
	SetPalette(custom)

	if got := Active().Background; got != custom.Background {
		t.Errorf("Active().Background = %v, want %v", got, custom.Background)
	}
	if got := before.MenuBar; got != custom.MenuBar {
		t.Errorf("a pointer taken before SetPalette reads MenuBar = %v, want %v", got, custom.MenuBar)
	}
	if got := StyleMenuBar(); got != tcell.StyleDefault.Background(custom.MenuBar).Foreground(custom.MenuText) {
		t.Errorf("StyleMenuBar did not follow the new palette: %v", got)
	}

	SetPalette(saved)
	if got := Active().Background; got != saved.Background {
		t.Errorf("after restoring: Background = %v, want %v", got, saved.Background)
	}
}

// Each palette must set every mandatory colour. Only named overrides may
// inherit; Retro explicitly sets them.
func TestPalettesSetEveryColour(t *testing.T) {
	optional := map[string]bool{
		"StatusBarButtonBg":       true,
		"StatusBarButtonText":     true,
		"GridText":                true,
		"GridItemText":            true,
		"MenuBarOpenText":         true,
		"PopupMenuText":           true,
		"PopupMenuShortcutText":   true,
		"EditorCurrentLineBg":     true,
		"GridInactiveSelectionBg": true,
		"ToolbarInputBg":          true,
		"ToolbarInputFg":          true,
	}
	for name, p := range map[string]Palette{"Default": Default, "Light": Light, "MC": MC, "MCRetro": MCRetro} {
		v := reflect.ValueOf(p)
		for i := range v.NumField() {
			c, ok := v.Field(i).Interface().(tcell.Color)
			if ok && c == tcell.ColorDefault &&
				(name == "MCRetro" || !optional[v.Type().Field(i).Name]) {
				t.Errorf("%s.%s is unset", name, v.Type().Field(i).Name)
			}
		}
	}
}

func TestOptionalStatusButtonRolesFollowTheLiveFooterColors(t *testing.T) {
	saved := *Active()
	defer SetPalette(saved)
	p := Default
	for _, inheritBg := range []bool{false, true} {
		for _, inheritText := range []bool{false, true} {
			p.StatusBarButtonBg, p.StatusBarButtonText = Default.StatusBarButtonBg, Default.StatusBarButtonText
			if inheritBg {
				p.StatusBarButtonBg = tcell.ColorDefault
			}
			if inheritText {
				p.StatusBarButtonText = tcell.ColorDefault
			}
			for _, value := range []int32{10, 70} {
				p.StatusBar = tcell.NewRGBColor(value, value+5, value+10)
				p.StatusBarText = tcell.NewRGBColor(value+100, value+110, value+120)
				SetPalette(p)
				bg, fg := Default.StatusBarButtonBg, Default.StatusBarButtonText
				if inheritBg {
					bg = p.StatusBar
				}
				if inheritText {
					fg = p.StatusBarText
				}
				if got := StyleStatusBarButton(); got != On(bg, fg) {
					t.Fatal("optional status-action roles did not independently inherit the live footer colors")
				}
			}
		}
	}
}

func TestOptionalMenuRolesFollowLiveLegacyColors(t *testing.T) {
	saved := *Active()
	defer SetPalette(saved)
	custom := Default
	for _, c := range []struct{ text, dim tcell.Color }{
		{tcell.NewRGBColor(210, 220, 230), tcell.NewRGBColor(120, 130, 140)},
		{tcell.NewRGBColor(240, 200, 160), tcell.NewRGBColor(100, 150, 200)},
		{tcell.ColorDefault, tcell.ColorDefault},
	} {
		custom.MenuText, custom.MenuTextDim = c.text, c.dim
		SetPalette(custom)
		for name, st := range map[string]tcell.Style{
			"open bar": StyleMenuBarOpen(),
			"popup":    StylePopupMenu(),
		} {
			if want := On(custom.MenuBar, c.text); st != want {
				t.Errorf("%s fallback = %v, want exact legacy style %v", name, st, want)
			}

		}
		if got, want := StylePopupMenuShortcut(), On(custom.MenuBar, c.dim); got != want {
			t.Errorf("shortcut fallback = %v, want exact legacy style %v", got, want)
		}
	}
}

func TestOptionalHighlightRolesFollowLiveLegacyColors(t *testing.T) {
	saved := *Active()
	defer SetPalette(saved)
	p := Default
	for _, bg := range []tcell.Color{
		tcell.NewRGBColor(10, 20, 30),
		tcell.NewRGBColor(40, 50, 60),
		tcell.ColorDefault,
	} {
		p.GridRowAlt = bg
		SetPalette(p)
		if got, want := StyleEditorCurrentLine(), On(bg, p.Text); got != want {
			t.Errorf("editor fallback=%v, want %v", got, want)
		}

		if got, want := StyleGridInactiveSelected(), On(bg, p.TextHighlight); got != want {
			t.Errorf("inactive selection fallback=%v, want %v", got, want)
		}
	}
}

func TestOptionalGridTextFollowsLiveLegacyColors(t *testing.T) {
	saved := *Active()
	defer SetPalette(saved)
	p := Default
	p.GridText, p.GridEmphasisText = tcell.ColorDefault, tcell.ColorDefault
	for _, text := range []tcell.Color{
		tcell.NewRGBColor(210, 220, 230),
		tcell.NewRGBColor(240, 200, 160),
		tcell.ColorDefault,
	} {
		p.Text = text
		SetPalette(p)
		for name, style := range map[string]tcell.Style{
			"row": StyleGridRow(), "alternate": StyleGridRowAlt(), "emphasis": StyleGridEmphasis(),
		} {
			if got := style.GetForeground(); got != text {
				t.Errorf("%s fallback = %v, want live legacy text %v", name, got, text)
			}
		}
	}
	p.Text = tcell.NewRGBColor(210, 220, 230)
	p.GridText = tcell.NewRGBColor(250, 240, 230)
	SetPalette(p)
	for _, style := range []tcell.Style{StyleGridRow(), StyleGridRowAlt(), StyleGridEmphasis()} {
		if style.GetForeground() != p.GridText {
			t.Error("explicit grid text did not override legacy text")
		}
	}
	if StylePanel().GetForeground() != p.Text {
		t.Error("grid text override changed ordinary panel text")
	}
}

func TestGridItemFallbackIsLiveAndIndependentOfEmphasis(t *testing.T) {
	saved := *Active()
	t.Cleanup(func() { SetPalette(saved) })
	text := tcell.NewRGBColor(210, 220, 230)
	grid := tcell.NewRGBColor(250, 240, 230)
	item := tcell.NewRGBColor(180, 190, 200)
	emphasis := tcell.NewRGBColor(150, 255, 100)
	for _, tc := range []struct {
		grid, item, emphasis             tcell.Color
		wantGrid, wantItem, wantEmphasis tcell.Color
	}{
		{grid, item, emphasis, grid, item, emphasis},
		{grid, item, tcell.ColorDefault, grid, item, grid},
		{grid, tcell.ColorDefault, emphasis, grid, grid, emphasis},
		{tcell.ColorDefault, item, tcell.ColorDefault, text, item, text},
		{tcell.ColorDefault, tcell.ColorDefault, tcell.ColorDefault, text, text, text},
	} {
		p := Default
		p.Text, p.GridText, p.GridItemText, p.GridEmphasisText = text, tc.grid, tc.item, tc.emphasis
		SetPalette(p)
		if got, want := StyleGridItem(), On(p.PanelBg, tc.wantItem); got != want {
			t.Errorf("item style = %v, want %v", got, want)
		}
		if StyleGridRow().GetForeground() != tc.wantGrid ||
			StyleGridRowAlt().GetForeground() != tc.wantGrid ||
			StyleGridEmphasis().GetForeground() != tc.wantEmphasis {
			t.Fatal("item text changed ordinary grid or emphasis fallback")
		}
	}
}
