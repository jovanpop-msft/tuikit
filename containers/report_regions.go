package containers

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
)

// ReportStop binds a typed focus identity to an actual retained child.
// Available adds host eligibility to the child's ordinary nonempty bounds.
type ReportStop[T comparable] struct {
	ID        T
	Node      *ReportNode
	Available func(core.Rect) bool
}

// ReportRegions owns recursive placement, drawing, focus and local input for
// borrowed report children. Construction, layout and drawing never fetch data.
// The tree and registrations are fixed for its lifetime; data stays in children.
type ReportRegions[T comparable] struct {
	BeforeKey        func(*tcell.EventKey) bool
	Wrap             func() bool
	FocusOnWheel     bool
	ForwardHeldWheel bool

	tree    *ReportNode
	nodes   []*ReportNode
	stops   []ReportStop[T]
	focus   core.FocusGroup[T]
	rect    core.Rect
	gesture core.Gesture[*ReportNode]
	guard   core.OverlayGuard[core.Focusable]
	// overlay is the registered node of an overlay-origin capture's actual
	// recipient. It stays set while the capture is retired, until the release.
	overlay *ReportNode
}

func NewReportRegions[T comparable](tree *ReportNode, stops ...ReportStop[T]) *ReportRegions[T] {
	r := &ReportRegions[T]{tree: tree, stops: append([]ReportStop[T](nil), stops...)}
	seen := map[*ReportNode]bool{}
	var visit func(*ReportNode)
	visit = func(n *ReportNode) {
		if n == nil || seen[n] {
			panic("containers.ReportRegions: nil, repeated or cyclic node")
		}
		seen[n] = true
		r.nodes = append(r.nodes, n)
		if (n.First == nil) != (n.Second == nil) {
			panic("containers.ReportRegions: a section pair needs both children")
		}
		if n.First != nil {
			if n.Child != nil || n.Tools != nil || n.Paint != nil || n.Mouse != nil || n.Place != nil {
				panic("containers.ReportRegions: a section pair cannot also be content")
			}
			visit(n.First)
			visit(n.Second)
		}
		if n.ToolsText != nil && (n.Tools == nil || n.Disabled != nil) {
			panic("containers.ReportRegions: ToolsText needs Tools and no Disabled")
		}
	}
	visit(tree)
	ids := map[T]bool{}
	focusedNodes := map[*ReportNode]bool{}
	bindings := make([]core.FocusStop[T], 0, len(stops))
	for _, stop := range r.stops {
		child, ok := stop.nodeChild().(core.Focusable)
		if !ok || !seen[stop.Node] || ids[stop.ID] || focusedNodes[stop.Node] {
			panic("containers.ReportRegions: invalid or repeated focus stop")
		}
		ids[stop.ID], focusedNodes[stop.Node] = true, true
		bindings = append(bindings, core.FocusStop[T]{
			ID: stop.ID, Control: child,
			Available: func() bool {
				rect := stop.Node.rect
				return rect.W > 0 && rect.H > 0 && (stop.Available == nil || stop.Available(rect))
			},
		})
	}
	r.focus.SetStops(bindings...)
	return r
}

func (s ReportStop[T]) nodeChild() ReportChild {
	if s.Node == nil {
		return nil
	}
	return s.Node.Child
}

func (r *ReportRegions[T]) Bounds() core.Rect { return r.rect }

func (r *ReportRegions[T]) SetBounds(x, y, w, h int) {
	next := core.Rect{X: x, Y: y, W: max(0, w), H: max(0, h)}
	if next != r.rect {
		r.CancelMouseDrag()
	}
	r.rect = next
	r.Relayout()
}

// Relayout also handles content-height changes without changing outer bounds.
func (r *ReportRegions[T]) Relayout() {
	r.relayout(false)
}

func (r *ReportRegions[T]) relayout(keepGesture bool) {
	owner, held := r.gesture.Owner()
	var before core.Rect
	if owner != nil {
		before = owner.rect
	}
	r.tree.place(r.rect)
	if held && !keepGesture && !r.gesture.Cancelled() &&
		(owner == nil || owner.Splitter != nil || owner.rect != before) {
		r.CancelMouseDrag()
	}
	r.focus.Sync()
}

func (r *ReportRegions[T]) Focus(on bool) {
	if !on {
		r.CancelMouseDrag()
	}
	r.focus.Focus(on)
	for _, n := range r.nodes {
		if n.Splitter != nil {
			n.Splitter.Focus(on)
		}
	}
}

func (r *ReportRegions[T]) Focused() bool { return r.focus.Focused() }
func (r *ReportRegions[T]) Selected() T   { return r.focus.Selected() }
func (r *ReportRegions[T]) Select(id T)   { r.focus.Select(id) }
func (r *ReportRegions[T]) FocusEntry(reverse bool) {
	r.focus.FocusEntry(reverse)
}
func (r *ReportRegions[T]) OverlayChild() core.Focusable { return r.focus.OverlayChild() }
func (r *ReportRegions[T]) OverlayActive() bool          { return r.focus.OverlayActive() }
func (r *ReportRegions[T]) FocusedClipboardTarget() core.ClipboardTarget {
	return r.focus.FocusedClipboardTarget()
}

// InteractionBusy includes retired input awaiting its physical release.
func (r *ReportRegions[T]) InteractionBusy() bool {
	_, held := r.gesture.Owner()
	return held || r.OverlayActive()
}

func (r *ReportRegions[T]) CancelMouseDrag() {
	r.gesture.Cancel()
	for _, n := range r.nodes {
		if child, ok := n.Child.(core.DragCanceller); ok {
			child.CancelMouseDrag()
		}
		if n.Splitter != nil {
			n.Splitter.CancelMouseDrag()
		}
	}
}

func (r *ReportRegions[T]) Draw(s tcell.Screen) {
	r.DrawContent(s)
	r.DrawOverlay(s)
}
func (r *ReportRegions[T]) DrawContent(s tcell.Screen) {
	clip := core.NewClipScreen(s)
	clip.SetClip(r.rect)
	r.tree.draw(clip)
}
func (r *ReportRegions[T]) DrawOverlay(s tcell.Screen) { r.focus.DrawOverlay(s) }

func (r *ReportRegions[T]) HandleKey(ev *tcell.EventKey) bool {
	r.checkOverlayOwner()
	handled := r.handleKey(ev)
	r.checkOverlayOwner()
	return handled
}

func (r *ReportRegions[T]) handleKey(ev *tcell.EventKey) bool {
	if child, ok := r.OverlayChild().(core.KeyHandler); ok {
		return child.HandleKey(ev)
	}
	if r.BeforeKey != nil && r.BeforeKey(ev) {
		return true
	}
	for _, n := range r.nodes {
		if n.Splitter != nil && n.Splitter.HandleKey(ev) {
			r.CancelMouseDrag()
			r.relayout(false)
			return true
		}
	}
	r.focus.Wrap = r.Wrap != nil && r.Wrap()
	return r.focus.HandleKey(ev)
}

func (r *ReportRegions[T]) HandleMouse(ev *tcell.EventMouse) bool {
	if r.overlay != nil {
		return r.routeOverlayCapture(ev)
	}
	if ev.Buttons() == tcell.ButtonNone {
		r.gesture.Release()
		return core.ReleaseMouse(ev, r.releaseRecipients()...)
	}
	if r.gesture.Cancelled() {
		return true
	}
	owner, held := r.gesture.Owner()
	if r.guard.DropWithHeld(ev, !held && ev.Buttons() == tcell.Button1, held, r.OverlayChild) {
		r.CancelMouseDrag()
		return true
	}
	if overlay, ok := r.OverlayChild().(core.MouseHandler); ok {
		if !held && (ev.Buttons() == tcell.Button1 || ev.Buttons() == tcell.Button2) {
			return r.offerOverlay(ev, overlay)
		}
		return overlay.HandleMouse(ev)
	}
	if held {
		if owner == nil || owner.Tools != nil || owner.Mouse != nil {
			return true
		}
		const wheels = tcell.WheelUp | tcell.WheelDown | tcell.WheelLeft | tcell.WheelRight
		if r.ForwardHeldWheel && owner.Splitter == nil && ev.Buttons()&wheels != 0 {
			return r.mouseChild(owner, ev)
		}
		r.gesture.Route(ev, func(ev *tcell.EventMouse, n *ReportNode) { r.mouseChild(n, ev) })
		return true
	}
	x, y := ev.Position()
	r.gesture.ArmButton(ev, nil, ev.Buttons())
	if !r.rect.Contains(x, y) {
		return false
	}
	for _, n := range r.nodes {
		if n.Splitter != nil && n.Splitter.HandleMouse(ev) {
			r.gesture.Arm(ev, n)
			r.relayout(true)
			return true
		}
	}
	for _, n := range r.nodes {
		if n.First != nil || !n.rect.Contains(x, y) {
			continue
		}
		r.gesture.ArmButton(ev, n, ev.Buttons())
		if ev.Buttons() == tcell.Button1 || ev.Buttons() == tcell.Button2 || r.FocusOnWheel {
			for _, stop := range r.stops {
				if stop.Node == n {
					r.focus.Select(stop.ID)
				}
			}
		}
		return r.mouseChild(n, ev)
	}
	return false
}

func (r *ReportRegions[T]) mouseChild(n *ReportNode, ev *tcell.EventMouse) bool {
	if n == nil {
		return false
	}
	if n.Splitter != nil {
		if n.Splitter.HandleMouse(ev) {
			r.relayout(true)
			return true
		}
		return false
	}
	x, y := ev.Position()
	if n.Tools != nil && ev.Buttons() == tcell.Button1 {
		n.Tools.Press(n.rect, x, y, n.Menu, r.rect)
		return true
	}
	if n.Mouse != nil {
		return n.Mouse(ev, n.rect)
	}
	if child, ok := n.Child.(core.MouseHandler); ok {
		return child.HandleMouse(ev)
	}
	return false
}

func (r *ReportRegions[T]) releaseRecipients() []core.MouseHandler {
	children := make([]core.MouseHandler, 0, len(r.nodes))
	for _, n := range r.nodes {
		if child, ok := n.Child.(core.MouseHandler); ok {
			children = append(children, child)
		}
		if n.Splitter != nil {
			children = append(children, n.Splitter)
		}
	}
	return children
}

// offerOverlay arms a provisional capture with the recipient's registered node
// before its single offer and reports whether the event is spent. A callback
// cancellation keeps the capture retired; only an unhandled, uncancelled offer
// that leaves no overlay open clears its own capture.
func (r *ReportRegions[T]) offerOverlay(ev *tcell.EventMouse, child core.MouseHandler) bool {
	var node *ReportNode
	for _, stop := range r.stops {
		if any(stop.Node.Child) == any(child) {
			node = stop.Node
			break
		}
	}
	r.gesture.ArmButton(ev, node, ev.Buttons())
	r.overlay = node
	handled := child.HandleMouse(ev)
	switch {
	case r.gesture.Cancelled():
		return true
	case handled || r.OverlayActive():
		r.checkOverlayOwner()
		return true
	}
	r.overlay = nil
	r.gesture.Release()
	return false
}

// overlayOwned reports whether the captured child is still the overlay recipient.
func (r *ReportRegions[T]) overlayOwned() bool {
	return any(r.OverlayChild()) == any(r.overlay.Child)
}

// checkOverlayOwner retires a live overlay capture whose recipient lost the
// overlay. A retired capture stays retired even if the same child reopens one.
func (r *ReportRegions[T]) checkOverlayOwner() {
	if r.overlay == nil || r.gesture.Cancelled() || r.overlayOwned() {
		return
	}
	r.gesture.Cancel()
	if child, ok := r.overlay.Child.(core.DragCanceller); ok {
		child.CancelMouseDrag()
	}
}

// routeOverlayCapture consumes every event of an overlay-origin press. While
// live, only the captured button's resends and wheel events reach the
// original recipient directly, without the ordinary guard or node hook.
func (r *ReportRegions[T]) routeOverlayCapture(ev *tcell.EventMouse) bool {
	if ev.Buttons() == tcell.ButtonNone {
		return r.releaseOverlayCapture(ev)
	}
	r.checkOverlayOwner()
	child, ok := r.overlay.Child.(core.MouseHandler)
	if !ok || r.gesture.Cancelled() {
		return true
	}
	routed := false
	r.gesture.Route(ev, func(ev *tcell.EventMouse, _ *ReportNode) {
		routed = true
		child.HandleMouse(ev)
	})
	const wheels = tcell.WheelUp | tcell.WheelDown | tcell.WheelLeft | tcell.WheelRight
	if !routed && ev.Buttons()&wheels != 0 {
		child.HandleMouse(ev)
	}
	r.checkOverlayOwner()
	return true
}

// releaseOverlayCapture clears the capture before the ordinary release fan-out.
// Only a still-live original recipient sees the real coordinates.
func (r *ReportRegions[T]) releaseOverlayCapture(ev *tcell.EventMouse) bool {
	var original any
	if !r.gesture.Cancelled() && r.overlayOwned() {
		original = r.overlay.Child
	}
	r.overlay = nil
	r.gesture.Release()
	nowhere := core.ReleaseNowhere(ev)
	handled := false
	for _, child := range r.releaseRecipients() {
		childEv := nowhere
		if original != nil && any(child) == original {
			childEv = ev
		}
		handled = child.HandleMouse(childEv) || handled
	}
	return handled
}
