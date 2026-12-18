package widgets

import (
	"testing"

	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

func TestPassiveTableClipsCellsAndAlignsFormattedValues(t *testing.T) {
	b := core.NewBuffer(22, 6)
	b.Fill('!', theme.StylePanel())
	p := PassiveTable{
		Columns:  []PassiveColumn{{"Name", 8, false}, {"Count", 6, true}},
		Rows:     1,
		Row:      func(int) []string { return []string{"界e\u0301abcdZ", "12.5"} },
		PaddingX: 1,
	}
	p.Draw(b, core.Rect{X: 2, Y: 1, W: 16, H: 3})
	for _, cell := range []struct {
		x, y int
		text string
	}{
		{3, 2, "界"}, {5, 2, "e\u0301"}, {9, 2, "d"}, {10, 2, " "},
		{11, 1, "C"}, {11, 2, " "}, {12, 2, "1"}, {15, 2, "5"}, {16, 2, " "},
		{1, 2, "!"}, {18, 2, "!"}, {3, 0, "!"}, {3, 4, "!"},
	} {
		if text, _, _ := b.Get(cell.x, cell.y); text != cell.text {
			t.Errorf("cell (%d,%d) = %q, want %q", cell.x, cell.y, text, cell.text)
		}
	}
	if _, style, _ := b.Get(3, 1); style != theme.StyleGridHeader() {
		t.Fatal("heading lost its header style")
	}
}

func TestPassiveTableOnlyRequestsVisibleRowsAndClearsRetiredCells(t *testing.T) {
	calls := 0
	p := PassiveTable{
		Columns: []PassiveColumn{{"Name", 12, false}},
		Rows:    20,
		Row: func(index int) []string {
			if index != calls {
				t.Fatal("rows were reordered or requested outside the visible range")
			}
			calls++
			return []string{"retired"}
		},
		Empty: "Nothing",
	}
	b := core.NewBuffer(14, 4)
	for _, r := range []core.Rect{{W: 0, H: 4}, {W: 12, H: 0}, {W: 12, H: 1}} {
		p.Draw(b, r)
	}
	p.PaddingX = 1
	p.Draw(b, core.Rect{W: 1, H: 4})
	p.Draw(b, core.Rect{W: 2, H: 4})
	p.PaddingX = 0
	if calls != 0 {
		t.Fatal("hidden or header-only table requested data rows")
	}
	p.Draw(b, core.Rect{W: 12, H: 3})
	if calls != 2 {
		t.Fatal("table did not stop at its parent's visible height")
	}
	p.Rows = 0
	p.Draw(b, core.Rect{W: 12, H: 3})
	if text, _, _ := b.Get(0, 1); text != "N" {
		t.Fatal("empty table did not replace its first data row")
	}
	if text, _, _ := b.Get(0, 2); text != " " {
		t.Fatal("empty table retained a retired row")
	}
	p.HideHeader = true
	p.Draw(b, core.Rect{W: 12, H: 1})
	if text, _, _ := b.Get(0, 0); text != "N" {
		t.Fatal("headerless empty table reserved a heading row")
	}
}

func TestPassiveTableUsesTheLivePaletteAndClipsPartialColumns(t *testing.T) {
	saved := *theme.Active()
	t.Cleanup(func() { theme.SetPalette(saved) })
	p := PassiveTable{
		Columns: []PassiveColumn{{"Name", 8, false}, {"Count", 6, true}},
		Rows:    1,
		Row:     func(int) []string { return []string{"name", "123456789"} },
		Empty:   "Empty",
	}
	b := core.NewBuffer(12, 3)
	p.Draw(b, core.Rect{W: 11, H: 2})
	for x, want := range map[int]string{8: "1", 9: "…"} {
		if text, _, _ := b.Get(x, 1); text != want {
			t.Fatalf("partial numeric column at %d = %q, want %q", x, text, want)
		}
	}
	if text, _, _ := b.Get(10, 1); text != " " {
		t.Fatal("partially visible numeric column overwrote its separator")
	}
	if text, _, _ := b.Get(11, 1); text != " " {
		t.Fatal("numeric value escaped the table")
	}
	theme.SetPalette(theme.Light)
	p.Rows = 0
	p.Draw(b, b.Rect())
	if _, style, _ := b.Get(0, 0); style != theme.StyleGridHeader() {
		t.Fatal("table reused the previous header palette")
	}
	if _, style, _ := b.Get(0, 1); style != theme.StylePanel().Foreground(theme.Active().TextDim) {
		t.Fatal("empty text did not resolve the live dim style")
	}
}
