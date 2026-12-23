package widgets

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

func TestButtonGroupRepaintsRetainedGroupsAfterPaletteSwitch(t *testing.T) {
	saved := *theme.Active()
	t.Cleanup(func() { theme.SetPalette(saved) })
	cases := []struct {
		name              string
		preset            ButtonStylePreset
		focused, disabled bool
		want              func() tcell.Style
		group             *ButtonGroup
		before            tcell.Style
	}{
		{name: "normal", want: theme.StyleButton},
		{name: "focused", focused: true, want: theme.StyleButtonActive},
		{name: "disabled", focused: true, disabled: true, want: theme.StyleButtonDisabled},
		{name: "modal-disabled", preset: ButtonStyleModal, focused: true, disabled: true,
			want: func() tcell.Style {
				p := theme.Active()
				return theme.On(p.ButtonBg, p.TextDisabled)
			}},
		{name: "read-only", preset: ButtonStyleReadOnly, focused: true, disabled: true,
			want: theme.StyleDialogDim},
	}
	for i := range cases {
		c := &cases[i]
		enabled := !c.disabled
		c.group = NewButtonGroup([]ButtonAction{{
			ID: "a", Label: "A", Enabled: func() bool { return enabled },
		}})
		c.group.SetOptions(ButtonGroupOptions{StylePreset: c.preset})
		c.group.SetBounds(1, 1, 5, 1)
		c.group.Focus(c.focused)
	}
	changed := false
	for pass, palette := range []theme.Palette{theme.Default, theme.MCRetro} {
		theme.SetPalette(palette)
		for i := range cases {
			c := &cases[i]
			s := tuikittest.NewScreen(8, 3)
			c.group.Draw(s)
			if got := s.Text(1, 1, 5); got != "[ A ]" {
				t.Fatalf("palette %d/%s: button missing: %q", pass, c.name, got)
			}
			got := s.StyleAt(3, 1)
			if want := c.want(); got != want {
				t.Fatalf("palette %d/%s: style=%v, want %v", pass, c.name, got, want)
			}
			changed = changed || pass > 0 && got != c.before
			c.before = got
		}
	}
	if !changed {
		t.Fatal("palette switch did not change any rendered button style")
	}
}

// A modal group's disabled button takes DialogButtonDisabledText, as
// ModalDialog's own button row does, not ButtonDisabledText.
func TestModalButtonGroupUsesDialogButtonDisabledText(t *testing.T) {
	saved := *theme.Active()
	t.Cleanup(func() { theme.SetPalette(saved) })
	p := theme.Default
	p.ButtonDisabledText = tcell.NewRGBColor(1, 2, 3)
	p.DialogButtonDisabledText = tcell.NewRGBColor(4, 5, 6)
	theme.SetPalette(p)
	g := NewButtonGroup([]ButtonAction{{ID: "a", Label: "A", Enabled: func() bool { return false }}})
	g.SetOptions(ButtonGroupOptions{StylePreset: ButtonStyleModal})
	g.SetBounds(1, 1, 5, 1)
	s := tuikittest.NewScreen(8, 3)
	g.Draw(s)
	if got, want := s.StyleAt(3, 1), theme.On(p.ButtonBg, p.DialogButtonDisabledText); got != want {
		t.Fatalf("disabled modal button = %v, want %v", got, want)
	}
}

func TestButtonGroupCJKFitWrapClipAndHits(t *testing.T) {
	var calls [2]int
	g := NewButtonGroup([]ButtonAction{
		{ID: "wide", Label: "界", Run: func() { calls[0]++ }},
		{ID: "ascii", Label: "A", Run: func() { calls[1]++ }},
	})
	g.SetOptions(ButtonGroupOptions{Wrap: true})
	click := func(x, y int) {
		g.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
		g.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	}
	for _, tc := range []struct {
		name                  string
		width, height, ax, ay int
	}{
		{"fits", 13, 1, 10, 1},
		{"wraps", 12, 2, 2, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls = [2]int{}
			g.SetBounds(2, 1, tc.width, 2)
			s := tuikittest.NewScreen(20, 5)
			s.Fill('~', tcell.StyleDefault)
			g.Draw(s)
			if got := s.Text(2, 1, 6); got != "[ 界 ]" {
				t.Fatalf("wide button=%q", got)
			}
			if s.RuneAt(4, 1) != '界' || s.RuneAt(5, 1) != 0 {
				t.Fatal("CJK glyph did not occupy two screen columns")
			}
			if got := s.Text(tc.ax, tc.ay, 5); got != "[ A ]" {
				t.Fatalf("ASCII button at %d,%d=%q", tc.ax, tc.ay, got)
			}
			if got := g.Height(tc.width); got != tc.height {
				t.Fatalf("height=%d, want %d", got, tc.height)
			}
			for _, x := range []int{8, 9} {
				if g.HitTest(x, 1) {
					t.Fatalf("gap column %d hit a button", x)
				}
				click(x, 1)
			}
			click(5, 1)
			click(tc.ax+4, tc.ay)
			if calls != [2]int{1, 1} {
				t.Fatalf("rendered button dispatch=%v, want [1 1]", calls)
			}
		})
	}
	calls = [2]int{}
	bounds := core.Rect{X: 2, Y: 1, W: 3, H: 1}
	g.SetBounds(bounds.X, bounds.Y, bounds.W, bounds.H)
	s := tuikittest.NewScreen(20, 5)
	s.Fill('~', tcell.StyleDefault)
	g.Draw(s)
	if got := s.Text(2, 1, 3); got != "[  " {
		t.Fatalf("clipped prefix=%q, want %q", got, "[  ")
	}
	for y := range 5 {
		for x := range 20 {
			if !bounds.Contains(x, y) && s.RuneAt(x, y) != '~' {
				t.Fatalf("drawing escaped clip at %d,%d", x, y)
			}
		}
	}
	for _, p := range []struct{ x, y int }{{5, 1}, {2, 2}} {
		if g.HitTest(p.x, p.y) {
			t.Fatalf("clipped button portion hit at %d,%d", p.x, p.y)
		}
		click(p.x, p.y)
	}
	if calls != [2]int{} {
		t.Fatalf("clipped portions activated buttons: %v", calls)
	}
	click(2, 1)
	if calls != [2]int{1, 0} {
		t.Fatalf("visible prefix dispatch=%v, want [1 0]", calls)
	}
}

func TestButtonGroupOwnsSelectionAndRechecksActions(t *testing.T) {
	enabled, calls, refused := true, 0, 0
	g := NewButtonGroup([]ButtonAction{
		{ID: "one", Label: "Same", Run: func() { calls++ }},
		{ID: "two", Label: "Same", Enabled: func() bool { return enabled },
			Run: func() { calls += 10 }, OnDisabledPress: func() { refused++ }},
	})
	g.SetOptions(ButtonGroupOptions{
		DefaultID: "one", DisabledPressPolicy: DisabledPressNotify,
		KeyboardPolicy: ButtonKeyboardPolicy{ConsumeBoundary: true},
	})
	g.SetBounds(2, 3, 35, 1)
	g.Focus(true)
	g.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", 0))
	if g.FocusedID() != "two" {
		t.Fatal("duplicate labels lost their separate identities")
	}
	g.Draw(tuikittest.NewScreen(50, 10))
	enabled = false
	g.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
	if calls != 0 || refused != 1 {
		t.Fatalf("changed gate: calls=%d refused=%d", calls, refused)
	}
	g.SetActions([]ButtonAction{{ID: "one", Label: "Close", Run: func() { calls++ }}})
	g.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
	if g.FocusedID() != "one" || calls != 1 {
		t.Fatal("shrinking actions retained an obsolete focus/handler")
	}
}

func TestButtonGroupRetiresHeldInputAcrossReplacementAndResize(t *testing.T) {
	for _, change := range []string{"actions", "bounds", "cancel"} {
		t.Run(change, func(t *testing.T) {
			calls := 0
			actions := []ButtonAction{{ID: "run", Label: "Run", Run: func() { calls++ }}}
			g := NewButtonGroup(actions)
			g.SetBounds(2, 3, 30, 2)
			g.HandleMouse(tcell.NewEventMouse(3, 3, tcell.Button1, 0))
			switch change {
			case "actions":
				g.SetActions(actions)
			case "bounds":
				g.SetBounds(2, 3, 31, 2)
			case "cancel":
				g.CancelMouseDrag()
			}
			g.HandleMouse(tcell.NewEventMouse(3, 3, tcell.Button1, 0))
			if calls != 1 {
				t.Fatal("held press activated replacement")
			}
			g.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
			g.HandleMouse(tcell.NewEventMouse(3, 3, tcell.Button1, 0))
			if calls != 2 {
				t.Fatal("first fresh action after outside release failed")
			}
		})
	}
}

func TestButtonGroupBorrowedButtonsKeepLiveAuthority(t *testing.T) {
	calls := 0
	a := NewButton("Add", func() { calls++ })
	b := NewButton("Remove", nil)
	g := NewButtonGroupFromButtons([]*Button{a, b}, []ButtonID{"add", "remove"})
	g.SetBounds(0, 0, 25, 2)
	g.Focus(true)
	if !a.Focused() || b.Focused() {
		t.Fatal("borrowed focus does not mirror group selection")
	}
	a.SetEnabled(false)
	g.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
	if calls != 0 {
		t.Fatal("borrowed gate was snapshotted")
	}
	a.SetEnabled(true)
	a.OnClick = func() { calls += 10 }
	g.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
	if calls != 10 {
		t.Fatal("borrowed handler was copied")
	}
	g.SetFocusedID("remove")
	if a.Focused() || !b.Focused() {
		t.Fatal("borrowed focus remained on the previous child")
	}
}

func TestButtonGroupSplitLayoutClipsDrawingAndHits(t *testing.T) {
	calls := 0
	g := NewButtonGroup([]ButtonAction{
		{ID: "left", Label: "Delete", Run: func() { calls++ }},
		{ID: "right", Label: "Connect", Run: func() { calls += 10 }},
	})
	g.SetOptions(ButtonGroupOptions{Alignment: ButtonAlignSplit, LeftCount: 1})
	g.SetBounds(4, 2, 15, 2)
	s := tuikittest.NewScreen(40, 10)
	g.Draw(s)
	l := g.Layout()
	if l.LeftY != 3 || l.RightY != 2 || l.GapW != 2 || g.Height(15) != 2 {
		t.Fatalf("narrow split geometry: %+v", l)
	}

	g.HandleMouse(tcell.NewEventMouse(l.RightX+1, l.RightY, tcell.Button1, 0))
	g.HandleMouse(tcell.NewEventMouse(0, 0, tcell.ButtonNone, 0))
	g.HandleMouse(tcell.NewEventMouse(l.LeftX+1, l.LeftY, tcell.Button1, 0))
	if calls != 11 {
		t.Fatalf("draw/hit geometry diverged: %d", calls)
	}
	g.SetBounds(4, 2, 1, 1)
	s = tuikittest.NewScreen(40, 10)
	g.Draw(s)
	for y := range 10 {
		for x := range 40 {
			if !((core.Rect{X: 4, Y: 2, W: 1, H: 1}).Contains(x, y)) && s.RuneAt(x, y) != 0 && s.RuneAt(x, y) != ' ' {
				t.Fatalf("drawing escaped group bounds at %d,%d", x, y)
			}
		}
	}
}

func TestButtonGroupCallbackRetiresActionsBeforeReentry(t *testing.T) {
	calls := 0
	var g *ButtonGroup
	g = NewButtonGroup([]ButtonAction{{ID: "one", Label: "One", Run: func() {
		g.SetActions([]ButtonAction{{ID: "two", Label: "Two", Run: func() { calls++ }}})
		g.HandleMouseWithFresh(tcell.NewEventMouse(2, 1, tcell.Button1, 0), true)
	}}})
	g.SetBounds(1, 1, 20, 1)
	g.HandleMouse(tcell.NewEventMouse(2, 1, tcell.Button1, 0))
	if calls != 0 {
		t.Fatal("replacement source accepted the old held press")
	}
	g.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	g.HandleMouse(tcell.NewEventMouse(2, 1, tcell.Button1, 0))
	if calls != 1 {
		t.Fatal("replacement action was not usable after release")
	}
}

func TestButtonGroupKeyboardPolicyKeepsBoundariesAndBorrowedDisabledStops(t *testing.T) {
	a, b := NewButton("A", nil), NewButton("B", nil)
	b.SetEnabled(false)
	g := NewButtonGroupFromButtons([]*Button{a, b}, []ButtonID{"a", "b"})
	g.Focus(true)
	if g.HandleKey(tcell.NewEventKey(tcell.KeyLeft, "", 0)) {
		t.Fatal("form row consumed its outer left boundary")
	}
	if !g.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", 0)) || g.FocusedID() != "b" {
		t.Fatal("form row lost its disabled button focus stop")
	}
	if g.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0)) {
		t.Fatal("disabled form action consumed the parent's default Enter")
	}
	g.SetOptions(ButtonGroupOptions{KeyboardPolicy: ButtonKeyboardPolicy{Wrap: true, SkipDisabled: true}})
	g.HandleKey(tcell.NewEventKey(tcell.KeyTab, "", tcell.ModShift))
	if g.FocusedID() != "a" {
		t.Fatal("reverse Tab did not wrap past the disabled stop")
	}
}

func TestButtonGroupDisabledMousePressKeepsFocusAndReadsGateOnce(t *testing.T) {
	reads, refused := 0, 0
	g := NewButtonGroup([]ButtonAction{
		{ID: "keep", Label: "Keep"},
		{ID: "disabled", Label: "Disabled", Enabled: func() bool { reads++; return false },
			OnDisabledPress: func() { refused++ }},
	})
	g.SetOptions(ButtonGroupOptions{DisabledPressPolicy: DisabledPressNotify})
	g.SetBounds(0, 0, 40, 1)
	g.Focus(true)
	g.HandleMouse(tcell.NewEventMouse(12, 0, tcell.Button1, 0))
	if g.FocusedID() != "keep" || reads != 1 || refused != 1 {
		t.Fatalf("disabled press: focus=%s reads=%d refused=%d", g.FocusedID(), reads, refused)
	}
}
