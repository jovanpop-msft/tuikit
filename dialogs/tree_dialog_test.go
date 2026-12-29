package dialogs

import (
	"strconv"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/controls"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/tuikittest"
)

// newTestTreeDialog shows a TreeDialog over JSON value's tree on an 80x30
// screen, recording OnButton calls in *pressed.
func newTestTreeDialog(t *testing.T, value string, pressed *[]int) *TreeDialog {
	t.Helper()
	d := NewTreeDialog(TreeDialogSpec{
		Title:    "j",
		Buttons:  []string{"Open", "Close"},
		OnButton: func(b int) bool { *pressed = append(*pressed, b); return true },
	}, controls.NewTreeView())
	d.SetScreen(tuikittest.NewScreen(80, 30))
	root, err := controls.JSONValue([]byte(value))
	if err != nil {
		t.Fatal(err)
	}
	controls.ShowValueTree(d.Tree().(*controls.TreeView), root)
	d.Show()
	return d
}

func mouse(d interface{ HandleMouse(*tcell.EventMouse) bool }, x, y int, b tcell.ButtonMask) {
	d.HandleMouse(tcell.NewEventMouse(x, y, b, tcell.ModNone))
}

func jsonArray(n int) string {
	parts := make([]string, n)
	for i := range parts {
		parts[i] = strconv.Itoa(i)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func TestTreeDialogKeysStayInTree(t *testing.T) {
	var pressed []int
	d := newTestTreeDialog(t, `{"a":1}`, &pressed)
	for _, k := range []tcell.Key{tcell.KeyDown, tcell.KeyDown, tcell.KeyEnter} {
		d.HandleKey(key(k))
	}
	if d.onButtons || len(pressed) != 0 || !d.Visible() {
		t.Fatalf("a key on the last leaf left the tree: onButtons=%v pressed=%v", d.onButtons, pressed)
	}
	d.HandleKey(key(tcell.KeyTab))
	if !d.onButtons || d.Tree().Focused() {
		t.Fatal("Tab did not move to the buttons")
	}
	d.HandleKey(key(tcell.KeyTab))
	if d.onButtons {
		t.Fatal("Tab on the buttons did not return to the tree")
	}
	d.HandleKey(key(tcell.KeyTab))
	d.HandleKey(key(tcell.KeyEnter))
	if len(pressed) != 1 || pressed[0] != 0 || d.Visible() {
		t.Fatalf("Enter on Open: pressed=%v visible=%v", pressed, d.Visible())
	}
	d.Show()
	d.HandleKey(key(tcell.KeyEscape))
	if d.Visible() {
		t.Fatal("Escape in the tree did not close")
	}
}

func TestTreeDialogLastButtonClosesWithoutOnButton(t *testing.T) {
	var pressed []int
	d := newTestTreeDialog(t, `{"a":1}`, &pressed)
	r := d.Rect()
	x := d.ButtonRowStartX(d.spec.Buttons) + core.DisplayWidth("[ Open ]") + 3
	mouse(d, x, d.ButtonRowY(), tcell.Button1)
	if d.Visible() || len(pressed) != 0 {
		t.Fatalf("Close: visible=%v pressed=%v (rect %v)", d.Visible(), pressed, r)
	}
}

func TestTreeDialogFitsGrowsAndScrolls(t *testing.T) {
	var pressed []int
	d := newTestTreeDialog(t, `{"a":`+jsonArray(5)+`,"b":`+jsonArray(100)+`}`, &pressed)
	if r := d.Rect(); r.W != treeDialogMinW || r.H != treeDialogMinH {
		t.Fatalf("small tree: rect %v, want the minimum", r)
	}
	d.HandleKey(key(tcell.KeyDown))
	d.HandleKey(key(tcell.KeyRight)) // a: 5 elements
	grown := d.Rect().H
	if grown != 3+5+2+5 {
		t.Fatalf("after expanding a: H=%d", grown)
	}
	d.HandleKey(key(tcell.KeyLeft))
	if d.Rect().H != grown {
		t.Fatal("collapsing shrank the dialog")
	}
	d.HandleKey(key(tcell.KeyDown))
	d.HandleKey(key(tcell.KeyRight)) // b: 100 elements
	if d.Rect().H != 27 {
		t.Fatalf("H=%d, want 90%% of 30", d.Rect().H)
	}
	tr := d.Tree().Bounds()
	before, _ := d.Tree().(*controls.TreeView).NodeIDAt(tr.X+3, tr.Y+1)
	mouse(d, tr.X+3, tr.Y+3, tcell.WheelDown)
	if after, _ := d.Tree().(*controls.TreeView).NodeIDAt(tr.X+3, tr.Y+1); after == before {
		t.Fatal("the wheel did not reach the tree")
	}
	// A thumb drag carried below the box keeps scrolling the tree.
	mouse(d, tr.Right()-1, tr.Y+2, tcell.Button1)
	mouse(d, tr.Right()-1, 29, tcell.Button1)
	mouse(d, tr.Right()-1, 29, tcell.ButtonNone)
	scr := d.Screen().(*tuikittest.Screen)
	d.Draw(scr)
	if !strings.Contains(scr.Snapshot(), "[99]: 99") {
		t.Fatalf("the drag below the box did not reach the end\n%s", scr.Snapshot())
	}
}

func TestTreeDialogCopiesFromTheTree(t *testing.T) {
	var pressed []int
	d := newTestTreeDialog(t, `{"a":[1,2]}`, &pressed)
	d.HandleKey(key(tcell.KeyDown))
	if text, ok := core.ClipboardCopyText(d.FocusedClipboardTarget()); !ok || text != "[1,2]" {
		t.Fatalf("copy = %q, %v", text, ok)
	}
	d.HandleKey(key(tcell.KeyTab))
	if d.FocusedClipboardTarget() != nil {
		t.Fatal("the button row has a clipboard target")
	}
	tr := d.Tree().Bounds()
	if !d.FocusClipboardTargetAt(tr.X+2, tr.Y+1) || d.onButtons {
		t.Fatal("a right-click on the tree did not focus it")
	}
	if text, _ := core.ClipboardCopyText(d.FocusedClipboardTarget()); text != `{"a":[1,2]}` {
		t.Fatalf("right-click Copy takes %q, not the row clicked", text)
	}
}

func TestModalUserResize(t *testing.T) {
	var pressed []int
	d := newTestTreeDialog(t, `{"a":1}`, &pressed)
	r := d.Rect()
	gx, gy := r.Right()-1, r.Bottom()-1
	mouse(d, gx-3, gy, tcell.Button1) // not on the grip
	mouse(d, gx+5, gy+5, tcell.Button1)
	mouse(d, gx+5, gy+5, tcell.ButtonNone)
	if d.Rect() != r {
		t.Fatal("a drag that missed the grip resized")
	}
	mouse(d, gx, gy, tcell.Button1)
	mouse(d, gx+8, gy+4, tcell.Button1) // outside the box
	mouse(d, gx+8, gy+4, tcell.ButtonNone)
	got := d.Rect()
	if got.X != r.X || got.Y != r.Y || got.Right()-1 != gx+8 || got.Bottom()-1 != gy+4 {
		t.Fatalf("grip drag: %v, want top-left kept and the corner at the pointer", got)
	}
	d.HandleKey(key(tcell.KeyRight)) // FitSize ignored
	if d.Rect() != got {
		t.Fatal("auto-fit overrode the user's size")
	}
	mouse(d, got.Right()-1, got.Bottom()-1, tcell.Button1)
	mouse(d, 0, 0, tcell.Button1)
	mouse(d, 0, 0, tcell.ButtonNone)
	if w, h := d.Rect().W, d.Rect().H; w != treeDialogMinW || h != treeDialogMinH {
		t.Fatalf("shrunk to %dx%d, want the minimum", w, h)
	}
	// Enlarged again, so a re-show that kept the user size would differ from r.
	mouse(d, d.Rect().Right()-1, d.Rect().Bottom()-1, tcell.Button1)
	mouse(d, gx+8, gy+4, tcell.Button1)
	mouse(d, gx+8, gy+4, tcell.ButtonNone)
	user := d.Rect()
	// A smaller screen keeps the box on it; growing back restores the user size.
	d.SetScreen(tuikittest.NewScreen(40, 10))
	d.Relayout()
	if got := d.Rect(); got.X < 0 || got.Y < 0 || got.Right() > 40 || got.Bottom() > 10 {
		t.Fatalf("on a 40x10 screen: %v", got)
	}
	d.SetScreen(tuikittest.NewScreen(80, 30))
	d.Relayout()
	if got := d.Rect(); got.W != user.W || got.H != user.H {
		t.Fatalf("screen grown back: %v, want the user's %dx%d", got, user.W, user.H)
	}
	d.Hide()
	d.Show()
	if d.Rect() != r {
		t.Fatalf("Show kept the user size: %v, want %v", d.Rect(), r)
	}
}

func TestModalWithoutUserResizeIgnoresCorner(t *testing.T) {
	d := NewListDialog(ListDialogSpec{Title: "x", W: 40, H: 10, Buttons: []string{"Close"},
		Count: func() int { return 0 }, Item: func(int) string { return "" }})
	d.SetScreen(tuikittest.NewScreen(80, 30))
	d.Show()
	r := d.Rect()
	if d.ResizeDrag(tcell.NewEventMouse(r.Right()-1, r.Bottom()-1, tcell.Button1, tcell.ModNone)) {
		t.Fatal("a dialog without EnableUserResize took a grip press")
	}
	d.FitSize(60, 20)
	if d.Rect().W != 60 {
		t.Fatal("FitSize is not SetSize without a user resize")
	}
}

// A reshown dialog starts over: fitted to the new tree, the tree focused, the
// first button current. Width is capped at 90% and never shrinks while shown;
// Relayout re-fits; a click moves focus to the tree and a mouse expand grows
// the dialog as a key expand does.
func TestTreeDialogReshowRefitAndMouse(t *testing.T) {
	var pressed []int
	wide := `{"a":"` + strings.Repeat("w", 200) + `","b":` + jsonArray(5) + `}`
	d := newTestTreeDialog(t, `{"x":`+jsonArray(100)+`}`, &pressed)
	d.HandleKey(key(tcell.KeyDown))
	d.HandleKey(key(tcell.KeyRight))
	d.HandleKey(key(tcell.KeyTab))
	d.HandleKey(key(tcell.KeyRight)) // the second button
	d.Hide()
	controls.ShowValueTree(d.Tree().(*controls.TreeView), mustJSON(t, wide))
	d.Show()
	if r := d.Rect(); r.W != 72 || r.H != treeDialogMinH || d.onButtons || !d.Tree().Focused() || d.btnFocus != 0 {
		t.Fatalf("reshow: rect %v, onButtons %v, btnFocus %d; want 72 wide (90%% of 80), minimum height, the tree focused", r, d.onButtons, d.btnFocus)
	}
	w := d.Rect().W
	d.HandleKey(key(tcell.KeyLeft)) // the root: the wide row goes
	if d.Rect().W != w {
		t.Fatal("collapsing shrank the width")
	}
	d.HandleKey(key(tcell.KeyRight))
	d.SetScreen(tuikittest.NewScreen(60, 30))
	d.Relayout()
	if d.Rect().W != 54 {
		t.Fatalf("Relayout on a 60-wide screen: W=%d, want 54", d.Rect().W)
	}
	d.HandleKey(key(tcell.KeyTab))
	scr := d.Screen().(*tuikittest.Screen)
	d.Draw(scr)
	x, y, ok := scr.Find("[+]")
	if !ok {
		t.Fatalf("no collapsed node\n%s", scr.Snapshot())
	}
	h := d.Rect().H
	mouse(d, x+1, y, tcell.Button1)
	mouse(d, x+1, y, tcell.ButtonNone)
	if d.onButtons || !d.Tree().Focused() {
		t.Fatal("a click on the tree left focus on the buttons")
	}
	if d.Rect().H <= h {
		t.Fatalf("a mouse expand did not grow the dialog: H %d -> %d\n%s", h, d.Rect().H, scr.Snapshot())
	}
}

func mustJSON(t *testing.T, value string) controls.ValueNode {
	t.Helper()
	root, err := controls.JSONValue([]byte(value))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// The grip is drawn only on a resizable dialog, and only a press that starts
// on it resizes: a drag begun in the tree that crosses it does not. The tree
// ends one row above the buttons, leaving the gap.
func TestTreeDialogGripAndLayout(t *testing.T) {
	var pressed []int
	d := newTestTreeDialog(t, `{"a":`+jsonArray(100)+`}`, &pressed)
	scr := d.Screen().(*tuikittest.Screen)
	d.Draw(scr)
	r := d.Rect()
	if x, y, ok := scr.Find("◢"); !ok || x != r.Right()-1 || y != r.Bottom()-1 {
		t.Fatalf("grip at %d,%d (%v), want the bottom-right corner of %v", x, y, ok, r)
	}
	if d.Tree().Bounds().Bottom() != d.ButtonRowY()-1 {
		t.Fatalf("tree bottom %d, button row %d", d.Tree().Bounds().Bottom(), d.ButtonRowY())
	}
	tr := d.Tree().Bounds()
	mouse(d, tr.X+3, tr.Y+1, tcell.Button1)
	mouse(d, r.Right()-1, r.Bottom()-1, tcell.Button1)
	mouse(d, r.Right()+5, r.Bottom()+3, tcell.Button1)
	mouse(d, r.Right()+5, r.Bottom()+3, tcell.ButtonNone)
	if d.Rect() != r {
		t.Fatalf("a drag from the tree over the grip resized: %v -> %v", r, d.Rect())
	}

	l := NewListDialog(ListDialogSpec{Title: "x", W: 40, H: 10, Buttons: []string{"Close"},
		Count: func() int { return 0 }, Item: func(int) string { return "" }})
	ls := tuikittest.NewScreen(80, 30)
	l.SetScreen(ls)
	l.Show()
	l.Draw(ls)
	if _, _, ok := ls.Find("◢"); ok {
		t.Fatal("a dialog without user resize draws the grip")
	}
}

// A tree that offers no Copy is not a right-click target: no focus, no
// selection change. And the dialog is wide enough for its button row.
func TestTreeDialogNoCopyTargetAndWideButtons(t *testing.T) {
	tv := controls.NewTreeView()
	tv.SetNodes([]controls.TreeNode{{ID: 1, Label: "a"}, {ID: 2, Label: "b"}})
	buttons := []string{"Open in a Brand New Window", "Export Everything Now", "Close This Dialog"}
	d := NewTreeDialog(TreeDialogSpec{Title: "t", Buttons: buttons}, tv)
	d.SetScreen(tuikittest.NewScreen(120, 30))
	d.Show()
	d.HandleKey(key(tcell.KeyTab))
	tr := d.Tree().Bounds()
	if d.FocusClipboardTargetAt(tr.X+2, tr.Y+2) || !d.onButtons || tv.SelectedNode().ID != 1 {
		t.Fatal("a right-click on a tree without Copy took it")
	}
	if w := d.ButtonRowWidth(buttons) + 4; d.Rect().W < w {
		t.Fatalf("width %d, the button row needs %d", d.Rect().W, w)
	}
}

// A click that expands a node grows the dialog right and down from where it
// is, so the row under the pointer stays put and a second click lands on it.
func TestTreeDialogClickExpandKeepsRowsUnderPointer(t *testing.T) {
	var pressed []int
	d := newTestTreeDialog(t, `{"a":`+jsonArray(20)+`,"b":1}`, &pressed)
	tv := d.Tree().(*controls.TreeView)
	scr := d.Screen().(*tuikittest.Screen)
	d.Draw(scr)
	x, y, ok := scr.Find("[+]")
	if !ok {
		t.Fatalf("no collapsed node\n%s", scr.Snapshot())
	}
	before := d.Rect()
	mouse(d, x+1, y, tcell.Button1) // a's expander
	mouse(d, x+1, y, tcell.ButtonNone)
	r := d.Rect()
	if tv.RowCount() != 23 || r.X != before.X || r.Y != before.Y || r.H <= before.H || r.Bottom() > 30 {
		t.Fatalf("rows %d, rect %v -> %v; want a grown in place", tv.RowCount(), before, r)
	}
	id, _ := tv.NodeIDAt(x+4, y)
	if n := tv.SelectedNode(); n == nil || n.ID != id {
		t.Fatalf("the row under the pointer moved: selected %+v, under %d", n, id)
	}
}
