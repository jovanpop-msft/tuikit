package widgets

import (
	"fmt"
	"testing"

	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

func TestFactListPacksDownColumnsAndDropsOnlyTheTail(t *testing.T) {
	for _, height := range []int{4, 2} {
		t.Run(fmt.Sprint(height), func(t *testing.T) {
			calls := 0
			p := FactList{
				Rows: 7,
				Row: func(index int) (string, string) {
					if index != calls {
						t.Fatalf("provider index = %d, want %d", index, calls)
					}
					calls++
					return fmt.Sprintf("L%d", index), fmt.Sprintf("V%d", index)
				},
				ColumnWidth: 10, LabelWidth: 6, PaddingX: 1,
			}
			b := core.NewBuffer(40, 8)
			b.Fill('!', theme.StylePanel())
			r := core.Rect{X: 2, Y: 1, W: 34, H: height}
			p.Draw(b, r)
			rows, visible := 3, 7
			if height == 2 {
				rows, visible = 2, 6
			}
			if calls != visible {
				t.Fatalf("requested %d facts, want only %d visible facts", calls, visible)
			}
			for i := range visible {
				x, y := 3+(i/rows)*10, 1+i%rows
				for dx, want := range map[int]string{0: "L", 1: fmt.Sprint(i), 6: "V", 7: fmt.Sprint(i), 9: " "} {
					if text, _, _ := b.Get(x+dx, y); text != want {
						t.Fatalf("cell (%d,%d) = %q, want %q", x+dx, y, text, want)
					}
				}
			}
			for y := range 8 {
				for x := range 40 {
					text, _, _ := b.Get(x, y)
					if !r.Contains(x, y) && text != "!" {
						t.Fatalf("fact escaped its bounds at %d,%d", x, y)
					}
					if r.Contains(x, y) && (x == r.X || x >= 33) && text != " " {
						t.Fatalf("fact overwrote padding or unused column space at %d,%d", x, y)
					}
				}
			}
		})
	}
}

func TestFactListClipsGraphemesAndUsesTheLivePalette(t *testing.T) {
	saved := *theme.Active()
	t.Cleanup(func() { theme.SetPalette(saved) })
	p := FactList{
		Rows: 1,
		Row: func(int) (string, string) {
			return "界e\u0301xx", "語ABCD"
		},
		ColumnWidth: 10, LabelWidth: 4, PaddingX: 1,
	}
	for _, palette := range []theme.Palette{theme.Default, theme.Light} {
		theme.SetPalette(palette)
		b := core.NewBuffer(18, 5)
		b.Fill('!', theme.StylePanel())
		p.Draw(b, core.Rect{X: 2, Y: 1, W: 13, H: 2})
		for x, want := range map[int]string{
			2: " ", 3: "界", 5: "e\u0301", 6: "x", 7: "語",
			9: "A", 10: "B", 11: "C", 12: " ", 13: " ", 14: " ", 15: "!",
		} {
			if text, _, _ := b.Get(x, 1); text != want {
				t.Fatalf("cell %d = %q, want %q", x, text, want)
			}
		}
		if _, style, _ := b.Get(3, 1); style != theme.StylePanel().Foreground(palette.TextDim) {
			t.Fatal("label did not resolve the current dim style")
		}
		if _, style, _ := b.Get(7, 1); style != theme.StylePanel() {
			t.Fatal("value did not resolve the current panel style")
		}
	}
}

func TestFactListReplacesOldFactsAndHandlesTinyBounds(t *testing.T) {
	calls := 0
	p := FactList{
		Rows: 4,
		Row: func(int) (string, string) {
			calls++
			return "label", "value"
		},
		ColumnWidth: 10, LabelWidth: 5, PaddingX: 1, Empty: "Nothing",
	}
	b := core.NewBuffer(26, 5)
	for _, r := range []core.Rect{{}, {W: -1, H: 3}, {W: 12, H: 0}, {W: 1, H: 3}, {W: 2, H: 3}, {W: 3, H: 3}} {
		p.Draw(b, r)
	}
	if calls != 0 {
		t.Fatal("hidden or padding-only list requested facts")
	}
	p.Draw(b, b.Rect())
	if calls != 4 {
		t.Fatal("populated list lost a visible fact")
	}
	p.Rows = 1
	p.Draw(b, b.Rect())
	if text, _, _ := b.Get(11, 0); text != " " {
		t.Fatal("smaller source retained a retired column")
	}
	if text, _, _ := b.Get(1, 1); text != " " {
		t.Fatal("smaller source retained a retired row")
	}
	p.Rows = 0
	p.Draw(b, b.Rect())
	if got := b.Row(0); got != " Nothing                  " {
		t.Fatalf("empty list = %q", got)
	}
	p.Rows, p.Row = 4, nil
	p.Draw(b, core.Rect{W: 6, H: 1})
	if got := b.Row(0)[:6]; got != " Noth " {
		t.Fatalf("missing provider empty state = %q", got)
	}
	p.Row = func(int) (string, string) { return "label", "value" }
	p.Rows, p.ColumnWidth, p.LabelWidth, p.PaddingX = 1, 0, 0, -1
	p.Draw(b, core.Rect{W: 4, H: 1})
	if got := b.Row(0)[:4]; got != "val " {
		t.Fatalf("single-column fallback = %q", got)
	}
}
