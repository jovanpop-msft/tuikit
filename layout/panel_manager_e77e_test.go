package layout

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/tuikittest"
)

func TestComboGrowWhileOpenKeepsClicksInRange(t *testing.T) {
	pm, _ := openCombo(t, 10, 80, 4)
	pm.HandleKey(tcell.NewEventKey(tcell.KeyEnd, "", tcell.ModNone))
	pm.SetBounds(0, 0, 80, 20)
	listX, _, listH := pm.comboGeom()
	if pm.comboScroll > pm.comboScrollMax(listH) {
		t.Errorf("comboScroll = %d after growing, past the maximum %d", pm.comboScroll, pm.comboScrollMax(listH))
	}
	pm.HandleMouse(tcell.NewEventMouse(listX+1, 1+5, tcell.ButtonNone, tcell.ModNone))
	pm.HandleMouse(tcell.NewEventMouse(listX+1, 1+5, tcell.Button1, tcell.ModNone))
	if pm.active != 5 {
		t.Fatalf("active = %d after clicking list row 5, want 5", pm.active)
	}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Draw panicked: %v", r)
		}
	}()
	pm.Draw(tuikittest.NewScreen(80, 20))
}

func TestComboClickPastStaleScrollIsIgnored(t *testing.T) {
	pm, _ := openCombo(t, 10, 80, 20)
	listX, _, _ := pm.comboGeom()
	pm.comboScroll = 7 // stale offset, as left by a resize the list did not follow
	pm.HandleMouse(tcell.NewEventMouse(listX+1, 1+5, tcell.ButtonNone, tcell.ModNone))
	pm.HandleMouse(tcell.NewEventMouse(listX+1, 1+5, tcell.Button1, tcell.ModNone))
	if pm.active < 0 || pm.active >= len(pm.panels) {
		t.Fatalf("active = %d after clicking past the list, out of range", pm.active)
	}
}
