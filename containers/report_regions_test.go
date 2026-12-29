package containers

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/controls"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/layout"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

type reportFixture struct {
	rect       core.Rect
	placements int
	draws      int
	focused    bool
	mouse      []*tcell.EventMouse
	keys       int
	overlay    bool
	overlays   int
	// opens records the overlay state at each mouse delivery; next answers the
	// next non-release event once; trace, when set, records delivery order.
	opens []bool
	next  func(*tcell.EventMouse) bool
	trace *[]*reportFixture
}

func (c *reportFixture) SetBounds(x, y, w, h int) {
	c.rect = core.Rect{X: x, Y: y, W: w, H: h}
	c.placements++
}
func (c *reportFixture) Bounds() core.Rect { return c.rect }
func (c *reportFixture) Draw(s tcell.Screen) {
	c.draws++
	core.FillRect(s, c.rect, 'x', theme.StylePanel())
}
func (c *reportFixture) Focus(on bool)       { c.focused = on }
func (c *reportFixture) Focused() bool       { return c.focused }
func (c *reportFixture) OverlayActive() bool { return c.overlay }
func (c *reportFixture) DrawOverlay(tcell.Screen) {
	if c.overlay {
		c.overlays++
	}
}
func (c *reportFixture) HandleKey(ev *tcell.EventKey) bool {
	if ev.Key() == tcell.KeyTab || ev.Key() == tcell.KeyBacktab {
		return false
	}
	c.keys++
	return true
}
func (c *reportFixture) HandleMouse(ev *tcell.EventMouse) bool {
	c.mouse = append(c.mouse, ev)
	c.opens = append(c.opens, c.overlay)
	if c.trace != nil {
		*c.trace = append(*c.trace, c)
	}
	if next := c.next; next != nil && ev.Buttons() != tcell.ButtonNone {
		c.next = nil
		return next(ev)
	}
	return true
}

func TestReportRegionsNestedLayoutOwnsEachChildAndTinyRecovery(t *testing.T) {
	a, b, c := &reportFixture{}, &reportFixture{}, &reportFixture{}
	one, two := layout.NewStackSplitter("one"), layout.NewStackSplitter("two")
	na, nb, nc := &ReportNode{Child: a}, &ReportNode{Child: b}, &ReportNode{Child: c}
	r := NewReportRegions(&ReportNode{Rows: 2, First: &ReportNode{}, Second: &ReportNode{
		Splitter: one, First: na, Second: &ReportNode{Splitter: two, First: nb, Second: nc},
	}}, ReportStop[int]{ID: 0, Node: na}, ReportStop[int]{ID: 1, Node: nb}, ReportStop[int]{ID: 2, Node: nc})
	for _, h := range []int{30, 0, 1, 2, 3, 8, 30} {
		before := a.placements
		r.SetBounds(5, 7, 80, h)
		if a.placements != before+1 || b.placements != a.placements || c.placements != a.placements {
			t.Fatal("a layout pass did not place every actual child exactly once")
		}
		for _, child := range []*reportFixture{a, b, c} {
			if child.rect.H < 0 || child.rect.W != 80 || child.rect.Y < 7 || child.rect.Bottom() > 7+h {
				t.Fatalf("height %d: invalid child bounds %+v", h, child.rect)
			}
		}
	}
	if a.rect != one.FirstRect() || b.rect != two.FirstRect() || c.rect != two.SecondRect() {
		t.Fatal("grown child bounds do not use the actual retained splitters")
	}
	one.SetCollapsed(layout.CollapseSecond)
	r.Relayout()
	if b.rect.H != 0 || c.rect.H != 0 || b.rect.Y != one.Bounds().Bottom() || c.rect.Y != one.Bounds().Bottom() {
		t.Fatal("collapsed nested children lost their empty edge anchor")
	}
}

func TestReportRegionsContentSizedSectionsReserveHeaderAndHint(t *testing.T) {
	top, bottom := &reportFixture{}, &reportFixture{}
	rows := 1
	a := &ReportNode{Child: top, Title: func() string { return "Top" }, TitleMinRows: 5, Compact: true}
	b := &ReportNode{Child: bottom, Title: func() string { return "Bottom" }}
	body := &ReportNode{First: a, Second: b, Measure: func(int) int { return rows + 4 }, MinRows: 5, MaxShare: 0.5}
	r := NewReportRegions(&ReportNode{Rows: 3, First: &ReportNode{}, Second: &ReportNode{
		Rows: 1, FromEnd: true, First: body, Second: &ReportNode{},
	}}, ReportStop[bool]{Node: a, Available: func(rect core.Rect) bool { return rect.H > 3 }},
		ReportStop[bool]{ID: true, Node: b, Available: func(rect core.Rect) bool { return rect.H > 3 }})
	for _, h := range []int{7, 8, 9, 10, 24} {
		t.Run(fmt.Sprint(h), func(t *testing.T) {
			r.SetBounds(2, 4, 80, h)
			if top.rect.Y < 7 || top.rect.Bottom() > 4+h-1 || bottom.rect.Bottom() > 4+h-1 {
				t.Fatalf("grid overlaps reserved header/hint: top=%+v bottom=%+v", top.rect, bottom.rect)
			}
			if bottom.rect.H == 0 && bottom.rect.Y != 4+h-1 {
				t.Fatal("hidden bottom section lost its end-of-body anchor")
			}
		})
	}
	before := top.rect.H
	rows = 6
	r.Relayout()
	if top.rect.H <= before || bottom.rect.H <= 0 {
		t.Fatal("content height did not propagate without an outer resize")
	}
}

func TestReportRegionsCaptureReleaseResizeAndHeldWheelPolicies(t *testing.T) {
	for _, forward := range []bool{false, true} {
		for _, blur := range []bool{false, true} {
			t.Run(fmt.Sprintf("forward=%v/blur=%v", forward, blur), func(t *testing.T) {
				a, b := &reportFixture{}, &reportFixture{}
				na, nb := &ReportNode{Child: a}, &ReportNode{Child: b}
				split := layout.NewStackSplitter("")
				r := NewReportRegions(&ReportNode{Splitter: split, First: na, Second: nb},
					ReportStop[int]{Node: na}, ReportStop[int]{ID: 1, Node: nb})
				r.ForwardHeldWheel = forward
				r.SetBounds(0, 0, 60, 30)
				press := func(y int, buttons tcell.ButtonMask) { r.HandleMouse(tcell.NewEventMouse(3, y, buttons, 0)) }
				press(a.rect.Y+2, tcell.Button1)
				ratio := split.Ratio()
				press(split.SplitPos()+2, tcell.Button1)
				press(b.rect.Y+2, tcell.WheelDown)
				if len(b.mouse) != 0 || split.Ratio() != ratio || len(a.mouse) != 2+boolInt(forward) {
					t.Fatal("held input escaped its original child or changed the held-wheel policy")
				}
				if blur {
					r.Focus(false)
					r.Focus(true)
				} else {
					r.SetBounds(0, 0, 60, 32)
				}
				before := len(a.mouse)
				press(b.rect.Y+2, tcell.Button1)
				press(b.rect.Y+2, tcell.WheelDown)
				if len(a.mouse) != before || len(b.mouse) != 0 {
					t.Fatal("resize or blur replayed the old press")
				}
				press(-1, tcell.ButtonNone)
				if len(a.mouse) != before+1 || len(b.mouse) != 1 || r.InteractionBusy() {
					t.Fatal("outside release did not reach both children")
				}
				press(b.rect.Y+2, tcell.Button1)
				if r.Selected() != 1 || len(b.mouse) != 2 {
					t.Fatal("first fresh press after release did not work")
				}
			})
		}
	}
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func TestReportRegionsToolbarGapsDoNotReplayActions(t *testing.T) {
	calls := 0
	tools := &controls.ToolRow{Cells: []controls.ToolCell{{Label: "Run", Action: func() { calls++ }}}}
	r := NewReportRegions[int](&ReportNode{Tools: tools})
	r.SetBounds(0, 0, 40, 1)
	for range 3 {
		r.HandleMouse(tcell.NewEventMouse(1, 0, tcell.Button1, 0))
	}
	if calls != 1 {
		t.Fatalf("held toolbar press ran %d actions", calls)
	}
	r.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	r.HandleMouse(tcell.NewEventMouse(39, 0, tcell.Button1, 0))
	r.HandleMouse(tcell.NewEventMouse(1, 0, tcell.Button1, 0))
	if calls != 1 {
		t.Fatal("an inert toolbar gap became a fresh action")
	}
}

func TestReportRegionsToolsTextFollowsTheCellsItLeaves(t *testing.T) {
	calls, text := 0, "PNG 64×64"
	tools := &controls.ToolRow{Cells: []controls.ToolCell{
		{Label: "Mode", Action: func() { calls++ }},
		{Label: "Fit", Action: func() { calls++ }},
	}}
	r := NewReportRegions[int](&ReportNode{Tools: tools, ToolsText: func() string { return text }})
	for _, width := range []int{40, 16} {
		r.SetBounds(0, 0, width, 1)
		s := tuikittest.NewScreen(width, 1)
		r.Draw(s)
		row := strings.TrimRight(s.Snapshot(), "\n")
		if !strings.Contains(row, "Mode") || !strings.Contains(row, "Fit") {
			t.Fatalf("width %d: the text displaced the cells: %q", width, row)
		}
		if shown := strings.Contains(row, text); shown != (width == 40) {
			t.Fatalf("width %d: text shown = %v in %q; it must stay whole or be omitted", width, shown, row)
		}
		if width == 16 {
			// A stub ("PN" or "…") is not the whole text either: the room
			// past the cells must stay empty.
			for x := tools.Cells[1].Rect.Right(); x < width; x++ {
				if str, _, _ := s.Get(x, 0); str != " " && str != "" {
					t.Fatalf("width %d: a clipped stub %q at column %d in %q", width, str, x, row)
				}
			}
		}
	}
	r.SetBounds(0, 0, 40, 1)
	// Long enough that reserving it would leave the cells less room than
	// Mode and Fit need.
	text = strings.Repeat("x", 30)
	r.Draw(tuikittest.NewScreen(40, 1))
	if tools.Cells[1].Rect.IsZero() {
		t.Fatal("a longer unreserved text pushed a cell into More")
	}
	x := tools.Cells[1].Rect.X + 1
	r.HandleMouse(tcell.NewEventMouse(x, 0, tcell.Button1, 0))
	r.HandleMouse(tcell.NewEventMouse(x, 0, tcell.ButtonNone, 0))
	if calls != 1 {
		t.Fatalf("a press on the drawn Fit cell ran %d actions", calls)
	}
}

func TestReportRegionsRejectToolsTextWithoutItsRow(t *testing.T) {
	for name, node := range map[string]*ReportNode{
		"no tools": {ToolsText: func() string { return "x" }},
		"disabled": {Tools: &controls.ToolRow{}, ToolsText: func() string { return "x" }, Disabled: func() bool { return false }},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("NewReportRegions accepted ToolsText it cannot draw faithfully")
				}
			}()
			NewReportRegions[int](node)
		})
	}
}

func TestReportRegionsFocusAndOverlayPrecedeDomainCommands(t *testing.T) {
	a, b := &reportFixture{}, &reportFixture{}
	na, nb := &ReportNode{Child: a}, &ReportNode{Child: b}
	r := NewReportRegions(&ReportNode{Rows: 6, First: na, Second: nb},
		ReportStop[int]{Node: na}, ReportStop[int]{ID: 1, Node: nb})
	r.SetBounds(0, 0, 40, 20)
	r.Focus(true)
	domain := 0
	r.BeforeKey = func(*tcell.EventKey) bool { domain++; return false }
	a.overlay = true
	r.HandleKey(tcell.NewEventKey(tcell.KeyF5, "", 0))
	if domain != 0 || a.keys != 1 {
		t.Fatal("a report command ran beneath a child popup")
	}

	r.DrawOverlay(nil)
	if a.overlays != 1 || b.overlays != 0 {
		t.Fatal("overlay was not painted exactly once")
	}
	a.overlay = false
	if !r.HandleKey(tcell.NewEventKey(tcell.KeyTab, "", 0)) || r.Selected() != 1 || !b.focused || a.focused {
		t.Fatal("Tab did not enter the real second child before drawing")
	}
	if r.HandleKey(tcell.NewEventKey(tcell.KeyTab, "", 0)) || r.Selected() != 0 {
		t.Fatal("Tab did not leave and reset forward entry")
	}
	r.Wrap = func() bool { return true }
	r.Select(1)
	if !r.HandleKey(tcell.NewEventKey(tcell.KeyTab, "", 0)) || r.Selected() != 0 {
		t.Fatal("explicit outer-hidden wrap was lost")
	}
}

func TestReportRegionsHiddenChildrenStillReceiveOverlaySafeRelease(t *testing.T) {
	a, b := &reportFixture{}, &reportFixture{}
	na, nb := &ReportNode{Child: a}, &ReportNode{Child: b}
	sp := layout.NewStackSplitter("")
	r := NewReportRegions(&ReportNode{Splitter: sp, First: na, Second: nb},
		ReportStop[int]{Node: na}, ReportStop[int]{ID: 1, Node: nb})
	r.SetBounds(0, 0, 40, 20)
	a.overlay = true
	sp.SetCollapsed(layout.CollapseSecond)
	r.Relayout()
	r.HandleMouse(tcell.NewEventMouse(3, 5, tcell.ButtonNone, 0))
	ax, ay := a.mouse[len(a.mouse)-1].Position()
	bx, by := b.mouse[len(b.mouse)-1].Position()
	if ax != 3 || ay != 5 || bx != -1 || by != -1 || b.rect.H != 0 {
		t.Fatal("hidden sibling saw overlay release coordinates or missed its latch reset")
	}
}

func TestReportRegionsNewOverlayRejectsOldSlotInput(t *testing.T) {
	child := &reportFixture{}
	node := &ReportNode{Child: child}
	calls := 0
	button := &ReportNode{Mouse: func(*tcell.EventMouse, core.Rect) bool {
		calls++
		child.overlay = true
		return true
	}}
	r := NewReportRegions(&ReportNode{Rows: 1, First: button, Second: node},
		ReportStop[int]{Node: node})
	r.SetBounds(0, 0, 40, 20)
	r.HandleMouse(tcell.NewEventMouse(2, 0, tcell.Button1, 0))
	r.HandleMouse(tcell.NewEventMouse(2, 5, tcell.Button1, 0))
	r.HandleMouse(tcell.NewEventMouse(2, 5, tcell.WheelDown, 0))
	if calls != 1 || len(child.mouse) != 0 {
		t.Fatal("old slot gesture activated or scrolled the new popup")
	}
	r.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	r.HandleMouse(tcell.NewEventMouse(2, 5, tcell.WheelDown, 0))
	if len(child.mouse) != 2 {
		t.Fatal("physical release did not restore independent popup input")
	}
}

func TestReportRegionsContentRelayoutRetiresMovedOwner(t *testing.T) {
	a, b := &reportFixture{}, &reportFixture{}
	na, nb := &ReportNode{Child: a}, &ReportNode{Child: b}
	rows := 5
	r := NewReportRegions(&ReportNode{Measure: func(int) int { return rows }, First: na, Second: nb},
		ReportStop[int]{Node: na}, ReportStop[int]{ID: 1, Node: nb})
	r.SetBounds(0, 0, 40, 20)
	r.HandleMouse(tcell.NewEventMouse(2, 2, tcell.Button1, 0))
	rows = 1
	r.Relayout()
	r.HandleMouse(tcell.NewEventMouse(2, 4, tcell.Button1, 0))
	r.HandleMouse(tcell.NewEventMouse(2, 4, tcell.WheelDown, 0))
	if len(a.mouse) != 1 || len(b.mouse) != 0 {
		t.Fatal("content relayout replayed held input after the original child moved")
	}
	r.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	r.HandleMouse(tcell.NewEventMouse(2, 4, tcell.Button1, 0))
	if r.Selected() != 1 || len(b.mouse) != 2 {
		t.Fatal("content relayout lost the first fresh replacement-child click")
	}
}

func TestReportRegionsDrawClipsActualSlotsWithoutRelayout(t *testing.T) {
	child := &reportFixture{}
	paints := 0
	r := NewReportRegions[int](&ReportNode{Rows: 1,
		First: &ReportNode{Paint: func(s tcell.Screen, _ core.Rect) {
			paints++
			core.FillRect(s, core.Rect{W: 40, H: 20}, 'h', theme.StylePanel())
		}},
		Second: &ReportNode{Rows: 4, First: &ReportNode{Child: child},
			Second: &ReportNode{Paint: func(s tcell.Screen, _ core.Rect) {
				paints++
				core.FillRect(s, core.Rect{W: 40, H: 20}, 'f', theme.StylePanel())
			}},
		},
	})
	r.SetBounds(2, 3, 20, 8)
	s := core.NewBuffer(40, 20)
	core.FillRect(s, core.Rect{W: 40, H: 20}, '.', theme.StylePanel())
	r.DrawContent(s)
	if child.placements != 1 || child.draws != 1 || paints != 2 {
		t.Fatal("drawing replaced layout or did not draw the actual child")
	}
	for y := range 20 {
		for x := range 40 {
			want := '.'
			if r.Bounds().Contains(x, y) {
				want = 'x'
				if y == 3 {
					want = 'h'
				} else if y >= 8 {
					want = 'f'
				}
			}
			if []rune(s.Row(y))[x] != want {
				t.Fatalf("slot leaked or lost content at (%d,%d)", x, y)
			}
		}
	}
	r.SetBounds(2, 3, 20, 0)
	r.DrawContent(s)
	if child.draws != 1 || paints != 2 {
		t.Fatal("empty slots invoked their painters")
	}
}

type reportFocusOnly struct {
	ReportChild
	core.Focusable
}

func TestReportRegionsOwnBoundsExcludeHiddenFocusWithoutChildBounds(t *testing.T) {
	first, second := &reportFixture{}, &reportFixture{}
	a := &ReportNode{Child: &reportFocusOnly{ReportChild: first, Focusable: first}}
	b := &ReportNode{Child: second}
	rows := 0
	r := NewReportRegions(&ReportNode{Measure: func(int) int { return rows }, First: a, Second: b},
		ReportStop[int]{Node: a}, ReportStop[int]{ID: 1, Node: b})
	r.SetBounds(0, 0, 40, 20)
	r.Focus(true)
	r.Select(0)
	if r.Selected() != 1 || first.focused || !second.focused {
		t.Fatal("a hidden child without Bounds entered the report focus ring")
	}
	rows = 5
	r.Relayout()
	r.FocusEntry(false)
	if r.Selected() != 0 || !first.focused || second.focused {
		t.Fatal("the grown first child could not reenter the ordinary focus ring")
	}
}

func TestReportRegionsLayeredChildDrawsPopupOnlyInOverlayPhase(t *testing.T) {
	child := &reportFixture{}
	group := controls.NewTabGroupWithPages([]controls.TabPage{{Label: "General", Content: child}}, nil)
	node := &ReportNode{Child: group}
	r := NewReportRegions(node, ReportStop[int]{Node: node})
	r.SetBounds(0, 0, 60, 20)
	child.overlay = true
	s := core.NewBuffer(60, 20)
	r.DrawContent(s)
	if child.draws != 1 || child.overlays != 0 {
		t.Fatal("actual nested TabGroup painted its popup during the report content phase")
	}
	r.DrawOverlay(s)
	if child.overlays != 1 {
		t.Fatal("actual nested TabGroup popup did not paint exactly once after report content")
	}
}

func TestReportRegionsHeldWheelDoesNotMoveCapturedSplitter(t *testing.T) {
	for _, forward := range []bool{false, true} {
		t.Run(fmt.Sprint(forward), func(t *testing.T) {
			a, b := &reportFixture{}, &reportFixture{}
			split := layout.NewStackSplitter("")
			r := NewReportRegions[int](&ReportNode{
				Splitter: split,
				First:    &ReportNode{Child: a},
				Second:   &ReportNode{Child: b},
			})
			r.ForwardHeldWheel = forward
			r.SetBounds(0, 0, 60, 30)
			before := split.SplitPos()
			r.HandleMouse(tcell.NewEventMouse(3, before, tcell.Button1, 0))
			r.HandleMouse(tcell.NewEventMouse(3, before+4, tcell.WheelDown, 0))
			if split.SplitPos() != before || len(a.mouse) != 0 || len(b.mouse) != 0 {
				t.Fatal("held wheel resized the captured splitter or reached another child")
			}
			r.HandleMouse(tcell.NewEventMouse(3, before+2, tcell.Button1, 0))
			if split.SplitPos() != before+2 {
				t.Fatal("swallowing the wheel lost the original splitter drag")
			}
			r.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
			if split.Dragging() || r.InteractionBusy() {
				t.Fatal("physical release did not finish the splitter gesture")
			}
		})
	}
}

// A host lays its report out on every frame, so a drag must survive the layouts
// between its motions, and end when the report itself is resized.
func TestReportRegionsSplitterDragSurvivesRelayout(t *testing.T) {
	outer, inner := layout.NewStackSplitter(""), layout.NewStackSplitter("")
	r := NewReportRegions[int](&ReportNode{
		Splitter: outer, First: &ReportNode{Child: &reportFixture{}},
		Second: &ReportNode{Splitter: inner, First: &ReportNode{Child: &reportFixture{}}, Second: &ReportNode{Child: &reportFixture{}}},
	})
	mouse := func(y int, b tcell.ButtonMask) { r.HandleMouse(tcell.NewEventMouse(5, y, b, 0)) }
	for _, sp := range []*layout.Splitter{outer, inner} {
		r.SetBounds(0, 0, 40, 40)
		from := sp.SplitPos()
		mouse(from, tcell.Button1)
		for step := 1; step <= 4; step++ {
			r.SetBounds(0, 0, 40, 40)
			mouse(from-step, tcell.Button1)
			if sp.SplitPos() != from-step {
				t.Fatalf("after %d motions the bar is at %d, want %d", step, sp.SplitPos(), from-step)
			}
		}
		r.SetBounds(0, 0, 40, 30)
		at := sp.SplitPos()
		mouse(at+3, tcell.Button1)
		if sp.SplitPos() != at {
			t.Fatal("a drag outlived a resize of the report")
		}
		mouse(at, tcell.ButtonNone)
	}
}
