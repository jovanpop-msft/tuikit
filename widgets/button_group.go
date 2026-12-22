package widgets

import (
	"slices"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

type ButtonID string

// ButtonAction separates action identity from its visible label.
type ButtonAction struct {
	ID                   ButtonID
	Label                string
	Enabled              func() bool
	Run, OnDisabledPress func()
}

type ButtonAlignment uint8

const (
	ButtonAlignLeft ButtonAlignment = iota
	ButtonAlignRight
	ButtonAlignSplit
)

type ButtonStylePreset uint8

const (
	ButtonStyleDefault ButtonStylePreset = iota
	ButtonStyleModal
	ButtonStyleReadOnly
)

type DisabledPressPolicy uint8

const (
	DisabledPressIgnore DisabledPressPolicy = iota
	DisabledPressConsume
	DisabledPressNotify
)

type LeaveRequest struct {
	Key     *tcell.EventKey
	Reverse bool
}

type ButtonKeyboardPolicy struct {
	Wrap, SkipDisabled, SpaceActivates, ConsumeBoundary bool
	Accept                                              func(*tcell.EventKey) bool
}

type ButtonGroupOptions struct {
	Alignment ButtonAlignment
	Wrap      bool
	// Overflow preserves a wrapping row's full oversized first button. Its
	// containing Form remains responsible for the enclosing content clip.
	Overflow            bool
	LeftCount           int
	KeyboardPolicy      ButtonKeyboardPolicy
	StylePreset         ButtonStylePreset
	DisabledPressPolicy DisabledPressPolicy
	DefaultID, CancelID ButtonID
	OnLeave             func(LeaveRequest) bool
	OnCancel            func()
	Style               func(enabled, focused bool) tcell.Style
}

// ButtonGroup owns action selection, geometry and input. Borrowed Buttons keep
// their live labels, enabled state and handlers; their focus is a visual mirror.
type ButtonGroup struct {
	actions  []ButtonAction
	buttons  []*Button
	borrowed bool
	ids      []ButtonID
	options  ButtonGroupOptions
	rect     core.Rect
	focus    int
	focused  bool
	press    core.PressLatch
	held     bool
	retired  bool
}

func NewButtonGroup(actions []ButtonAction) *ButtonGroup {
	g := &ButtonGroup{}
	g.SetActions(actions)
	return g
}

func NewButtonGroupFromButtons(buttons []*Button, ids []ButtonID) *ButtonGroup {
	if len(buttons) != len(ids) {
		panic("widgets: button and ID counts differ")
	}
	actions := make([]ButtonAction, len(ids))
	for i, id := range ids {
		if buttons[i] == nil {
			panic("widgets: nil borrowed button")
		}
		actions[i].ID = id
	}
	validateButtonActions(actions)
	return &ButtonGroup{buttons: slices.Clone(buttons), ids: slices.Clone(ids), borrowed: true}
}

func validateButtonActions(actions []ButtonAction) {
	seen := make(map[ButtonID]bool, len(actions))
	for _, action := range actions {
		if action.ID == "" || seen[action.ID] {
			panic("widgets: empty or duplicate button ID")
		}
		seen[action.ID] = true
	}
}

func (g *ButtonGroup) Len() int {
	if g.borrowed {
		return len(g.buttons)
	}
	return len(g.actions)
}

func (g *ButtonGroup) action(i int) ButtonAction {
	if g.borrowed {
		b := g.buttons[i]
		return ButtonAction{ID: g.ids[i], Label: b.Label(), Enabled: b.Enabled, Run: b.OnClick}
	}
	return g.actions[i]
}

func (g *ButtonGroup) index(id ButtonID) int {
	for i := range g.Len() {
		if g.action(i).ID == id {
			return i
		}
	}
	return -1
}

func (g *ButtonGroup) SetActions(actions []ButtonAction) {
	if g.borrowed {
		panic("widgets: cannot replace borrowed buttons")
	}
	validateButtonActions(actions)
	id := g.FocusedID()
	g.CancelMouseDrag()
	g.actions = slices.Clone(actions)
	if i := g.index(id); i >= 0 {
		g.focus = i
	} else {
		g.focus = max(0, g.index(g.options.DefaultID))
	}
	g.syncFocus()
}

func (g *ButtonGroup) SetOptions(options ButtonGroupOptions) {
	g.CancelMouseDrag()
	g.options = options
	g.syncFocus()
}

func (g *ButtonGroup) SetBounds(x, y, w, h int) {
	r := core.Rect{X: x, Y: y, W: max(0, w), H: max(0, h)}
	if r != g.rect {
		g.CancelMouseDrag()
		g.rect = r
	}
	g.placeButtons()
}

func (g *ButtonGroup) Bounds() core.Rect { return g.rect }
func (g *ButtonGroup) Focused() bool     { return g.focused }

func (g *ButtonGroup) Focus(v bool) {
	if !v {
		g.CancelMouseDrag()
	}
	g.focused = v
	g.syncFocus()
}

func (g *ButtonGroup) FocusedID() ButtonID {
	if g.focus < 0 || g.focus >= g.Len() {
		return ""
	}
	return g.action(g.focus).ID
}

func (g *ButtonGroup) SetFocusedID(id ButtonID) bool {
	i := g.index(id)
	if i < 0 {
		return false
	}
	g.focus = i
	g.syncFocus()
	return true
}

func (g *ButtonGroup) DefaultID() ButtonID { return g.options.DefaultID }

func (g *ButtonGroup) Enabled(id ButtonID) bool {
	i := g.index(id)
	if i < 0 {
		return false
	}
	a := g.action(i)
	return a.Enabled == nil || a.Enabled()
}

func (g *ButtonGroup) syncFocus() {
	for i, b := range g.buttons {
		b.Focus(g.focused && i == g.focus)
	}
}

// Reset starts a new showing; cancellation alone preserves selection.
func (g *ButtonGroup) Reset() {
	g.press.Clear()
	g.held, g.retired = false, false
	if !g.SetFocusedID(g.options.DefaultID) {
		g.focus = 0
		g.syncFocus()
	}
}

func (g *ButtonGroup) CancelMouseDrag() {
	g.retired = g.retired || g.held
}

func (g *ButtonGroup) Labels() []string {
	labels := make([]string, g.Len())
	for i := range labels {
		labels[i] = g.action(i).Label
	}
	return labels
}

// Layout returns the same split geometry used for drawing and hit testing.
func (g *ButtonGroup) Layout() ButtonLayout {
	return g.layout(g.rect.W)
}

func (g *ButtonGroup) layout(width int) ButtonLayout {
	labels := g.Labels()
	n := core.Clamp(g.options.LeftCount, 0, len(labels))
	if g.options.Alignment != ButtonAlignSplit {
		n = 0
	}
	rect := g.rect
	rect.W = width
	return LayoutButtonRow(rect, labels[:n], labels[n:])
}

func (g *ButtonGroup) positions(width int) []core.Rect {
	labels := g.Labels()
	rects := make([]core.Rect, len(labels))
	x, y := g.rect.X, g.rect.Y
	l := g.layout(width)
	leftCount := core.Clamp(g.options.LeftCount, 0, len(labels))
	switch g.options.Alignment {
	case ButtonAlignRight:
		x = l.RightX
	case ButtonAlignSplit:
		x, y = l.LeftX, l.LeftY
	}
	for i, label := range labels {
		if g.options.Alignment == ButtonAlignSplit && i == leftCount {
			x, y = l.RightX, l.RightY
		}
		w := core.DisplayWidth(label) + 4
		if g.options.Wrap && x > g.rect.X && x+w > g.rect.X+width {
			x, y = g.rect.X, y+1
		}
		rects[i] = core.Rect{X: x, Y: y, W: w, H: 1}
		x += w + 2
	}
	return rects
}

func (g *ButtonGroup) Height(w int) int {
	rects := g.positions(w)
	if len(rects) == 0 {
		return 1
	}
	h := 1
	for _, rect := range rects {
		h = max(h, rect.Y-g.rect.Y+1)
	}
	return h
}

func (g *ButtonGroup) placeButtons() {
	for i, rect := range g.positions(g.rect.W) {
		if g.buttons != nil {
			g.buttons[i].SetBounds(rect.X, rect.Y)
		}
	}
}

func (g *ButtonGroup) style(enabled, focused bool) tcell.Style {
	if g.options.Style != nil {
		return g.options.Style(enabled, focused)
	}
	if g.options.StylePreset == ButtonStyleReadOnly {
		return theme.StyleDialogDim()
	}
	if !enabled {
		if g.options.StylePreset == ButtonStyleModal {
			p := theme.Active()
			fg := p.ButtonDisabledText
			if fg == tcell.ColorDefault {
				fg = p.TextDisabled
			}
			return theme.On(p.ButtonBg, fg)
		}
		return theme.StyleButtonDisabled()
	}
	if focused {
		return theme.StyleButtonActive()
	}
	return theme.StyleButton()
}

func (g *ButtonGroup) Draw(s tcell.Screen) {
	if g.rect.W <= 0 || g.rect.H <= 0 {
		return
	}
	if !g.options.Overflow {
		clip := core.NewClipScreen(s)
		clip.SetClip(g.rect)
		s = clip
	}
	for i, rect := range g.positions(g.rect.W) {
		a := g.action(i)
		b := Button{label: a.Label, rect: rect}
		b.DrawWithStyle(s, g.style(a.Enabled == nil || a.Enabled(), g.focused && i == g.focus))
	}
}

// Run rechecks the live gate exactly once, including programmatic activation.
func (g *ButtonGroup) Run(id ButtonID) bool {
	i := g.index(id)
	if i < 0 {
		return false
	}
	a := g.action(i)
	if a.Enabled != nil && !a.Enabled() {
		return g.refuse(a)
	}
	if a.Run == nil {
		return true
	}
	a.Run()
	return true
}

func (g *ButtonGroup) refuse(a ButtonAction) bool {
	if g.options.DisabledPressPolicy == DisabledPressNotify && a.OnDisabledPress != nil {
		a.OnDisabledPress()
	}
	return g.options.DisabledPressPolicy != DisabledPressIgnore
}

func (g *ButtonGroup) RunFocused() { g.Run(g.FocusedID()) }
func (g *ButtonGroup) RunDefault() { g.Run(g.DefaultID()) }

func (g *ButtonGroup) step(dir int) bool {
	i := StepButton(g.focus, dir, g.Len(), g.options.KeyboardPolicy.Wrap, func(i int) bool {
		a := g.action(i)
		return !g.options.KeyboardPolicy.SkipDisabled || a.Enabled == nil || a.Enabled()
	})
	changed := i != g.focus
	g.focus = i
	g.syncFocus()
	return changed
}

func (g *ButtonGroup) HandleKey(ev *tcell.EventKey) bool {
	p := g.options.KeyboardPolicy
	if !g.focused || (p.Accept != nil && !p.Accept(ev)) {
		return false
	}
	if ev.Key() == tcell.KeyEscape && g.options.OnCancel != nil {
		g.options.OnCancel()
		return true
	}
	if dir := core.TabDirection(ev); dir != 0 {
		if g.options.OnLeave != nil {
			return g.options.OnLeave(LeaveRequest{Key: ev, Reverse: dir < 0})
		}
		if p.Wrap {
			g.step(dir)
			return true
		}
		return p.ConsumeBoundary
	}
	switch ev.Key() {
	case tcell.KeyLeft:
		return g.step(-1) || p.ConsumeBoundary
	case tcell.KeyRight:
		return g.step(1) || p.ConsumeBoundary
	case tcell.KeyUp, tcell.KeyDown:
		if g.options.OnLeave != nil {
			return g.options.OnLeave(LeaveRequest{Key: ev, Reverse: ev.Key() == tcell.KeyUp})
		}
	case tcell.KeyEnter:
		return g.Run(g.FocusedID()) || p.ConsumeBoundary
	case tcell.KeyRune:
		if p.SpaceActivates && ev.Str() == " " {
			return g.Run(g.FocusedID()) || p.ConsumeBoundary
		}
	}
	return p.ConsumeBoundary
}

// HitTest excludes clipped or hidden parts of buttons.
func (g *ButtonGroup) HitTest(x, y int) bool {
	return g.hit(x, y) >= 0
}

func (g *ButtonGroup) hit(x, y int) int {
	if g.rect.W <= 0 || g.rect.H <= 0 || y < g.rect.Y || y >= g.rect.Bottom() {
		return -1
	}
	if !g.options.Overflow && !g.rect.Contains(x, y) {
		return -1
	}
	for i, rect := range g.positions(g.rect.W) {
		if rect.Contains(x, y) {
			return i
		}
	}
	return -1
}

func (g *ButtonGroup) HandleMouse(ev *tcell.EventMouse) bool {
	if g.press.Release(ev) {
		return g.HandleMouseWithFresh(ev, false)
	}
	return g.HandleMouseWithFresh(ev, g.press.Fresh(ev))
}

// HandleMouseWithFresh uses the integrating router's verdict, not another latch.
func (g *ButtonGroup) HandleMouseWithFresh(ev *tcell.EventMouse, fresh bool) bool {
	if ev.Buttons() == tcell.ButtonNone {
		g.press.Release(ev)
		g.held, g.retired = false, false
		return false
	}
	if ev.Buttons() != tcell.Button1 {
		return false
	}
	g.held = true
	i := g.hit(ev.Position())
	if i < 0 {
		return false
	}
	if g.retired || !fresh {
		return true
	}
	a := g.action(i)
	if a.Enabled != nil && !a.Enabled() {
		return g.refuse(a)
	}
	g.focus, g.focused = i, true
	g.syncFocus()
	if a.Run != nil {
		a.Run()
	}
	return true
}
