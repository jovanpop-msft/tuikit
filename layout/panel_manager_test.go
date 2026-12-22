package layout

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
	"github.com/radix29/tuikit/widgets"
)

type clipboardPanel struct {
	fakePanel
	target core.ClipboardTarget
}

func (p *clipboardPanel) FocusedClipboardTarget() core.ClipboardTarget { return p.target }

func TestPanelManagerClipboardFollowsKeyboardOwner(t *testing.T) {
	for _, framed := range []bool{false, true} {
		t.Run(fmt.Sprint(framed), func(t *testing.T) {
			pm := NewPanelManager()
			pm.SetFramed(framed)
			pm.SetBounds(0, 0, 80, 12)
			host, ok := any(pm).(core.ClipboardHost)
			if !ok {
				t.Fatal("PanelManager does not resolve its keyboard owner's clipboard")
			}
			if got := host.FocusedClipboardTarget(); got != nil {
				t.Fatal("empty manager exposed a clipboard target")
			}
			fields := []*widgets.InputField{
				widgets.NewInputField("First:", 10, false),
				widgets.NewInputField("Second:", 10, false),
			}
			for i, field := range fields {
				pm.AddPanel(&clipboardPanel{fakePanel: fakePanel{title: fmt.Sprint(i)}, target: field})
			}
			pm.SetActiveIndex(0)
			if host.FocusedClipboardTarget() != fields[0] {
				t.Fatal("selected child lost its clipboard target")
			}
			arrow := pm.arrowRect()
			pm.HandleMouse(tuikittest.Press(arrow.X+1, arrow.Y))
			pm.HandleMouse(tuikittest.Release(arrow.X+1, arrow.Y))
			pm.HandleKey(tuikittest.Key(tcell.KeyDown))
			if !pm.comboOpen || host.FocusedClipboardTarget() != nil {
				t.Fatal("tab-list chrome exposed a background child")
			}
			pm.HandleKey(tuikittest.Key(tcell.KeyEscape))
			host.FocusedClipboardTarget().Paste("fresh")
			if fields[0].Value() != "" || fields[1].Value() != "fresh" {
				t.Fatal("fresh paste did not resolve the newly selected child")
			}
			pm.SetActiveIndex(pm.AddPanel(&fakePanel{title: "No clipboard"}))
			if host.FocusedClipboardTarget() != nil {
				t.Fatal("a non-clipboard panel exposed the previous child")
			}
		})
	}
}

func TestComboScrollbarGestureStaysOwnedAfterClose(t *testing.T) {
	for _, framed := range []bool{false, true} {
		for _, close := range []struct {
			name string
			run  func(*PanelManager)
		}{
			{"narrow-resize", func(pm *PanelManager) {
				width := 0
				if framed {
					width = 5
				}
				pm.SetBounds(3, 2, width, 12)
			}},
			{"short-resize", func(pm *PanelManager) {
				height := 1
				if framed {
					height = 2
				}
				pm.SetBounds(3, 2, 70, height)
			}},
			{"framing-toggle", func(pm *PanelManager) {
				pm.SetFramed(false)
				pm.SetBounds(3, 2, 70, 2)
				pm.SetFramed(true)
			}},
			{"escape", func(pm *PanelManager) {
				pm.HandleKey(tuikittest.Key(tcell.KeyEscape, tcell.ModNone))
			}},
			{"blur", func(pm *PanelManager) {
				pm.Focus(false)
			}},
		} {
			t.Run(fmt.Sprintf("%t/%s", framed, close.name), func(t *testing.T) {
				pm := NewPanelManager()
				pm.SetFramed(framed)
				for i := range 30 {
					pm.AddPanel(&fakePanel{title: fmt.Sprint(i)})
				}
				pm.SetBounds(3, 2, 70, 12)
				arrow := pm.Bounds().Right() - 3
				pm.HandleMouse(tuikittest.Press(arrow, 2))
				pm.HandleMouse(tuikittest.Release(arrow, 2))
				x, w, _ := pm.comboGeom()
				pm.HandleMouse(tuikittest.Press(x+w-1, pm.contentY()+3))
				if !pm.comboSbDragging {
					t.Fatal("fixture did not start a combo scrollbar drag")
				}
				p := pm.ActivePanel().(*fakePanel)
				p.mouse = nil
				close.run(pm)
				if pm.comboOpen || pm.comboSbDragging {
					t.Fatal("combo or its scrollbar drag survived closing")
				}
				pm.SetBounds(3, 2, 70, 12)
				pm.HandleMouse(tuikittest.Press(10, 7))
				pm.HandleMouse(tuikittest.Press(100, 30))
				if len(p.mouse) != 0 {
					t.Fatalf("closed scrollbar's held press reached the child: %v", p.mouse)
				}
				pm.HandleMouse(tuikittest.Release(100, 30))
				if !slices.Equal(p.mouse, []tcell.ButtonMask{tcell.ButtonNone}) {
					t.Fatal("child did not receive the release")
				}
				pm.HandleMouse(tuikittest.Press(10, 7))
				if !slices.Equal(p.mouse, []tcell.ButtonMask{tcell.ButtonNone, tcell.Button1}) {
					t.Fatal("next fresh child press did not recover after release")
				}
			})
		}
	}
}

func TestPanelManagerBlurClosesOwnComboWithoutChangingActiveTab(t *testing.T) {
	for _, framed := range []bool{false, true} {
		pm, _ := openCombo(t, 30, 80, 12)
		pm.SetFramed(framed)
		pm.Focus(true)
		active := pm.ActivePanel()
		if !pm.comboOpen {
			t.Fatal("focusing dismissed the open combo")
		}
		pm.Focus(false)
		if pm.Focused() || pm.comboOpen || pm.OverlayActive() {
			t.Fatal("blur left the manager's combo owning input")
		}
		if pm.ActivePanel() != active {
			t.Fatal("blur changed the selected tab")
		}
	}
}

func TestPanelManagerFramedNarrowComboKeepsReadableEntries(t *testing.T) {
	for _, size := range []struct{ w, h int }{{6, 5}, {6, 6}, {7, 5}, {7, 6}} {
		t.Run(fmt.Sprintf("%dx%d", size.w, size.h), func(t *testing.T) {
			pm := NewPanelManager()
			pm.SetFramed(true)
			titles := []string{"Alpha", "Beta", "Gamma", "Delta"}
			for _, title := range titles {
				pm.AddPanel(&fakePanel{title: title})
			}
			pm.SetBounds(3, 2, size.w, size.h)
			arrow := pm.arrowRect()
			pm.HandleMouse(tuikittest.Press(arrow.X, arrow.Y))
			pm.HandleMouse(tuikittest.Release(arrow.X, arrow.Y))
			if !pm.comboOpen {
				t.Fatal("drawn arrow did not open its combo")
			}
			s := tuikittest.NewScreen(20, 12)
			pm.Draw(s)
			x, w, h := pm.comboGeom()
			if len(titles) > h {
				w--
			}
			for row := range h {
				if got := s.Text(x, pm.contentY()+row, w); !strings.Contains(got, titles[row][:1]) {
					t.Fatalf("entry %q is unreadable: %q", titles[row], got)
				}
			}
			pm.HandleMouse(tuikittest.Press(x, pm.contentY()+1))
			if pm.ActiveIndex() != 1 || pm.comboOpen {
				t.Fatal("click did not select the visibly labelled second entry")
			}
		})
	}
}

func TestPanelManagerFramedBoundsPreserveManualComboViewport(t *testing.T) {
	pm, _ := openCombo(t, 30, 80, 12)
	pm.SetFramed(true)
	pm.HandleMouse(tuikittest.Release(78, 0))
	x, _, _ := pm.comboGeom()
	scroll := func() {
		for range 8 {
			pm.HandleMouse(tuikittest.Mouse(x, pm.contentY()+1, tcell.WheelDown))
		}
		if pm.comboScroll == 0 || pm.ActiveIndex() != 0 {
			t.Fatal("fixture did not scroll away from the unchanged active tab")
		}
	}
	scroll()
	offset := pm.comboScroll
	for _, bounds := range []core.Rect{
		{W: 80, H: 12},
		{X: 2, Y: 3, W: 80, H: 12},
		{X: 2, Y: 3, W: 81, H: 12},
		{X: 2, Y: 3, W: 79, H: 12},
	} {
		pm.SetBounds(bounds.X, bounds.Y, bounds.W, bounds.H)
		if !pm.comboOpen || pm.comboScroll != offset {
			t.Fatalf("same-capacity bounds %v discarded manual scroll %d: %d", bounds, offset, pm.comboScroll)
		}
	}
	pm.SetBounds(2, 3, 79, 10)
	if pm.comboScroll != 0 {
		t.Fatal("changed row capacity did not reconcile the active tab")
	}
	x, _, _ = pm.comboGeom()
	scroll()
	pm.SetFramed(false)
	if pm.comboScroll != 0 {
		t.Fatal("framing toggle changed row capacity without reconciling the active tab")
	}
}

func TestPanelManagerFramedTabsAndComboUseDrawnInnerGeometry(t *testing.T) {
	pm := NewPanelManager()
	pm.SetFramed(true)
	for i := range 30 {
		title := fmt.Sprintf("Tab %02d 界", i)
		if i == 28 {
			title = "Long query 界 with more than twenty columns"
		}
		pm.AddPanel(&framePanel{fakePanel: fakePanel{title: title, closable: i != 0}, dirty: i == 29})
	}
	pm.SetBounds(3, 2, 70, 10)
	s := tuikittest.NewScreen(80, 16)
	pm.SetActiveIndex(28)
	pm.Draw(s)
	first, tabs := pm.tabStrip()
	long := tabs[28-first][0]
	if s.Text(long.X, 2, long.W) != " "+core.Truncate(pm.panels[28].Title(), 20)+" " {
		t.Fatal("long Unicode title did not fit its complete drawn segment")
	}
	pm.SetActiveIndex(29)
	pm.Draw(s)
	first, tabs = pm.tabStrip()
	visible := 29 - first
	if visible < 0 || visible >= len(tabs) {
		t.Fatal("last active tab was not scrolled into view")
	}
	label := tabs[visible][0]
	if s.Text(label.X, 2, label.W) != " Tab 29 界* " {
		t.Fatal("dirty Unicode caption was clipped or double-inset")
	}
	closed := -1
	pm.OnCloseTab = func(i int) { closed = i }
	close := tabs[visible][1]
	pm.HandleMouse(tuikittest.Press(close.X, 2))
	if closed != 29 {
		t.Fatalf("drawn close glyph closed %d, want 29", closed)
	}
	pm.HandleMouse(tuikittest.Release(close.X, 2))
	pm.SetActiveIndex(0)
	pm.Draw(s)
	if s.Text(4, 2, core.DisplayWidth(" Tab 00 界 ")) != " Tab 00 界 " {
		t.Fatal("first nonclosable label is not at the single inset")
	}
	_, tabs = pm.tabStrip()
	if tabs[0][1].W != 0 {
		t.Fatal("nonclosable tab acquired a close target")
	}
	pm.SetActiveIndex(29)
	arrowX := pm.Bounds().Right() - 3
	pm.HandleMouse(tuikittest.Press(arrowX, 2))
	pm.HandleMouse(tuikittest.Release(arrowX, 2))
	pm.Draw(s)
	listX, listW, listH := pm.comboGeom()
	if listX < 4 || listX+listW > pm.Bounds().Right()-1 || listH != 8 {
		t.Fatalf("combo escaped inset: %d,%d,%d", listX, listW, listH)
	}
	if s.Text(listX+1, 3+listH-1, core.DisplayWidth("Tab 29 界")) != "Tab 29 界" {
		t.Fatal("combo did not keep the active last row visible above the bottom border")
	}
	assertPanelFrame(t, s, pm.Bounds(), theme.StyleBorder())
	pm.HandleMouse(tuikittest.Mouse(listX+1, 4, tcell.WheelUp))
	pm.Draw(s)
	want := pm.comboScroll + 1
	if s.Text(listX+1, 4, 6) != fmt.Sprintf("Tab %02d", want) {
		t.Fatal("fixture did not draw the combo row being clicked")
	}
	pm.HandleMouse(tuikittest.Press(listX+1, 4))
	pm.HandleMouse(tuikittest.Release(listX+1, 4))
	if pm.comboOpen || pm.ActiveIndex() != want {
		t.Fatal("combo hit-test disagreed with the rendered row")
	}
	pm.HandleMouse(tuikittest.Press(arrowX, 2))
	pm.HandleMouse(tuikittest.Release(arrowX, 2))
	pm.HandleMouse(tuikittest.Press(listX+listW-1, 6))
	pm.HandleMouse(tuikittest.Press(100, 30))
	if !pm.comboOpen || pm.ActiveIndex() != want || pm.comboScroll != pm.comboScrollMax(listH) {
		t.Fatal("combo scrollbar lost its drag across the frame")
	}
	pm.HandleMouse(tuikittest.Release(100, 30))
	pm.SetBounds(3, 2, 70, 5)
	if pm.comboScroll > pm.active || pm.active >= pm.comboScroll+3 {
		t.Fatal("resize left the active combo row hidden")
	}
	pm.SetBounds(3, 2, 5, 5)
	if pm.comboOpen || pm.comboSbDragging {
		t.Fatal("resize retained a combo without drawable chrome")
	}
	pm.SetBounds(3, 2, 70, 5)
	pm.setComboOpen(true)
	pm.SetBounds(3, 2, 70, 2)
	if pm.comboOpen {
		t.Fatal("zero-height content retained an invisible combo")
	}
	pm.SetFramed(false)
	pm.setComboOpen(true)
	if !pm.comboOpen {
		t.Fatal("fixture did not open a list with legacy one-row content")
	}
	pm.SetFramed(true)
	if pm.comboOpen {
		t.Fatal("enabling the frame retained a now-invisible combo")
	}
}

func TestPanelManagerDismissedOverlayStillLetsFrameOwnPress(t *testing.T) {
	for _, point := range [][2]int{{52, 5}, {3, 5}, {10, 13}, {3, 2}, {49, 2}} {
		t.Run(fmt.Sprint(point), func(t *testing.T) {
			pm := NewPanelManager()
			pm.SetFramed(true)
			p := &framePanel{fakePanel: fakePanel{title: "A"}, popup: true}
			pm.AddPanel(p)
			pm.SetBounds(3, 2, 50, 12)
			if !pm.HandleMouse(tuikittest.Press(point[0], point[1])) {
				t.Fatal("declined popup press on frame was not claimed by chrome")
			}
			if p.popup || !slices.Equal(p.mouse, []tcell.ButtonMask{tcell.Button1}) {
				t.Fatal("dismiss press did not reach the overlay exactly once")
			}
			if point == [2]int{49, 2} && !pm.comboOpen {
				t.Fatal("dismissed overlay did not let the arrow act on its fresh press")
			}
			p.mouse = nil
			pm.HandleMouse(tuikittest.Press(10, 5))
			pm.HandleMouse(tuikittest.Press(0, 0))
			if len(p.mouse) != 0 {
				t.Fatal("frame-owned held motion leaked to the child after popup dismissal")
			}
			pm.HandleKey(tuikittest.Key(tcell.KeyEscape, tcell.ModNone))
			pm.HandleMouse(tuikittest.Release(0, 0))
			pm.HandleMouse(tuikittest.Press(10, 5))
			if !slices.Equal(p.mouse, []tcell.ButtonMask{tcell.ButtonNone, tcell.Button1}) {
				t.Fatal("release or subsequent fresh child press did not recover")
			}
		})
	}
	pm := NewPanelManager()
	pm.SetFramed(true)
	p := &framePanel{fakePanel: fakePanel{title: "A"}, popup: true}
	pm.AddPanel(p)
	pm.SetBounds(3, 2, 50, 12)
	if pm.HandleMouse(tuikittest.Press(0, 0)) || pm.press.Held() || p.popup {
		t.Fatal("outside dismissal did not fall through to a sibling")
	}
}

func TestPanelManagerChromeOwnsPressAfterFramingDisabledAndPanelReplaced(t *testing.T) {
	for _, switchFirst := range []bool{false, true} {
		pm := NewPanelManager()
		pm.SetFramed(true)
		a := &fakePanel{title: "A"}
		b := &framePanel{fakePanel: fakePanel{title: "B"}}
		pm.AddPanel(a)
		pm.AddPanel(b)
		pm.SetBounds(3, 2, 50, 12)
		pm.HandleMouse(tuikittest.Press(52, 5))
		if switchFirst {
			pm.SetActiveIndex(1)
		}
		pm.SetFramed(false)
		if !switchFirst {
			pm.SetActiveIndex(1)
		}
		b.popup = true
		pm.HandleMouse(tuikittest.Press(10, 5))
		if len(b.mouse) != 0 || !b.popup {
			t.Fatal("old chrome press reached a replacement popup after unframing")
		}
		pm.HandleMouse(tuikittest.Release(10, 5))
		pm.HandleMouse(tuikittest.Press(10, 5))
		if b.popup || !slices.Equal(b.mouse, []tcell.ButtonMask{tcell.ButtonNone, tcell.Button1}) {
			t.Fatal("replacement popup did not recover after the real release")
		}
	}
}

func TestPanelManagerFramedSingleRowComboHasNoAbsoluteScrollbar(t *testing.T) {
	pm, s := openCombo(t, 30, 80, 3)
	pm.SetFramed(true)
	pm.HandleMouse(tuikittest.Release(78, 0))
	x, w, h := pm.comboGeom()
	if h != 1 {
		t.Fatal("fixture did not produce a one-row list")
	}
	for range 3 {
		pm.HandleMouse(tuikittest.Mouse(x, pm.contentY(), tcell.WheelDown))
	}
	pm.Draw(s)
	if s.RuneAt(x+w-1, pm.contentY()) != ' ' {
		t.Fatal("one-row combo drew an unusable absolute scrollbar")
	}
	pm.HandleMouse(tuikittest.Press(x+w-1, pm.contentY()))
	if pm.ActiveIndex() != 3 || pm.comboOpen {
		t.Fatal("click did not select the visible scrolled row")
	}
}

func TestPanelManagerScrollbarShrunkToOneRowKeepsOwnershipWithoutJumping(t *testing.T) {
	pm, _ := openCombo(t, 30, 80, 12)
	pm.SetFramed(true)
	pm.HandleMouse(tuikittest.Release(78, 0))
	x, w, _ := pm.comboGeom()
	pm.HandleMouse(tuikittest.Press(x+w-1, pm.contentY()+3))
	if !pm.comboSbDragging {
		t.Fatal("fixture did not start a scrollbar drag")
	}
	pm.SetBounds(0, 0, 80, 3)
	for range 3 {
		pm.HandleMouse(tuikittest.Mouse(x, pm.contentY(), tcell.WheelDown))
	}
	offset := pm.comboScroll
	pm.HandleMouse(tuikittest.Press(x+w-1, pm.contentY()))
	if !pm.comboOpen || pm.comboScroll != offset || pm.ActiveIndex() != 0 {
		t.Fatal("hidden one-row scrollbar lost ownership or reset the viewport")
	}
	pm.HandleMouse(tuikittest.Release(x+w-1, pm.contentY()))
	pm.HandleKey(tuikittest.Key(tcell.KeyDown, tcell.ModNone))
	if pm.ActiveIndex() != 1 || pm.comboScroll != 1 {
		t.Fatal("one-row combo keyboard navigation did not recover after release")
	}
}

func TestPanelManagerFramedWideningPreservesWideTitlePrefixes(t *testing.T) {
	pm := NewPanelManager()
	pm.SetFramed(true)
	titles := []string{"東京市街", "大阪市街", "北京市街", "上海市街", "京都市街"}
	for _, title := range titles {
		pm.AddPanel(&fakePanel{title: title})
	}
	pm.SetBounds(3, 2, 7, 5)
	pm.setComboOpen(true)
	visibleRunes := make([]int, 3)
	for width := 7; width <= 16; width++ {
		pm.SetBounds(3, 2, width, 5)
		s := tuikittest.NewScreen(30, 12)
		pm.Draw(s)
		x, w, h := pm.comboGeom()
		for row := range h {
			got := s.Text(x, pm.contentY()+row, w-1)
			if !strings.ContainsRune(got, []rune(titles[row])[0]) {
				t.Fatalf("width %d erased the prefix of %q: %q", width, titles[row], got)
			}
			count := 0
			for _, r := range got {
				if strings.ContainsRune(titles[row], r) {
					count++
				}
			}
			if count < visibleRunes[row] {
				t.Fatalf("width %d reduced the readable prefix: %q", width, got)
			}
			visibleRunes[row] = count
		}
	}
}

func TestPanelManagerFramingPreservesSplitterOuterBounds(t *testing.T) {
	for _, dir := range []SplitterDir{SplitterVertical, SplitterHorizontal} {
		sp := NewSplitter(dir, 0.5)
		if dir == SplitterVertical {
			sp.SetBounds(3, 2, 0, 12)
		} else {
			sp.SetBounds(3, 2, 40, 0)
		}
		want := sp.SecondRect()
		pm := NewPanelManager()
		p := &framePanel{fakePanel: fakePanel{title: "A"}}
		pm.AddPanel(p)
		pm.SetBounds(want.X, want.Y, want.W, want.H)
		for _, framed := range []bool{true, false, true} {
			pm.SetFramed(framed)
			if got := pm.Bounds(); got != want {
				t.Fatalf("framing changed splitter geometry: got %v, want %v", got, want)
			}
			if framed && (p.rect.W < 0 || p.rect.H < 0) {
				t.Fatal("framed content dimensions were not clamped independently")
			}
		}
	}
}

func TestPanelManagerFramedChildPopupCanCrossFrameAndDismissThere(t *testing.T) {
	pm := NewPanelManager()
	pm.SetFramed(true)
	p := &framePanel{fakePanel: fakePanel{title: "A"}, popup: true}
	pm.AddPanel(p)
	pm.SetBounds(3, 2, 50, 12)
	s := tuikittest.NewScreen(60, 18)
	pm.Draw(s)
	if s.Text(3, 4, 5) != "popup" {
		t.Fatal("frame clipped or overpainted a legitimate child popup")
	}
	pm.HandleMouse(tuikittest.Mouse(52, 2, tcell.Button2))
	if p.popup || !slices.Equal(p.mouse, []tcell.ButtonMask{tcell.Button2}) {
		t.Fatal("frame swallowed a child overlay's dismiss press")
	}
	pm.HandleMouse(tuikittest.Release(52, 2))
	p.mouse = nil
	for _, point := range [][2]int{{3, 5}, {52, 5}, {20, 13}, {10, 1}, {10, 14}} {
		pm.HandleMouse(tuikittest.Mouse(point[0], point[1], tcell.WheelDown))
	}
	if len(p.mouse) != 0 {
		t.Fatal("non-content positions reached the child without an owned gesture/overlay")
	}
	p.popup = true
	pm.setComboOpen(true)
	pm.Draw(s)
	x, _, _ := pm.comboGeom()
	if s.Text(x+1, 3, 1) != "A" {
		t.Fatal("child was drawn above the PanelManager combo")
	}
}

type framePanel struct {
	fakePanel
	rect  core.Rect
	dirty bool
	popup bool
	draws int
}

func (p *framePanel) SetBounds(x, y, w, h int) { p.rect = core.Rect{X: x, Y: y, W: w, H: h} }
func (p *framePanel) Dirty() bool              { return p.dirty }
func (p *framePanel) OverlayActive() bool      { return p.popup }
func (p *framePanel) Draw(s tcell.Screen) {
	p.draws++
	core.FillRect(s, p.rect, '.', theme.StylePanel())
	if p.popup {
		core.DrawText(s, p.rect.X-1, p.rect.Y+1, theme.StyleDialog(), "popup")
	}
}
func (p *framePanel) HandleMouse(ev *tcell.EventMouse) bool {
	if ev.Buttons() == tcell.Button1 || ev.Buttons() == tcell.Button2 {
		p.popup = false
	}
	return p.fakePanel.HandleMouse(ev)
}

func assertPanelFrame(t *testing.T, s *tuikittest.Screen, r core.Rect, style tcell.Style) {
	t.Helper()
	for _, point := range []struct {
		x, y int
		want rune
	}{
		{r.X, r.Y, '┌'}, {r.Right() - 1, r.Y, '┐'},
		{r.X, r.Bottom() - 1, '└'}, {r.Right() - 1, r.Bottom() - 1, '┘'},
	} {
		if s.RuneAt(point.x, point.y) != point.want || s.StyleAt(point.x, point.y) != style {
			t.Fatalf("frame corner (%d,%d) = %q %v, want %q %v",
				point.x, point.y, s.RuneAt(point.x, point.y), s.StyleAt(point.x, point.y), point.want, style)
		}
	}
	for y := r.Y + 1; y < r.Bottom()-1; y++ {
		for _, x := range []int{r.X, r.Right() - 1} {
			if s.RuneAt(x, y) != '│' || s.StyleAt(x, y) != style {
				t.Fatalf("frame side overwritten at %d,%d", x, y)
			}
		}
	}
	for x := r.X + 1; x < r.Right()-1; x++ {
		if s.RuneAt(x, r.Bottom()-1) != '─' || s.StyleAt(x, r.Bottom()-1) != style {
			t.Fatalf("frame bottom overwritten at %d", x)
		}
	}
}

func TestPanelManagerFrameSharesBoundsAndLiveFocusWithoutChangingDefault(t *testing.T) {
	saved := *theme.Active()
	t.Cleanup(func() { theme.SetPalette(saved) })
	pm := NewPanelManager()
	a := &framePanel{fakePanel: fakePanel{title: "A"}}
	b := &framePanel{fakePanel: fakePanel{title: "B"}}
	pm.AddPanel(a)
	pm.AddPanel(b)
	pm.SetBounds(2, 2, 36, 10)
	if want := (core.Rect{X: 2, Y: 3, W: 36, H: 9}); a.rect != want {
		t.Fatalf("default child bounds = %v, want legacy %v", a.rect, want)
	}
	pm.SetFramed(true)
	want := core.Rect{X: 3, Y: 3, W: 34, H: 8}
	if a.rect != want {
		t.Fatalf("framed child bounds = %v, want %v", a.rect, want)
	}
	s := tuikittest.NewScreen(44, 18)
	for _, palette := range []theme.Palette{theme.Default, theme.Light, theme.MC, theme.MCRetro, theme.Classic, theme.Norton} {
		theme.SetPalette(palette)
		for _, focused := range []bool{false, true} {
			pm.Focus(focused)
			pm.Draw(s)
			style := theme.StyleBorder()
			if focused {
				style = theme.StyleActiveBorder()
			}
			assertPanelFrame(t, s, pm.Bounds(), style)
			if s.RuneAt(want.X, want.Y) != '.' || pm.ActiveIndex() != 0 {
				t.Fatal("frame changed the selected tab or overwrote the child")
			}
			wantRune, wantStyle := '─', style
			if palette.TabWellFillsRow {
				wantRune, wantStyle = ' ', theme.StyleTabWell() // Classic: the tab well fills the row
			}
			if s.RuneAt(20, 2) != wantRune || s.StyleAt(20, 2) != wantStyle {
				t.Fatal("unused caption row is not a continuous border")
			}
		}
	}
	pm.SetActiveIndex(1)
	if b.rect != want {
		t.Fatal("tab switch did not use the same inset")
	}
	pm.SetBounds(4, 3, 30, 8)
	if b.rect != (core.Rect{X: 5, Y: 4, W: 28, H: 6}) {
		t.Fatal("resize did not update the shared inset")
	}
	pm.SetFramed(false)
	if b.rect != (core.Rect{X: 4, Y: 4, W: 30, H: 7}) {
		t.Fatal("disabling the frame did not restore legacy geometry")
	}
	pm.SetFramed(true)
	pm.RemovePanel(1)
	pm.RemovePanel(0)
	pm.EmptyText = ""
	pm.Draw(s)
	assertPanelFrame(t, s, pm.Bounds(), theme.StyleActiveBorder())
	topRune := '─'
	if theme.Active().TabWellFillsRow {
		topRune = ' '
	}
	if s.RuneAt(5, 4) != ' ' || s.RuneAt(10, 3) != topRune {
		t.Fatal("removing the last panel left old content or broke the frame")
	}
}

func TestPanelManagerSelectedCaptionTracksFramedFocus(t *testing.T) {
	saved := *theme.Active()
	t.Cleanup(func() { theme.SetPalette(saved) })
	for _, palette := range []theme.Palette{theme.Default, theme.Light, theme.MC, theme.MCRetro, theme.Classic, theme.Norton} {
		theme.SetPalette(palette)
		for _, framed := range []bool{false, true} {
			pm := NewPanelManager()
			pm.AddPanel(&fakePanel{title: "A", closable: true})
			pm.AddPanel(&fakePanel{title: "B", closable: true})
			pm.SetFramed(framed)
			pm.SetBounds(2, 2, 60, 8)
			s := tuikittest.NewScreen(66, 12)
			for _, focused := range []bool{true, false, true} {
				pm.Focus(focused)
				for selected := range 2 {
					pm.SetActiveIndex(selected)
					pm.Draw(s)
					first, segments := pm.tabStrip()
					segment := segments[selected-first]
					want := theme.StyleTitleActive()
					if framed && !focused {
						want = theme.StyleTabLastActive()
					}
					if s.RuneAt(segment[0].X+1, 2) != rune('A'+selected) {
						t.Fatal("selected caption was not rendered at its tab")
					}
					for _, x := range []int{segment[0].X + 1, segment[1].X} {
						if s.StyleAt(x, 2) != want {
							t.Fatalf("framed=%v focused=%v selected=%d: caption/close style = %v, want %v",
								framed, focused, selected, s.StyleAt(x, 2), want)
						}
					}
				}
			}
		}
	}
}

func TestPanelManagerFramedTinySizesNeverPaintOrRouteOutside(t *testing.T) {
	for w := -1; w <= 7; w++ {
		for h := -1; h <= 5; h++ {
			t.Run(fmt.Sprintf("%dx%d", w, h), func(t *testing.T) {
				pm := NewPanelManager()
				pm.SetFramed(true)
				p := &framePanel{fakePanel: fakePanel{title: "long dirty title", closable: true}, dirty: true}
				pm.AddPanel(p)
				pm.SetBounds(3, 2, w, h)
				want := core.Rect{X: 4, Y: 3, W: max(0, w-2), H: max(0, h-2)}
				if p.rect != want {
					t.Fatalf("tiny child = %v, want %v", p.rect, want)
				}
				s := tuikittest.NewScreen(16, 10)
				core.FillRect(s, core.Rect{W: 16, H: 10}, '!', theme.StylePanel())
				pm.Draw(s)
				for y := range 10 {
					for x := range 16 {
						if !pm.Bounds().Contains(x, y) && s.RuneAt(x, y) != '!' {
							t.Fatalf("painted outside %v at %d,%d", pm.Bounds(), x, y)
						}
					}
				}
				if w >= 2 && h >= 2 {
					assertPanelFrame(t, s, pm.Bounds(), theme.StyleBorder())
				} else if w > 0 && h > 0 {
					for y := 2; y < 2+h; y++ {
						for x := 3; x < 3+w; x++ {
							glyph := '│'
							if h == 1 {
								glyph = '─'
							}
							if s.RuneAt(x, y) != glyph {
								t.Fatal("tiny frame disappeared instead of drawing an in-bounds degenerate border")
							}
						}
					}
				}
				if (want.W == 0 || want.H == 0) && p.draws != 0 {
					t.Fatal("empty child was still drawn")
				}
				pm.setComboOpen(true)
				if pm.comboOpen != (w >= 6 && h >= 3) {
					t.Fatal("tiny combo visibility differs from drawable chrome/content")
				}
				pm.setComboOpen(false)
				pm.HandleMouse(tuikittest.Press(3, 2))
				for _, button := range p.mouse {
					if button == tcell.Button1 {
						t.Fatal("tiny border press reached the child")
					}
				}
			})
		}
	}
	pm := NewPanelManager()
	pm.SetFramed(true)
	pm.SetBounds(3, 2, 8, 4)
	pm.EmptyText = "this caption cannot overwrite corners"
	s := tuikittest.NewScreen(16, 10)
	pm.Draw(s)
	assertPanelFrame(t, s, pm.Bounds(), theme.StyleBorder())
}

func TestPanelManagerFramedBorderOwnsPressAndChildKeepsOutsideDrag(t *testing.T) {
	pm := NewPanelManager()
	pm.SetFramed(true)
	a := &framePanel{fakePanel: fakePanel{title: "A"}}
	b := &framePanel{fakePanel: fakePanel{title: "B"}}
	pm.AddPanel(a)
	pm.AddPanel(b)
	pm.SetBounds(3, 2, 50, 12)
	for _, point := range [][2]int{{3, 2}, {52, 2}, {3, 5}, {52, 5}, {20, 13}} {
		a.mouse, b.mouse = nil, nil
		if !pm.HandleMouse(tuikittest.Press(point[0], point[1])) {
			t.Fatal("border press was not claimed")
		}
		pm.HandleMouse(tuikittest.Press(10, 6))
		if !pm.HandleMouse(tuikittest.Press(90, 30)) {
			t.Fatal("border hold outside was not consumed")
		}
		if len(a.mouse) != 0 || len(b.mouse) != 0 || pm.comboOpen || pm.ActiveIndex() != 0 {
			t.Fatal("border gesture leaked into a child or tab control")
		}
		pm.HandleMouse(tuikittest.Release(90, 30))
	}
	a.mouse = nil
	pm.HandleMouse(tuikittest.Press(10, 6))
	pm.HandleMouse(tuikittest.Press(3, 5))
	pm.HandleMouse(tuikittest.Press(90, 30))
	pm.HandleMouse(tuikittest.Release(90, 30))
	if !slices.Equal(a.mouse, []tcell.ButtonMask{tcell.Button1, tcell.Button1, tcell.Button1, tcell.ButtonNone}) {
		t.Fatalf("child did not keep its outside drag: %v", a.mouse)
	}
	a.mouse, b.mouse = nil, nil
	pm.HandleMouse(tuikittest.Press(3, 5))
	pm.SetBounds(4, 3, 48, 10)
	pm.SetActiveIndex(1)
	pm.HandleMouse(tuikittest.Press(10, 6))
	pm.HandleMouse(tuikittest.Release(90, 30))
	if !slices.Equal(a.mouse, []tcell.ButtonMask{tcell.ButtonNone}) ||
		!slices.Equal(b.mouse, []tcell.ButtonMask{tcell.ButtonNone}) {
		t.Fatal("resize/tab switch lost the frame press latch or its releases")
	}
	pm.HandleMouse(tuikittest.Press(10, 6))
	if b.mouse[len(b.mouse)-1] != tcell.Button1 {
		t.Fatal("fresh child press did not recover after release")
	}
	pm = NewPanelManager()
	pm.SetFramed(true)
	op := &openerPanel{fakePanel: fakePanel{title: "Opener"}, pm: pm}
	pm.AddPanel(op)
	pm.SetBounds(3, 2, 50, 12)
	pm.HandleMouse(tuikittest.Press(10, 6))
	if op.opened == nil {
		t.Fatal("child press did not switch panels")
	}
	pm.SetBounds(5, 3, 48, 10)
	pm.HandleMouse(tuikittest.Press(5, 4))
	pm.HandleMouse(tuikittest.Press(90, 30))
	if len(op.opened.mouse) != 0 {
		t.Fatal("stranded child's drag reached its replacement across the frame")
	}
	pm.HandleMouse(tuikittest.Release(90, 30))
	if !slices.Equal(op.mouse, []tcell.ButtonMask{tcell.Button1, tcell.ButtonNone}) ||
		!slices.Equal(op.opened.mouse, []tcell.ButtonMask{tcell.ButtonNone}) {
		t.Fatal("stranded framed child or its replacement lost the release")
	}
}

// fakePanel is a minimal Panel (+ optionally Closable) for PanelManager
// tests that don't need real rendering or input handling.
type fakePanel struct {
	title    string
	closable bool

	// mouse records the button state of every event the panel manager
	// actually routed through, so a test can assert what did not reach the
	// panel as well as what did.
	mouse []tcell.ButtonMask
}

func (p *fakePanel) SetBounds(x, y, w, h int)          {}
func (p *fakePanel) Draw(s tcell.Screen)               {}
func (p *fakePanel) HandleKey(ev *tcell.EventKey) bool { return false }
func (p *fakePanel) HandleMouse(ev *tcell.EventMouse) bool {
	p.mouse = append(p.mouse, ev.Buttons())
	return false
}
func (p *fakePanel) Title() string  { return p.title }
func (p *fakePanel) Closable() bool { return p.closable }

// TestPanelManagerNonClosablePanelNeverFiresOnCloseTab confirms a panel
// that implements Closable and returns false (e.g. Object Explorer
// Details) can never trigger OnCloseTab via a tab-bar click — Draw skips
// drawing its [x] entirely (closeW == 0), and HandleMouse's hit-testing
// walk must skip the close-button check the same way, or a click landing
// where the glyph would have been for a closable panel could still close
// this one.
func TestPanelManagerNonClosablePanelNeverFiresOnCloseTab(t *testing.T) {
	pm := NewPanelManager()
	pm.AddPanel(&fakePanel{title: "Object Explorer Details", closable: false})
	pm.AddPanel(&fakePanel{title: "Query 1", closable: true})
	pm.SetBounds(0, 0, 80, 24)

	closed := -1
	pm.OnCloseTab = func(i int) { closed = i }

	for x := range 40 {
		pm.HandleMouse(tcell.NewEventMouse(x, 0, tcell.ButtonNone, tcell.ModNone))
		pm.HandleMouse(tcell.NewEventMouse(x, 0, tcell.Button1, tcell.ModNone))
	}
	if closed == 0 {
		t.Fatalf("OnCloseTab fired for panel 0, which is non-closable")
	}
}

// TestPanelManagerClosablePanelStillClosesViaClick is the mirror check:
// a panel that doesn't implement Closable (the common case, e.g. a query
// editor) must still close normally by clicking its [x].
func TestPanelManagerClosablePanelStillClosesViaClick(t *testing.T) {
	pm := NewPanelManager()
	pm.AddPanel(&fakePanel{title: "Object Explorer Details", closable: false})
	pm.AddPanel(&fakePanel{title: "Query 1", closable: true})
	pm.SetBounds(0, 0, 80, 24)

	closed := -1
	pm.OnCloseTab = func(i int) { closed = i }

	// Each x is a separate fresh press (release first) — the press latch
	// would otherwise treat this sweep as one held drag and swallow every
	// position after the first, since it has no bearing on cursor motion
	// speed/distance, only on whether a release was seen since the last
	// press.
	found := false
	for x := 0; x < 60 && !found; x++ {
		pm.HandleMouse(tcell.NewEventMouse(x, 0, tcell.ButtonNone, tcell.ModNone))
		pm.HandleMouse(tcell.NewEventMouse(x, 0, tcell.Button1, tcell.ModNone))
		if closed == 1 {
			found = true
		}
	}
	if !found {
		t.Fatalf("OnCloseTab never fired for panel 1, which is closable")
	}
}

// TestPanelManagerHeldButtonOnCloseDoesNotReFire covers tcell's all-motion
// mouse tracking resending Buttons()==Button1 on every cursor motion while
// the button stays down: without the press latch a single physical
// click on a tab's [x] that twitches fires OnCloseTab twice, stacking
// duplicate "save this Dirty panel?" prompts for one click.
func TestPanelManagerHeldButtonOnCloseDoesNotReFire(t *testing.T) {
	pm := NewPanelManager()
	pm.AddPanel(&fakePanel{title: "Object Explorer Details", closable: false})
	pm.AddPanel(&fakePanel{title: "Query 1", closable: true})
	pm.SetBounds(0, 0, 80, 24)

	closeCount := 0
	pm.OnCloseTab = func(i int) {
		if i == 1 {
			closeCount++
		}
	}

	closeX := -1
	for x := 0; x < 60 && closeX < 0; x++ {
		pm.HandleMouse(tcell.NewEventMouse(x, 0, tcell.ButtonNone, tcell.ModNone))
		pm.HandleMouse(tcell.NewEventMouse(x, 0, tcell.Button1, tcell.ModNone))
		if closeCount == 1 {
			closeX = x
		}
	}
	if closeX < 0 {
		t.Fatal("could not locate panel 1's close button to set up the test")
	}

	// A resent Button1 at the same spot, with no release in between, must
	// not fire OnCloseTab again.
	pm.HandleMouse(tcell.NewEventMouse(closeX, 0, tcell.Button1, tcell.ModNone))
	if closeCount != 1 {
		t.Fatalf("closeCount after resent Button1 (no release) = %d, want 1 (still the same physical press)", closeCount)
	}
}

// fakePanelNoClosable is a Panel that doesn't implement Closable at all —
// used to check PanelClosable's default (see TestPanelClosableDefaultsTrueWithoutInterface).
type fakePanelNoClosable struct{ title string }

func (p fakePanelNoClosable) SetBounds(x, y, w, h int)              {}
func (p fakePanelNoClosable) Draw(s tcell.Screen)                   {}
func (p fakePanelNoClosable) HandleKey(ev *tcell.EventKey) bool     { return false }
func (p fakePanelNoClosable) HandleMouse(ev *tcell.EventMouse) bool { return false }
func (p fakePanelNoClosable) Title() string                         { return p.title }

func TestPanelClosableDefaultsTrueWithoutInterface(t *testing.T) {
	if !PanelClosable(fakePanelNoClosable{title: "x"}) {
		t.Fatalf("PanelClosable = false for a panel not implementing Closable, want true (default)")
	}
	if PanelClosable(&fakePanel{title: "x", closable: false}) {
		t.Fatalf("PanelClosable = true for Closable() == false")
	}
	if !PanelClosable(&fakePanel{title: "x", closable: true}) {
		t.Fatalf("PanelClosable = false for Closable() == true")
	}
}

// activatablePanel is a fakePanel that also implements Activatable, so
// RemovePanel tests can assert exactly which panel(s) got a SetActive call.
type activatablePanel struct {
	fakePanel
	active bool
}

func (p *activatablePanel) SetActive(v bool) { p.active = v }

func TestPanelManagerFramedChildSharesFocusAcrossSelection(t *testing.T) {
	for _, framed := range []bool{false, true} {
		pm := NewPanelManager()
		pm.SetFramed(framed)
		a := &activatablePanel{fakePanel: fakePanel{title: "A"}}
		b := &activatablePanel{fakePanel: fakePanel{title: "B"}}
		pm.AddPanel(a)
		pm.AddPanel(b)
		check := func(want Panel, active bool) {
			t.Helper()
			if pm.ActivePanel() != want || pm.ActivePanel().(*activatablePanel).active != active {
				t.Fatalf("framed=%v focused=%v: selected child has inconsistent focus", framed, pm.Focused())
			}
		}
		check(a, !framed)
		pm.Focus(true)
		check(a, true)
		pm.Focus(false)
		check(a, !framed)
		pm.SetActiveIndex(1)
		check(b, !framed)
		if a.active {
			t.Fatal("previous child remained active")
		}
		pm.RemovePanel(1)
		check(a, !framed)
		pm.Focus(true)
		check(a, true)
		pm.Focus(false)
		pm.SetFramed(!framed)
		check(a, framed)
	}
}

// TestPanelManagerRemovePanelKeepsSamePanelActiveWhenRemovingBeforeIt
// removes a panel to the left of the active one: the active panel's index
// must shift down by one so the same panel stays active, rather than
// pm.active keeping its old numeric value and pointing at whichever panel
// now occupies that slot.
func TestPanelManagerRemovePanelKeepsSamePanelActiveWhenRemovingBeforeIt(t *testing.T) {
	pm := NewPanelManager()
	a := &activatablePanel{title: "A"}
	b := &activatablePanel{title: "B"}
	c := &activatablePanel{title: "C"}
	d := &activatablePanel{title: "D"}
	pm.AddPanel(a)
	pm.AddPanel(b)
	pm.AddPanel(c)
	pm.AddPanel(d)
	pm.SetActiveIndex(2) // C
	c.active = true

	pm.RemovePanel(0) // remove A, to the left of active

	if got := pm.ActivePanel(); got != Panel(c) {
		t.Fatalf("ActivePanel() = %v, want C to remain active", got)
	}
	if pm.ActiveIndex() != 1 {
		t.Fatalf("ActiveIndex() = %d, want 1 (C shifted down after A's removal)", pm.ActiveIndex())
	}
	if d.active {
		t.Fatalf("SetActive(true) fired on D, which was never made active")
	}
}

// TestPanelManagerRemovePanelActivatesNeighborWhenActiveIsRemoved covers
// removing the active panel itself: a neighbor must become active and get
// a SetActive(true) call.
func TestPanelManagerRemovePanelActivatesNeighborWhenActiveIsRemoved(t *testing.T) {
	pm := NewPanelManager()
	a := &activatablePanel{title: "A"}
	b := &activatablePanel{title: "B"}
	c := &activatablePanel{title: "C"}
	pm.AddPanel(a)
	pm.AddPanel(b)
	pm.AddPanel(c)
	pm.SetActiveIndex(1) // B
	b.active = true

	pm.RemovePanel(1) // remove B, the active panel

	if got := pm.ActivePanel(); got != Panel(c) {
		t.Fatalf("ActivePanel() = %v, want C (index 1 after removal)", got)
	}
	if !c.active {
		t.Fatalf("SetActive(true) never fired on C after it became active")
	}
}

// TestPanelManagerRemovePanelAfterActiveDoesNotChangeActive removes a
// panel to the right of the active one, which shouldn't move the active
// index at all.
func TestPanelManagerRemovePanelAfterActiveDoesNotChangeActive(t *testing.T) {
	pm := NewPanelManager()
	a := &activatablePanel{title: "A"}
	b := &activatablePanel{title: "B"}
	c := &activatablePanel{title: "C"}
	pm.AddPanel(a)
	pm.AddPanel(b)
	pm.AddPanel(c)
	pm.SetActiveIndex(1) // B
	b.active = true

	pm.RemovePanel(2) // remove C, to the right of active

	if got := pm.ActivePanel(); got != Panel(b) {
		t.Fatalf("ActivePanel() = %v, want B to remain active", got)
	}
	if pm.ActiveIndex() != 1 {
		t.Fatalf("ActiveIndex() = %d, want 1 (unchanged)", pm.ActiveIndex())
	}
}

// openerPanel is a fakePanel whose first Button1 opens another panel and
// switches to it, as a panel's own button does (gossms's Execution Plan
// "[ Expand ]").
type openerPanel struct {
	fakePanel
	pm     *PanelManager
	opened *fakePanel
}

func (p *openerPanel) HandleMouse(ev *tcell.EventMouse) bool {
	p.fakePanel.HandleMouse(ev)
	if ev.Buttons() == tcell.Button1 && p.opened == nil {
		p.opened = &fakePanel{title: "Opened"}
		p.pm.SetActiveIndex(p.pm.AddPanel(p.opened))
	}
	return true
}

// TestPanelManagerPressThatSwitchesPanelsStaysWithItsPanel: a press that opens
// and activates another panel, then drags, must not
// hand its resends to the new panel (a press it never saw begin), and the
// release must still reach the opener so its press latch resets.
func TestPanelManagerPressThatSwitchesPanelsStaysWithItsPanel(t *testing.T) {
	pm := NewPanelManager()
	op := &openerPanel{fakePanel: fakePanel{title: "Query 1"}, pm: pm}
	pm.AddPanel(op)
	pm.SetBounds(0, 0, 80, 24)

	pm.HandleMouse(tcell.NewEventMouse(10, 5, tcell.Button1, tcell.ModNone))
	if op.opened == nil || pm.ActivePanel() != Panel(op.opened) {
		t.Fatal("setup: the press did not open and activate the new panel")
	}

	pm.HandleMouse(tcell.NewEventMouse(11, 6, tcell.Button1, tcell.ModNone))
	if len(op.opened.mouse) != 0 {
		t.Fatalf("new panel got %v mid-gesture, want nothing", op.opened.mouse)
	}

	pm.HandleMouse(tcell.NewEventMouse(11, 6, tcell.ButtonNone, tcell.ModNone))
	if want := []tcell.ButtonMask{tcell.Button1, tcell.ButtonNone}; !slices.Equal(op.mouse, want) {
		t.Fatalf("opener got %v, want %v (press, then the release)", op.mouse, want)
	}
	if want := []tcell.ButtonMask{tcell.ButtonNone}; !slices.Equal(op.opened.mouse, want) {
		t.Fatalf("new panel got %v, want %v (only the release)", op.opened.mouse, want)
	}

	// The next press is a fresh gesture on the new panel.
	pm.HandleMouse(tcell.NewEventMouse(10, 5, tcell.Button1, tcell.ModNone))
	if n := len(op.opened.mouse); n != 2 || op.opened.mouse[1] != tcell.Button1 {
		t.Fatalf("new panel got %v, want its next press delivered", op.opened.mouse)
	}
}

func TestPanelManagerRepeatedSwitchKeepsRemovedGestureOwner(t *testing.T) {
	pm := NewPanelManager()
	first, second, third := &fakePanel{title: "First"}, &fakePanel{title: "Second"}, &fakePanel{title: "Third"}
	pm.AddPanel(first)
	pm.AddPanel(second)
	pm.AddPanel(third)
	pm.SetBounds(0, 0, 80, 24)
	pm.HandleMouse(tcell.NewEventMouse(5, 5, tcell.Button1, 0))
	pm.SetActiveIndex(1)
	pm.RemovePanel(0)
	pm.SetActiveIndex(1)
	pm.HandleMouse(tcell.NewEventMouse(6, 6, tcell.Button1, 0))
	if len(first.mouse) != 1 || len(second.mouse) != 0 || len(third.mouse) != 0 {
		t.Fatal("switch/removal transferred a held press or released its owner early")
	}
	// Document panels retain their existing wheel policy, unlike cancelled pages.
	pm.HandleMouse(tcell.NewEventMouse(6, 6, tcell.WheelDown, 0))
	pm.HandleMouse(tcell.NewEventMouse(6, 6, tcell.ButtonNone, 0))
	if !slices.Equal(first.mouse, []tcell.ButtonMask{tcell.Button1, tcell.ButtonNone}) ||
		len(second.mouse) != 0 || !slices.Equal(third.mouse, []tcell.ButtonMask{tcell.WheelDown, tcell.ButtonNone}) {
		t.Fatal("physical release lost its original owner or changed document wheel routing")
	}
	pm.HandleMouse(tcell.NewEventMouse(5, 5, tcell.Button1, 0))
	if len(third.mouse) != 3 || third.mouse[2] != tcell.Button1 {
		t.Fatal("release failed to restore fresh input on the active document")
	}
}

func TestPanelManagerRightPressKeepsReleaseAcrossPanelSwitch(t *testing.T) {
	for _, remove := range []bool{false, true} {
		pm := NewPanelManager()
		first, second := &fakePanel{title: "First"}, &fakePanel{title: "Second"}
		pm.AddPanel(first)
		pm.AddPanel(second)
		pm.SetBounds(0, 0, 80, 24)
		pm.HandleMouse(tcell.NewEventMouse(5, 5, tcell.Button2, 0))
		pm.SetActiveIndex(1)
		if remove {
			pm.RemovePanel(0)
		}
		pm.HandleMouse(tcell.NewEventMouse(5, 5, tcell.Button2, 0))
		if len(first.mouse) != 1 || len(second.mouse) != 0 {
			t.Fatal("held right press transferred to the replacement panel")
		}
		pm.HandleMouse(tcell.NewEventMouse(5, 5, tcell.ButtonNone, 0))
		if !slices.Equal(first.mouse, []tcell.ButtonMask{tcell.Button2, tcell.ButtonNone}) ||
			!slices.Equal(second.mouse, []tcell.ButtonMask{tcell.ButtonNone}) {
			t.Fatal("right-button release did not reach its hidden original owner")
		}
		pm.HandleMouse(tcell.NewEventMouse(5, 5, tcell.Button2, 0))
		if len(second.mouse) != 2 || second.mouse[1] != tcell.Button2 {
			t.Fatal("physical release did not restore fresh right input")
		}
	}
}

// tabLabelX finds an x on row 0 whose click switches to panel i, by sweeping
// with release/press pairs on a throwaway manager laid out like pm.
func tabLabelX(t *testing.T, mk func() *PanelManager, i int) int {
	t.Helper()
	for x := 0; x < 60; x++ {
		pm := mk()
		pm.HandleMouse(tcell.NewEventMouse(x, 0, tcell.Button1, tcell.ModNone))
		if pm.ActiveIndex() == i {
			return x
		}
	}
	t.Fatalf("no x on the tab row switches to panel %d", i)
	return -1
}

// TestPanelManagerDragFromContentOntoTabRowIsNotAClick: a press that began in
// the active panel, dragged up over the tab row, is the panel's drag. It must
// not switch tabs, close one, or toggle the drop-down; the panel keeps getting it.
func TestPanelManagerDragFromContentOntoTabRowIsNotAClick(t *testing.T) {
	a := &fakePanel{title: "a", closable: true}
	mk := func() *PanelManager {
		pm := NewPanelManager()
		pm.AddPanel(&fakePanel{title: "a", closable: true})
		pm.AddPanel(&fakePanel{title: "b", closable: true})
		pm.SetBounds(0, 0, 80, 24)
		return pm
	}
	bx := tabLabelX(t, mk, 1)

	pm := NewPanelManager()
	pm.AddPanel(a)
	pm.AddPanel(&fakePanel{title: "b", closable: true})
	pm.SetBounds(0, 0, 80, 24)
	closed := -1
	pm.OnCloseTab = func(i int) { closed = i }

	b1 := func(x, y int) { pm.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, tcell.ModNone)) }
	b1(10, 5)
	b1(bx, 0)   // over tab b
	b1(2, 0)    // over tab a, possibly its [x]
	b1(80-2, 0) // over the combo arrow
	if pm.ActiveIndex() != 0 || closed != -1 || pm.comboOpen {
		t.Fatalf("drag read as chrome click: active=%d closed=%d comboOpen=%v", pm.ActiveIndex(), closed, pm.comboOpen)
	}
	if len(a.mouse) != 4 {
		t.Fatalf("panel got %d events, want all 4", len(a.mouse))
	}

	// Release, then a fresh press on b switches: the latch recovers.
	pm.HandleMouse(tcell.NewEventMouse(bx, 0, tcell.ButtonNone, tcell.ModNone))
	b1(bx, 0)
	if pm.ActiveIndex() != 1 {
		t.Fatalf("fresh press on tab b after release: active=%d, want 1", pm.ActiveIndex())
	}
}

// tabStripFixture is 12 closable "Query N" panels in an 80-column manager.
func tabStripFixture() *PanelManager {
	pm := NewPanelManager()
	for i := 1; i <= 12; i++ {
		pm.AddPanel(&fakePanel{title: "Query " + string(rune('A'+i-1)), closable: true})
	}
	pm.SetBounds(0, 0, 80, 24)
	return pm
}

// TestPanelManagerActiveTabStaysInStrip: the strip follows the active tab, so
// the active panel always has a segment, a click on it keeps it active, and
// moving back to 0 scrolls back.
func TestPanelManagerActiveTabStaysInStrip(t *testing.T) {
	pm := tabStripFixture()
	if _, segs := pm.tabStrip(); len(segs) >= pm.Count() {
		t.Fatalf("fixture too narrow to overflow: %d of %d tabs fit", len(segs), pm.Count())
	}
	for _, want := range []int{9, 11, 5, 0, 10} {
		pm.SetActiveIndex(want)
		first, segs := pm.tabStrip()
		if want < first || want >= first+len(segs) {
			t.Fatalf("active %d outside strip [%d,%d)", want, first, first+len(segs))
		}
		seg := segs[want-first][0]
		pm.HandleMouse(tcell.NewEventMouse(seg.X, 0, tcell.ButtonNone, tcell.ModNone))
		pm.HandleMouse(tcell.NewEventMouse(seg.X, 0, tcell.Button1, tcell.ModNone))
		pm.HandleMouse(tcell.NewEventMouse(seg.X, 0, tcell.ButtonNone, tcell.ModNone))
		if pm.ActiveIndex() != want {
			t.Fatalf("click on active tab %d switched to %d", want, pm.ActiveIndex())
		}
	}
	pm.SetActiveIndex(0)
	if first, _ := pm.tabStrip(); first != 0 {
		t.Fatalf("after returning to 0 the strip starts at %d", first)
	}
}

// TestPanelManagerScrolledStripClosesRightTab: hit-testing indexes from the
// strip's first panel, not from 0.
func TestPanelManagerScrolledStripClosesRightTab(t *testing.T) {
	pm := tabStripFixture()
	pm.SetActiveIndex(9)
	first, segs := pm.tabStrip()
	if first == 0 {
		t.Fatal("strip did not scroll")
	}
	closed := -1
	pm.OnCloseTab = func(i int) { closed = i }
	cs := segs[9-first][1]
	pm.HandleMouse(tcell.NewEventMouse(cs.X, 0, tcell.Button1, tcell.ModNone))
	if closed != 9 {
		t.Fatalf("[x] of panel 9 closed %d", closed)
	}
}

// TestPanelManagerStripFollowsRemoveAndResize: removing the active last tab
// and narrowing the bar both keep the active tab drawn.
func TestPanelManagerStripFollowsRemoveAndResize(t *testing.T) {
	pm := tabStripFixture()
	pm.SetActiveIndex(11)
	pm.RemovePanel(11)
	first, segs := pm.tabStrip()
	if a := pm.ActiveIndex(); a != 10 || a < first || a >= first+len(segs) {
		t.Fatalf("after remove: active %d, strip [%d,%d)", a, first, first+len(segs))
	}
	pm.SetBounds(0, 0, 40, 24)
	first, segs = pm.tabStrip()
	if a := pm.ActiveIndex(); a < first || a >= first+len(segs) {
		t.Fatalf("after narrowing: active %d, strip [%d,%d)", a, first, first+len(segs))
	}
	pm.SetBounds(0, 0, 400, 24)
	if first, segs = pm.tabStrip(); first != 0 || len(segs) != pm.Count() {
		t.Fatalf("after widening: strip [%d,%d) of %d", first, first+len(segs), pm.Count())
	}
}

// Tab titles are drawn whole while every tab fits; when they stop fitting the
// longest are shortened, no further than they must be, before any tab scrolls
// out of sight; and only below tabTitleMin does the strip scroll.
func TestPanelManagerShortensLongTitlesBeforeHidingTabs(t *testing.T) {
	const long = "Object Explorer Details" // 23 columns
	pm := NewPanelManager()
	pm.SetFramed(true)
	pm.AddPanel(&fakePanel{title: long})
	for i := range 3 {
		pm.AddPanel(&fakePanel{title: fmt.Sprintf("Query %d", i+1), closable: true})
	}
	pm.SetActiveIndex(3)
	labels := func(w int) (hidden int, first string) {
		pm.SetBounds(0, 0, w, 6)
		s := tuikittest.NewScreen(w, 6)
		pm.Draw(s)
		_, segs := pm.tabStrip()
		return len(pm.panels) - len(segs), tabLabelText(pm.panels[0], pm.tabLimit)
	}
	full := 0 // the narrowest width that shows every title whole
	for w := 40; full == 0; w++ {
		if missing, got := labels(w); missing == 0 && got == long {
			full = w
		}
	}
	if missing, got := labels(full - 2); missing != 0 || got == long || core.DisplayWidth(got) <= tabTitleMin {
		t.Fatalf("two columns short: %d hidden, first title %q, want it cut but past %d", missing, got, tabTitleMin)
	}
	if missing, got := labels(full - 10); missing == 0 || got != core.Truncate(long, tabTitleMin) {
		t.Fatalf("far too narrow: %d hidden, first title %q", missing, got)
	}
}

// Classic fills the whole framed tab row with the tab well, as SSMS's document
// well runs the full width; Default keeps its frame line past the last tab.
func TestPanelManagerTabWellFillsTheRowInClassic(t *testing.T) {
	saved := *theme.Active()
	t.Cleanup(func() { theme.SetPalette(saved) })
	for _, p := range []theme.Palette{theme.Classic, theme.Default} {
		theme.SetPalette(p)
		pm := NewPanelManager()
		pm.SetFramed(true)
		pm.AddPanel(&framePanel{fakePanel: fakePanel{title: "Q1"}})
		pm.SetBounds(0, 0, 40, 6)
		s := tuikittest.NewScreen(40, 6)
		pm.Draw(s)
		r, st := s.RuneAt(20, 0), s.StyleAt(20, 0)
		if p.TabWellFillsRow {
			if r != ' ' || st.GetBackground() != p.TabWellBg {
				t.Errorf("Classic: tab row past the tabs = %q on %v, want the well", r, st.GetBackground())
			}
			if s.RuneAt(39, 0) != '┐' && s.RuneAt(39, 0) != '╗' {
				t.Errorf("Classic: corner = %q, want it kept", s.RuneAt(39, 0))
			}
		} else if r == ' ' {
			t.Error("Default: tab row past the tabs lost its frame line")
		}
	}
}
