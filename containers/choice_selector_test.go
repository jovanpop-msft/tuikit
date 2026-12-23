package containers

import (
	"strconv"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/controls"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/tuikittest"
)

func TestChoiceControlledAbsenceZeroAndSilentRefresh(t *testing.T) {
	values, current, present := []int{0, 1}, 0, false
	reads, calls := 0, 0
	var choice ChoiceSelector[int]
	choice.SetConfig(ChoiceConfig[int]{
		Values: func() []int { return values },
		Current: func() (int, bool) {
			reads++
			return current, present
		},
		Label: func(int) string { return "same label" },
		Choose: func(value int) {
			calls++
			current, present = value, true
		},
	})
	row := controls.ToolRow{}
	if err := choice.AppendInline(&row); err != nil {
		t.Fatal(err)
	}
	if reads != 1 || row.Cells[0].Selected || row.Cells[1].Selected || calls != 0 {
		t.Fatal("absent current selected zero or binding invoked Choose")
	}
	current, present = 0, true
	if err := choice.RefreshInline(); err != nil {
		t.Fatal(err)
	}
	if reads != 2 || !row.Cells[0].Selected || row.Cells[1].Selected || calls != 0 {
		t.Fatal("programmatic zero did not refresh silently")
	}
	var menu controls.ContextMenu
	if err := choice.Show(&menu, 0, 0); err != nil {
		t.Fatal(err)
	}
	items := menu.Items()
	if !strings.HasPrefix(items[0].Label, controls.ChoiceMark) ||
		strings.HasPrefix(items[1].Label, controls.ChoiceMark) {
		t.Fatal("duplicate labels replaced typed current identity")
	}
	items[1].Action()
	if current != 1 || calls != 1 {
		t.Fatal("popup chose a label or display index instead of its value")
	}
	items[1].Action()
	if calls != 2 {
		t.Fatal("component imposed a same-value no-op on the host")
	}
}

func TestChoiceMoreKeepsValueGateAndRejectsRetiredSources(t *testing.T) {
	values, context := []int{0, 1, 2}, 1
	enabled := map[int]bool{0: true, 1: true, 2: true}
	chosen := -1
	var choice ChoiceSelector[int]
	choice.SetConfig(ChoiceConfig[int]{
		Values:  func() []int { return values },
		Current: func() (int, bool) { return 1, true },
		Label:   func(value int) string { return "Choice " + strconv.Itoa(value) },
		Context: func() any { return context },
		Enabled: func(value int) bool { return enabled[value] },
		Reason:  func(int) string { return "temporarily unavailable" },
		Choose:  func(value int) { chosen = value },
	})
	var row controls.ToolRow
	if err := choice.AppendInline(&row); err != nil {
		t.Fatal(err)
	}
	r := core.Rect{W: 10, H: 1}
	row.Layout(r, "")
	if len(row.Hidden) != 3 || row.More.Rect.IsZero() {
		t.Fatal("fixture did not overflow all choices")
	}
	var menu controls.ContextMenu
	row.OverflowMenu(&menu, r)
	item := menu.Items()[2]
	values = []int{2, 0, 1}
	if err := choice.RefreshInline(); err != nil {
		t.Fatal(err)
	}
	row.Cells[2].Disabled = true
	item.Action()
	if chosen != 2 {
		t.Fatal("reused cell storage rebound the captured action or its gate")
	}
	chosen = -1
	enabled[2] = false
	if item.Enabled() {
		t.Fatal("More lost the live value gate")
	}
	item.Action()
	if chosen != -1 {
		t.Fatal("captured action bypassed its changed gate")
	}
	enabled[2] = true
	values = []int{0, 1}
	item.Action()
	if chosen != -1 {
		t.Fatal("removed offered identity remained actionable")
	}
	values = []int{0, 1, 2}
	context++
	item.Action()
	if chosen != -1 {
		t.Fatal("old context changed the replacement source")
	}
}

func TestChoicePopupValidationAndReopenRetireActions(t *testing.T) {
	values, chosen := []int{0, 1}, -1
	var choice ChoiceSelector[int]
	choice.SetConfig(ChoiceConfig[int]{
		Values: func() []int { return values },
		Label:  strconv.Itoa,
		Choose: func(value int) { chosen = value },
	})
	var menu controls.ContextMenu
	if err := choice.Show(&menu, 1, 2); err != nil {
		t.Fatal(err)
	}
	old := menu.Items()[1].Action
	values = []int{0, 0}
	if err := choice.Show(&menu, 3, 4); err == nil {
		t.Fatal("duplicate values did not refuse before replacing the menu")
	}
	if len(menu.Items()) != 2 || menu.Items()[1].Label != "1" {
		t.Fatal("invalid source replaced the existing menu")
	}
	values = []int{0, 1}
	if err := choice.Show(&menu, 3, 4); err != nil {
		t.Fatal(err)
	}
	old()
	if chosen != -1 {
		t.Fatal("reopened popup retained its previous action")
	}
	menu.Items()[1].Action()
	if chosen != 1 {
		t.Fatal("fresh popup could not activate")
	}
	chosen = -1
	action := menu.Items()[0].Action
	choice.SetConfig(ChoiceConfig[int]{})
	action()
	if chosen != -1 {
		t.Fatal("replaced binding retained a captured callback")
	}
}

func TestChoicePickerOwnsClippingHitAndSilentDraw(t *testing.T) {
	current, chosen := "\u754c\u754c-long-pool", ""
	var picker ChoicePicker[string]
	var menu controls.ContextMenu
	picker.Menu = &menu
	picker.Choice.SetConfig(ChoiceConfig[string]{
		Values:    func() []string { return []string{current, "Other"} },
		Current:   func() (string, bool) { return current, true },
		Label:     func(value string) string { return value },
		Prefix:    "Pool:",
		Indicator: "[v]",
		Choose:    func(value string) { chosen = value },
	})
	picker.SetBounds(2, 1, 24, 1)
	screen := tuikittest.NewScreen(32, 4)
	picker.Draw(screen)
	cell := picker.Row.Cells[0]
	if cell.Rect.IsZero() || !strings.Contains(screen.Text(cell.Rect.X, 1, cell.Rect.W), "[v]") ||
		!strings.Contains(screen.Row(1), "Pool:") || chosen != "" {
		t.Fatal("picker lost its prefix/indicator or drawing activated a value")
	}
	if !picker.Press(cell.Rect.X, cell.Rect.Y) || !menu.OverlayActive() {
		t.Fatal("rendered picker did not own its actual hit target")
	}
	picker.Focus(true)
	for _, ev := range []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyTab, "", 0),
		tcell.NewEventKey(tcell.KeyRight, "", tcell.ModCtrl),
	} {
		if picker.HandleKey(ev) {
			t.Fatal("picker stole parent navigation or a modified key")
		}
	}
	for _, hidden := range []struct{ width, height int }{{24, 0}, {24, 2}, {0, 1}} {
		picker.SetBounds(2, 1, 24, 1)
		if err := picker.Show(); err != nil {
			t.Fatal(err)
		}
		action := menu.Items()[1].Action
		picker.SetBounds(2, 1, hidden.width, hidden.height)
		action()
		picker.SetBounds(2, 1, 24, 1)
		action()
		if chosen != "" {
			t.Fatalf("hidden picker (%dx%d) retained its captured activation", hidden.width, hidden.height)
		}
	}
}

func TestChoicePopupAndMoreRenderLiveRefusal(t *testing.T) {
	for _, overflow := range []bool{false, true} {
		t.Run(strconv.FormatBool(overflow), func(t *testing.T) {
			allowed, reason := true, "collector stopped"
			var choice ChoiceSelector[int]
			choice.SetConfig(ChoiceConfig[int]{
				Values:  func() []int { return []int{0} },
				Label:   func(int) string { return "Off" },
				Enabled: func(int) bool { return allowed },
				Reason:  func(int) string { return reason },
				Choose:  func(int) { t.Fatal("disabled choice activated") },
			})
			var menu controls.ContextMenu
			if overflow {
				row := controls.ToolRow{}
				if err := choice.AppendInline(&row); err != nil {
					t.Fatal(err)
				}
				row.Hidden = []int{0}
				row.OverflowMenu(&menu, core.Rect{W: 40, H: 1})
			} else if err := choice.Show(&menu, 0, 0); err != nil {
				t.Fatal(err)
			}
			allowed = false
			screen := tuikittest.NewScreen(80, 8)
			menu.DrawOverlay(screen)
			if !strings.Contains(screen.Snapshot(), reason) {
				t.Fatal("new refusal was absent from the disabled popup")
			}
			reason = "permission changed"
			screen.Fill(' ', tcell.StyleDefault)
			menu.DrawOverlay(screen)
			if got := screen.Snapshot(); !strings.Contains(got, reason) || strings.Contains(got, "collector stopped") {
				t.Fatal("popup retained an obsolete refusal")
			}
			menu.Items()[0].Action()
		})
	}
}

// Losing the picker's row invalidates its choices, which left the popup open
// with every item disabled.
func TestChoicePickerClosesOnlyItsOwnMenuWhenHidden(t *testing.T) {
	setup := func(t *testing.T) (*ChoicePicker[string], *controls.ContextMenu) {
		t.Helper()
		var picker ChoicePicker[string]
		var menu controls.ContextMenu
		picker.Menu = &menu
		picker.Choice.SetConfig(ChoiceConfig[string]{
			Values: func() []string { return []string{"A", "B"} },
			Label:  func(value string) string { return value },
			Choose: func(string) {},
		})
		picker.SetBounds(2, 1, 24, 1)
		if err := picker.Show(); err != nil {
			t.Fatal(err)
		}
		if !menu.OverlayActive() {
			t.Fatal("fixture did not open the picker's menu")
		}
		return &picker, &menu
	}
	other := []controls.MenuItem{{Label: "Other"}}

	for _, hidden := range []core.Rect{{W: 24}, {W: 24, H: 2}, {H: 1}} {
		picker, menu := setup(t)
		picker.SetBounds(2, 1, hidden.W, hidden.H)
		if menu.OverlayActive() {
			t.Errorf("%dx%d left the picker's dead menu open", hidden.W, hidden.H)
		}
	}

	t.Run("still shown", func(t *testing.T) {
		picker, menu := setup(t)
		picker.SetBounds(4, 2, 12, 1)
		if !menu.OverlayActive() || !menu.Items()[1].Enabled() {
			t.Error("a picker that kept its row lost its menu")
		}
	})
	t.Run("already invalidated", func(t *testing.T) {
		picker, menu := setup(t)
		picker.Choice.Invalidate()
		picker.SetBounds(2, 1, 24, 0)
		if menu.OverlayActive() {
			t.Error("an earlier Invalidate kept the dead menu open")
		}
	})
	t.Run("replaced", func(t *testing.T) {
		picker, menu := setup(t)
		menu.Show(5, 5, other)
		picker.SetBounds(2, 1, 24, 0)
		if !menu.OverlayActive() || menu.Items()[0].Label != "Other" {
			t.Error("hiding the picker closed another owner's menu")
		}
	})
	t.Run("dismissed then reused", func(t *testing.T) {
		picker, menu := setup(t)
		menu.Hide()
		menu.Show(5, 5, other)
		menu.DrawOverlay(tuikittest.NewScreen(32, 10))
		picker.SetBounds(2, 1, 24, 0)
		if !menu.OverlayActive() {
			t.Error("hiding the picker closed a later showing")
		}
	})
}

// Every item re-read all Values for its own gate, so opening 2,000 options read
// them 2,001 times and each draw 2,000 more.
func TestChoicePopupReadsValuesOncePerPass(t *testing.T) {
	const n = 50
	values := make([]int, n)
	for i := range values {
		values[i] = i
	}
	reads, chosen := 0, -1
	var choice ChoiceSelector[int]
	choice.SetConfig(ChoiceConfig[int]{
		Values: func() []int { reads++; return values },
		Label:  strconv.Itoa,
		Choose: func(value int) { chosen = value },
	})
	var menu controls.ContextMenu
	screen := tuikittest.NewScreen(40, n+4)
	pass := func(name string, run func()) {
		t.Helper()
		reads = 0
		run()
		if reads != 1 {
			t.Errorf("%s read Values %d times, want 1", name, reads)
		}
	}
	pass("open", func() {
		if err := choice.Show(&menu, 0, 0); err != nil {
			t.Fatal(err)
		}
	})
	pass("draw", func() { menu.DrawOverlay(screen) })

	// Withdrawn between passes: the next draw, the item itself and its action
	// must all see it, whatever an earlier pass read.
	items := menu.Items()
	values = values[:1]
	if items[1].Enabled() {
		t.Error("a withdrawn value stayed enabled after the draw")
	}
	items[1].Action()
	if chosen != -1 {
		t.Fatal("a withdrawn value ran")
	}
	pass("redraw", func() { menu.DrawOverlay(screen) })
	pass("key", func() { menu.HandleKey(tcell.NewEventKey(tcell.KeyUp, "", 0)) })
	menu.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
	if chosen != 0 {
		t.Errorf("Up then Enter chose %d, want 0, the only value still offered", chosen)
	}
}

// A value withdrawn after the gate's read and before the action is refused:
// choosing never trusts the pass.
func TestChoicePopupActionRereadsValuesInsideAPass(t *testing.T) {
	values, chosen := []int{0, 1}, -1
	var choice ChoiceSelector[int]
	choice.SetConfig(ChoiceConfig[int]{
		Values: func() []int { return values },
		Label:  strconv.Itoa,
		Choose: func(value int) { chosen = value },
	})
	if err := choice.Show(showFunc(func(items []controls.MenuItem) {
		values = []int{0}
		items[1].Action()
	}), 0, 0); err != nil {
		t.Fatal(err)
	}
	if chosen != -1 {
		t.Fatal("an action ran a value withdrawn since the pass read it")
	}
}

type showFunc func([]controls.MenuItem)

func (f showFunc) Show(_, _ int, items []controls.MenuItem) { f(items) }
