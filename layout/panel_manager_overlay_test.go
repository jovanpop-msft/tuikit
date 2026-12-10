package layout

import (
	"fmt"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/controls"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

type layeredTestPanel struct {
	framePanel
	contentDraws, overlayDraws int
}

func (p *layeredTestPanel) Draw(s tcell.Screen) {
	p.draws++
	p.DrawContent(s)
	p.DrawOverlay(s)
}

func (p *layeredTestPanel) DrawContent(s tcell.Screen) {
	p.contentDraws++
	core.FillRect(s, p.rect, '.', theme.StylePanel())
	core.DrawHLine(s, p.rect.X, p.rect.Y+2, p.rect.W, theme.StyleBorder())
}

func (p *layeredTestPanel) DrawOverlay(s tcell.Screen) {
	p.overlayDraws++
	if p.popup {
		core.DimBehindPopup(s, theme.Active().DialogOverlay)
		core.DrawBox(s, core.Rect{X: p.rect.X - 1, Y: p.rect.Y + 1, W: 12, H: 5}, theme.StyleDialog())
	}
}

func TestPanelManagerJoinsBeforeLayeredPopup(t *testing.T) {
	pm := NewPanelManager()
	pm.SetFramed(true)
	p := &layeredTestPanel{framePanel: framePanel{fakePanel: fakePanel{title: "A"}, popup: true}}
	pm.AddPanel(p)
	pm.SetBounds(3, 2, 40, 12)
	s := tuikittest.NewScreen(50, 20)
	pm.Draw(s)
	x, y := p.rect.X-1, p.rect.Y+1
	if s.RuneAt(x, y+1) != '│' || s.RuneAt(x, y) != '┌' || s.StyleAt(x, y) != theme.StyleDialog() ||
		s.RuneAt(x, y+4) != '└' || s.StyleAt(x, y+4) != theme.StyleDialog() {
		t.Fatal("late frame joining rewrote the popup's corners or style")
	}
	if p.draws != 0 || p.contentDraws != 1 || p.overlayDraws != 1 {
		t.Fatalf("draw calls: legacy=%d content=%d overlay=%d, want 0/1/1", p.draws, p.contentDraws, p.overlayDraws)
	}
}

func TestPanelManagerLayeredPhasesMatchDrawAndKeepComboOnTop(t *testing.T) {
	for _, framed := range []bool{false, true} {
		for _, size := range [][2]int{{40, 12}, {2, 12}, {40, 2}, {1, 12}, {40, 1}, {0, 0}} {
			t.Run(fmt.Sprintf("framed=%t/%dx%d", framed, size[0], size[1]), func(t *testing.T) {
				pm := NewPanelManager()
				pm.SetFramed(framed)
				p := &layeredTestPanel{framePanel: framePanel{fakePanel: fakePanel{title: "A"}, popup: true}}
				pm.AddPanel(p)
				pm.SetBounds(3, 2, size[0], size[1])
				combined := tuikittest.NewScreen(50, 20)
				pm.Draw(combined)
				p.draws, p.contentDraws, p.overlayDraws = 0, 0, 0
				phased := tuikittest.NewScreen(50, 20)
				pm.DrawContent(phased)
				if p.draws != 0 || p.overlayDraws != 0 {
					t.Fatal("content phase drew the popup or called legacy Draw")
				}
				pm.DrawOverlay(phased)
				if p.overlayDraws != 1 || p.contentDraws > 1 {
					t.Fatal("overlay phase redrew content or repeated the overlay")
				}
				for y := range 20 {
					for x := range 50 {
						if combined.RuneAt(x, y) != phased.RuneAt(x, y) || combined.StyleAt(x, y) != phased.StyleAt(x, y) {
							t.Fatalf("Draw and explicit phases differ at (%d,%d)", x, y)
						}
					}
				}
				if size != [2]int{40, 12} {
					return
				}
				pm.setComboOpen(true)
				pm.DrawContent(phased)
				pm.DrawOverlay(phased)
				x, _, _ := pm.comboGeom()
				if phased.Text(x+1, pm.contentY(), 1) != "A" {
					t.Fatal("panel popup painted above the tab combo")
				}
				p.popup = false
				pm.setComboOpen(false)
				pm.Draw(phased)
				if framed && phased.RuneAt(pm.rect.X, p.rect.Y+2) != '├' {
					t.Fatal("closing the popup did not restore the shared frame join")
				}
			})
		}
	}
}

func TestPanelManagerPhasesKeepLegacyPanelDraw(t *testing.T) {
	pm := NewPanelManager()
	p := &framePanel{fakePanel: fakePanel{title: "Legacy"}, popup: true}
	pm.AddPanel(p)
	pm.SetBounds(3, 2, 40, 12)
	s := tuikittest.NewScreen(50, 20)
	pm.DrawContent(s)
	pm.DrawOverlay(s)
	if p.draws != 1 || s.Text(p.rect.X-1, p.rect.Y+1, 5) != "popup" {
		t.Fatal("opt-in phases changed a legacy panel's Draw contract")
	}
}

func TestFramedEmptyContentKeepsChildOverlayVisible(t *testing.T) {
	for _, bounds := range []core.Rect{
		{X: 3, Y: 2, W: 40, H: 2},
		{X: 3, Y: 2, W: 2, H: 12},
		{X: 3, Y: 2, W: 1, H: 12},
		{X: 3, Y: 2, W: 40, H: 1},
		{X: 3, Y: 2, W: 0, H: 12},
		{X: 3, Y: 2, W: 40, H: 0},
		{X: 3, Y: 2, W: -1, H: 12},
		{X: 3, Y: 2, W: 40, H: -1},
	} {
		pm := NewPanelManager()
		pm.SetFramed(true)
		p := &framePanel{fakePanel: fakePanel{title: "A"}, popup: true}
		pm.AddPanel(p)
		pm.SetBounds(bounds.X, bounds.Y, bounds.W, bounds.H)
		s := tuikittest.NewScreen(50, 20)
		pm.Draw(s)
		if !pm.OverlayActive() || s.Text(p.rect.X-1, p.rect.Y+1, 5) != "popup" {
			t.Fatalf("empty content %v hid an active child overlay", p.rect)
		}
		pm.HandleMouse(tuikittest.Mouse(0, 0, tcell.Button2))
		if pm.OverlayActive() {
			t.Fatal("visible child overlay did not receive its outside dismiss press")
		}
		pm.Draw(tuikittest.NewScreen(50, 20))
		if p.draws != 1 {
			t.Fatal("empty child kept drawing after its overlay was dismissed")
		}
	}
}

type retainedViewerPanel struct {
	fakePanel
	viewer controls.ValueViewer
}

func (p *retainedViewerPanel) Draw(s tcell.Screen) { p.viewer.DrawOverlay(s) }
func (p *retainedViewerPanel) OverlayActive() bool { return p.viewer.OverlayActive() }
func (p *retainedViewerPanel) HandleMouse(ev *tcell.EventMouse) bool {
	p.mouse = append(p.mouse, ev.Buttons())
	return p.viewer.HandleMouse(ev)
}

func TestTabComboTakesInputAboveRetainedViewer(t *testing.T) {
	for _, framed := range []bool{false, true} {
		for _, action := range []string{"row", "arrow", "wheel", "outside", "no dropdown"} {
			t.Run(fmt.Sprintf("framed=%v/%s", framed, action), func(t *testing.T) {
				pm := NewPanelManager()
				pm.SetFramed(framed)
				p := &retainedViewerPanel{fakePanel: fakePanel{title: "Details"}}
				p.viewer.Show("Value", "retained value")
				pm.AddPanel(p)
				pm.AddPanel(&fakePanel{title: "Query"})
				for i := 2; i < 20; i++ {
					pm.AddPanel(&fakePanel{title: fmt.Sprintf("Tab %02d", i)})
				}
				pm.SetBounds(3, 2, 60, 12)
				pm.SetActiveIndex(1)
				arrow := pm.arrowRect()
				pm.HandleMouse(tuikittest.Press(arrow.X, arrow.Y))
				pm.HandleMouse(tuikittest.Release(arrow.X, arrow.Y))
				pm.HandleKey(tcell.NewEventKey(tcell.KeyHome, "", 0))
				if !pm.comboOpen || pm.ActivePanel() != p {
					t.Fatal("keyboard preview did not restore the popup beneath the combo")
				}
				s := tuikittest.NewScreen(80, 25)
				pm.Draw(s)
				x, _, _ := pm.comboGeom()
				if s.Text(x+1, pm.contentY()+1, 5) != "Query" {
					t.Fatal("the target dropdown entry is not visibly on top")
				}
				p.mouse = nil
				switch action {
				case "row":
					pm.HandleMouse(tuikittest.Press(x+1, pm.contentY()+1))
					pm.HandleMouse(tuikittest.Release(x+1, pm.contentY()+1))
					if pm.ActiveIndex() != 1 || pm.comboOpen {
						t.Error("visible dropdown entry did not select Query and close")
					}
				case "arrow":
					pm.HandleMouse(tuikittest.Press(arrow.X, arrow.Y))
					pm.HandleMouse(tuikittest.Release(arrow.X, arrow.Y))
					if pm.comboOpen {
						t.Error("topmost dropdown arrow did not close its list")
					}
				case "wheel":
					pm.HandleMouse(tuikittest.Mouse(x+1, pm.contentY()+2, tcell.WheelDown))
					if !pm.comboOpen || pm.comboScroll == 0 {
						t.Error("wheel did not scroll the visible dropdown")
					}
				case "outside":
					pm.HandleMouse(tuikittest.Press(pm.rect.X-1, pm.contentY()+1))
					pm.HandleMouse(tuikittest.Release(pm.rect.X-1, pm.contentY()+1))
					if pm.comboOpen || len(p.mouse) == 0 || p.mouse[0] != tcell.Button1 {
						t.Error("outside press did not dismiss the combo before reaching its lower viewer")
					}
				case "no dropdown":
					pm.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
					pm.HandleMouse(tuikittest.Press(arrow.X, arrow.Y))
					pm.HandleMouse(tuikittest.Release(arrow.X, arrow.Y))
					if pm.comboOpen || len(p.mouse) == 0 {
						t.Fatal("closed dropdown bypassed the modal viewer's outside-click rule")
					}
				}
				if !p.viewer.OverlayActive() {
					t.Error("dropdown input dismissed the retained viewer")
				}
				if action != "no dropdown" && action != "outside" {
					for _, button := range p.mouse {
						if button != tcell.ButtonNone {
							t.Errorf("underlying viewer received topmost dropdown input: %v", button)
						}
					}
				}
			})
		}
	}
}

// overlayPanel is a fakePanel with an overlay that any press dismisses and
// falls through (core.MouseHandler), as a DataGrid's cell menu does.
type overlayPanel struct {
	fakePanel
	open bool
}

func (p *overlayPanel) OverlayActive() bool { return p.open }
func (p *overlayPanel) HandleMouse(ev *tcell.EventMouse) bool {
	p.mouse = append(p.mouse, ev.Buttons())
	if p.open && ev.Buttons()&(tcell.Button1|tcell.Button2) != 0 {
		p.open = false
	}
	return false
}

// The active panel's overlay must see a press that lands outside the
// PanelManager — over Object Explorer, beside it — or it stays open next to
// whatever that press opened there. Routing by position never delivered it.
func TestAPressOutsideReachesTheActivePanelsOverlay(t *testing.T) {
	pm := NewPanelManager()
	p := &overlayPanel{fakePanel: fakePanel{title: "Details"}, open: true}
	pm.AddPanel(p)
	pm.SetBounds(30, 1, 50, 20)

	if !pm.OverlayActive() {
		t.Fatal("OverlayActive = false with the panel's overlay open")
	}
	pm.HandleMouse(tcell.NewEventMouse(5, 10, tcell.Button2, tcell.ModNone))
	if len(p.mouse) != 1 {
		t.Fatalf("panel got %d events for a right-click left of the PanelManager, want 1", len(p.mouse))
	}
	if p.open || pm.OverlayActive() {
		t.Error("the overlay is still open after a press outside")
	}

	// Closed, the panel is back to positional routing: nothing outside.
	pm.HandleMouse(tcell.NewEventMouse(5, 10, tcell.Button2, tcell.ModNone))
	if len(p.mouse) != 1 {
		t.Errorf("panel got a press outside the PanelManager with no overlay open (%d events)", len(p.mouse))
	}
}

// The tab drop-down is an overlay too: a press outside the PanelManager's
// columns closes it, as one outside its list inside them always did.
func TestAPressOutsideClosesTheTabDropDown(t *testing.T) {
	pm, _ := openCombo(t, 3, 50, 12)
	pm.SetBounds(30, 1, 50, 12)
	if !pm.OverlayActive() {
		t.Fatal("OverlayActive = false with the drop-down open")
	}
	pm.HandleMouse(tcell.NewEventMouse(0, 5, tcell.ButtonNone, tcell.ModNone))
	if pm.HandleMouse(tcell.NewEventMouse(5, 5, tcell.Button1, tcell.ModNone)) {
		t.Error("a press outside was claimed; it must fall through to what it hit")
	}
	if pm.comboOpen || pm.OverlayActive() {
		t.Error("the drop-down is still open after a press outside")
	}
}
