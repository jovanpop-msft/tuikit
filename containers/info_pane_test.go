package containers

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

func TestInfoPaneCachesTheSameTextForDrawingAndScrolling(t *testing.T) {
	var key any = 1
	word := "record"
	calls := 0
	p := &InfoPane{
		Key: func() any { return key },
		Lines: func(width int) []string {
			calls++
			return core.WrapText(strings.Repeat(fmt.Sprintf("%v/%d/%s ", key, width, word), 30), width)
		},
		Empty: "No record",
	}
	p.SetBounds(1, 1, 24, 3)
	screen := tuikittest.NewScreen(50, 20)
	p.Draw(screen)
	if !p.ScrollBy(1) || p.Scroll != 1 {
		t.Fatal("populated readout did not scroll")
	}
	p.Draw(screen)
	if calls != 1 {
		t.Fatalf("draw and scroll rendered %d times, want one cached projection", calls)
	}
	key = 2
	p.Scroll = 0
	p.Draw(screen)
	if !strings.Contains(screen.Row(1), "2/22/record") {
		t.Fatal("record change retained stale rendered text")
	}
	p.SetBounds(1, 1, 20, 3)
	p.Draw(screen)
	if !strings.Contains(screen.Row(1), "2/18/record") {
		t.Fatal("resize retained text projected at the old width")
	}
	word = "updated"
	p.Draw(screen)
	if !strings.Contains(screen.Row(1), "2/18/record") {
		t.Fatal("an uninvalidated edit replaced the cached projection")
	}
	p.Invalidate()
	p.Draw(screen)
	if !strings.Contains(screen.Row(1), "2/18/updated") {
		t.Fatal("explicit invalidation retained the old record content")
	}
	if calls != 4 {
		t.Fatalf("record, width and invalidation did not each rebuild: %d renders", calls)
	}
	key = nil
	p.Draw(screen)
	if !strings.Contains(screen.Row(1), "No record") || p.cache != nil || p.cacheKey != nil {
		t.Fatal("missing record retained its text or cached identity")
	}
	key = 3
	p.Lines = func(int) []string { return nil }
	p.Draw(screen)
	if strings.Contains(screen.Row(1), "No record") {
		t.Fatal("a present record with no lines was presented as absent")
	}
}

func TestInfoPaneInvalidationKeepsTheRenderedReadPosition(t *testing.T) {
	lines := []string{"old top", "old middle", "old selected", "old next", "old tail"}
	p := &InfoPane{
		Key:   func() any { return 1 },
		Lines: func(int) []string { return lines },
	}
	p.SetBounds(1, 1, 24, 2)
	screen := tuikittest.NewScreen(30, 10)
	p.Draw(screen)
	if !p.ScrollBy(2) {
		t.Fatal("populated readout did not scroll")
	}
	p.Draw(screen)
	if !strings.Contains(screen.Row(1), "old selected") {
		t.Fatal("setup did not display the scrolled record")
	}
	lines = []string{"new top", "new middle", "new selected", "new next", "new tail"}
	p.Invalidate()
	p.Draw(screen)
	if !strings.Contains(screen.Row(1), "new selected") || !strings.Contains(screen.Row(2), "new next") {
		t.Fatal("invalidation lost the rendered read position or retained stale content")
	}
	lines = []string{"short"}
	p.Invalidate()
	p.Draw(screen)
	if !strings.Contains(screen.Row(1), "short") || strings.TrimSpace(screen.Row(2)) != "" {
		t.Fatal("shorter invalidated content did not clamp and clear the old readout")
	}
}

func TestInfoPaneUsesLiveStylesAndConsumesScrollBoundaries(t *testing.T) {
	saved := *theme.Active()
	t.Cleanup(func() { theme.SetPalette(saved) })
	p := &InfoPane{
		Key:   func() any { return "record" },
		Lines: func(int) []string { return []string{"Heading", "Value"} },
		Style: func(line string) tcell.Style {
			if line == "Heading" {
				return theme.StyleDefault().Foreground(theme.Active().TextDim)
			}
			return theme.StyleDefault()
		},
	}
	p.SetBounds(2, 2, 18, 3)
	screen := tuikittest.NewScreen(30, 10)
	for _, palette := range []theme.Palette{theme.Default, theme.Light} {
		theme.SetPalette(palette)
		p.Draw(screen)
		_, style, _ := screen.Get(3, 2)
		if style != theme.StyleDefault().Foreground(theme.Active().TextDim) {
			t.Fatal("cached readout retained a stale palette")
		}
	}
	if !p.HandleMouse(tuikittest.Mouse(3, 3, tcell.WheelDown)) || p.Scroll != 0 {
		t.Fatal("wheel at the boundary fell through or overscrolled")
	}
	if !p.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModAlt)) ||
		p.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone)) {
		t.Fatal("details navigation stole a grid arrow or declined its own shortcut")
	}
}
