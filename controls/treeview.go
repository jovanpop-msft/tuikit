package controls

import (
	"strings"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

// ---------------------------------------------------------------------------
// TreeView
// ---------------------------------------------------------------------------

// TreeNodeID uniquely identifies a node within a TreeView.
type TreeNodeID = int

// TreeNode holds the data for one node in a TreeView.
type TreeNode struct {
	ID       TreeNodeID
	Label    string
	Icon     rune
	IconText string // overrides Icon when nonempty, allowing grapheme-cluster icons
	Dim      bool   // draw the row in the muted (disabled) foreground; the selection highlight wins
	Emphasis bool   // mark the row current: current-row styles stay bold and distinct when selected, win over Dim
	Bold     bool   // draw the icon and label bold in whatever style the row has (plain, Dim, selected); colours unchanged
	Depth    int
	Expanded bool
	Loaded   bool
	HasKids  bool // true = node can have children (even if not yet loaded)
	Parent   TreeNodeID
	Tag      any // application data attached to this node
}

// onText reports whether virtual column vcol (scrollX already added) falls
// on n's icon or label, starting at the rendered content column.
func (n *TreeNode) onText(vcol, start int) bool {
	return vcol >= start && vcol < start+n.textWidth()
}

// onDrawnText is onText narrowed to the cells actually drawn when the row's
// line is drawn from virtual column scrollX over w columns: a wide icon or
// label grapheme straddling either viewport edge is dropped by DrawTextOffset,
// leaving blank cells a double-click must not activate through.
func (n *TreeNode) onDrawnText(vcol, start, scrollX, w int) bool {
	if !n.onText(vcol, start) {
		return false
	}
	text := n.Label
	if icon := n.iconText(); icon != "" {
		text = icon + " " + n.Label
	}
	return core.OffsetTextDrawnAt(text, scrollX-start, w, vcol-start)
}

// textWidth is the display width of n's "icon " and label, measured once here
// for both hit-testing (onText) and the content width (lineWidth): the two used
// to disagree on a zero-width icon. As drawn, such an icon joins the cell before
// it, so it adds no column of its own.
func (n *TreeNode) textWidth() int {
	w := core.DisplayWidth(n.Label)
	if n.IconText != "" {
		w += core.DisplayWidth(n.IconText) + 1
	} else if n.Icon != 0 {
		w += core.RuneWidth(n.Icon) + 1
	}
	return w
}

func (n *TreeNode) iconText() string {
	if n.IconText != "" {
		return n.IconText
	}
	if n.Icon != 0 {
		return string(n.Icon)
	}
	return ""
}

// TreeView is a collapsible/expandable tree control. The application populates
// it with SetNodes and wires up the callbacks it needs — OnExpand, OnCollapse,
// OnSelect, OnActivate and OnRightClick.
type TreeView struct {
	rect core.Rect

	nodes              []TreeNode // flat, ordered visible list
	connectedBranches  bool
	branchGuides       []treeBranchGuide
	branchContinuation []bool

	sel                   int
	scroll                int
	active                bool
	hideInactiveSelection bool
	insetScrollbar        bool // see SetInsetScrollbar

	// scrollX is the horizontal scroll offset, in display columns, applied to every
	// row's rendered content. contentW is the widest row across tv.nodes,
	// recomputed by SetNodes.
	scrollX                int
	contentW               int
	rootContentW           int
	branchContentW         int
	contentLeftPadding     int
	rootContentLeftPadding *int

	// title is drawn in the top border; empty draws a plain box.
	title string

	// titleButton is the action pinned to the right end of the top border (see
	// SetTitleButton); an empty label draws none.
	titleButton titleButton
	// closeButton is the "[x]" in the top-right corner (see SetCloseButton);
	// a nil action draws none.
	closeButton titleButton

	// clicks pairs presses on one node into a double-click (the mouse spelling of
	// Enter's default action). Keyed by node ID, not index into nodes: a SetNodes
	// between the presses shifts the indexes, so "click A, then click B where A
	// was" activated B, and an async expand landing above the node lost a real
	// double-click (SetNodes scrolls to keep the selection on its line, so the
	// same node came back at another index). Not reset in SetNodes, unlike
	// ListBox's: that would lose the double-click the same way.
	clicks core.ClickTracker[TreeNodeID]
	// triples pairs a double-click on a node's text with a third press on it into
	// the triple-click OnTripleClick is offered.
	triples core.ClickTracker[TreeNodeID]

	// gesture is the zone the held Button1 press began in (see treeZone). Every
	// event until the release goes to it: tcell's all-motion tracking resends
	// Button1 on every motion while the button is down, which would re-fire the
	// click handling on every resend, and a thumb drag keeps following the
	// pointer off the tree.
	gesture core.Gesture[treeZone]

	// Callbacks, set by the application layer
	OnExpand   func(nodeID TreeNodeID) // called when a node is expanded
	OnCollapse func(nodeID TreeNodeID) // called when a node is collapsed
	OnSelect   func(nodeID TreeNodeID) // called when selection changes
	// OnActivate is the selected node's default action: Enter, or a second click on
	// the node's text within core.DoubleClickInterval. It reports whether it handled
	// the node; false or unset falls back to expand/collapse, which keeps Enter
	// working on a folder.
	OnActivate func(nodeID TreeNodeID) bool
	// OnTripleClick is offered a third press on a node's text within
	// core.DoubleClickInterval of a double-click there, after the double-click
	// already ran. Returning true claims it; false leaves it a plain press.
	OnTripleClick func(nodeID TreeNodeID) bool
	OnRightClick  func(nodeID TreeNodeID, x, y int)
	// CopyText is the text Copy takes for a node; nil leaves the tree with no
	// clipboard target (see CopyTarget).
	CopyText func(n TreeNode) (string, bool)
}

// titleButton is a TreeView's top-border action: "[label]", run by a click.
type titleButton struct {
	label, onLabel string
	on             func() bool
	action         func()
	tip            string // hover hint; see SetTitleButtonTip
	hover          bool   // pointer is over the button (set by HandleMouse)
}

// text is the label the button shows in its current state.
func (b titleButton) text() string {
	if b.on != nil && b.on() {
		return b.onLabel
	}
	return b.label
}

// NewTreeView creates a TreeView.
func NewTreeView() *TreeView {
	return new(TreeView{})
}

// SetTitle sets the text drawn in the tree's top border.
func (tv *TreeView) SetTitle(title string) { tv.title = title }

// SetContentLeftPadding sets the fixed gap between the left border and tree text.
// The default is zero; negative values are treated as zero. Narrow views keep
// at least one text column, restoring the requested gap when widened again.
func (tv *TreeView) SetContentLeftPadding(padding int) {
	tv.contentLeftPadding = max(0, padding)
	tv.clampScrollX()
}

// SetRootContentLeftPadding overrides the content padding for depth-zero rows.
// Without an override, roots use SetContentLeftPadding like every other row.
func (tv *TreeView) SetRootContentLeftPadding(padding int) {
	tv.rootContentLeftPadding = new(max(0, padding))
	tv.clampScrollX()
}

// SetInsetScrollbar draws the vertical scrollbar on the last column inside
// the right border rather than over the border itself, which the rows then
// give up while the bar shows. For a view whose right border is not its own to
// draw on: one a joined layout.Splitter bar shares, where the bar's drag would
// take every press meant for the scrollbar.
func (tv *TreeView) SetInsetScrollbar(v bool) {
	tv.insetScrollbar = v
	tv.clampScrollX()
}

// rowsRect is the area the rows draw in and hit-test against: the rect inside
// the border, less the column an inset scrollbar takes while it shows.
func (tv *TreeView) rowsRect() core.Rect {
	r := tv.rect.Inner(1)
	if tv.insetScrollbar && r.W > 1 && r.H > 0 && len(tv.nodes) > r.H {
		r.W--
	}
	return r
}

// vbarX is the column the vertical scrollbar is drawn on: the right border,
// or the column inside it (SetInsetScrollbar).
func (tv *TreeView) vbarX() int {
	if r := tv.rowsRect(); r.W < tv.rect.Inner(1).W {
		return r.Right()
	}
	return tv.rect.Right() - 1
}

func (tv *TreeView) textRect(depth int) core.Rect {
	r := tv.rowsRect()
	r.W, r.H = max(0, r.W), max(0, r.H)
	padding := tv.contentLeftPadding
	if depth == 0 && tv.rootContentLeftPadding != nil {
		padding = *tv.rootContentLeftPadding
	}
	padding = min(padding, max(0, r.W-1))
	r.X += padding
	r.W -= padding
	return r
}

func (tv *TreeView) maxScrollX() int {
	return max(0, tv.rootContentW-tv.textRect(0).W, tv.branchContentW-tv.textRect(1).W)
}

func (tv *TreeView) clampScrollX() {
	tv.scrollX = core.Clamp(tv.scrollX, 0, tv.maxScrollX())
}

type treeBranchGuide struct {
	parent      int
	nextSibling bool
}

var treeBranchLayout = core.TreePrefixLayout{ChildLeaf: 3, LevelWidth: 3}

// SetConnectedBranches opts into plain tree branches underneath parent content.
// Input policy, selection and gesture state stay unchanged; hit areas follow
// the rendered prefix. Roots have no prefix, only their text.
func (tv *TreeView) SetConnectedBranches(on bool) {
	if tv.connectedBranches == on {
		return
	}
	tv.connectedBranches = on
	tv.rebuildBranchGuides()
	tv.measureContent()
}

func (tv *TreeView) prefixGeometry(n TreeNode) (start, width int) {
	if tv.connectedBranches {
		return treeBranchLayout.PrefixColumns(core.TreePrefixRow{Depth: n.Depth})
	}
	return n.Depth * 2, 4
}

func (tv *TreeView) rebuildBranchGuides() {
	if !tv.connectedBranches {
		tv.branchGuides = nil
		return
	}
	if cap(tv.branchGuides) < len(tv.nodes) {
		tv.branchGuides = make([]treeBranchGuide, len(tv.nodes), max(len(tv.nodes), 2*cap(tv.branchGuides)))
	} else {
		tv.branchGuides = tv.branchGuides[:len(tv.nodes)]
	}
	for i, node := range tv.nodes {
		parent := i - 1
		for parent >= 0 && tv.nodes[parent].Depth > node.Depth {
			parent = tv.branchGuides[parent].parent
		}
		if parent >= 0 && tv.nodes[parent].Depth == node.Depth {
			tv.branchGuides[parent].nextSibling = true
			parent = tv.branchGuides[parent].parent
		}
		tv.branchGuides[i] = treeBranchGuide{parent: parent}
	}
}

func (tv *TreeView) appendConnectedPrefix(line *strings.Builder, idx int) {
	node := tv.nodes[idx]
	count := max(0, node.Depth-1)
	if cap(tv.branchContinuation) < count {
		tv.branchContinuation = make([]bool, count, max(count, 2*cap(tv.branchContinuation)))
	} else {
		tv.branchContinuation = tv.branchContinuation[:count]
		clear(tv.branchContinuation)
	}
	for p := tv.branchGuides[idx].parent; p >= 0; p = tv.branchGuides[p].parent {
		if depth := tv.nodes[p].Depth; depth > 0 && depth <= count {
			tv.branchContinuation[depth-1] = tv.branchGuides[p].nextSibling
		}
	}
	core.AppendTreePrefix(line, core.TreePrefixRow{
		Depth: node.Depth, LastSibling: !tv.branchGuides[idx].nextSibling,
		Continuation: tv.branchContinuation,
	}, treeBranchLayout)
}

// SetTitleButton pins a clickable "[label]" to the right end of the top
// border, before the optional close button. A click on it runs action; while on reports
// true (nil: never) it shows "[onLabel]" instead, so a toggle shows its state
// by its label alone. An empty label removes it. The buttons win the top border
// over the title: on a tree too narrow for both, the title truncates with "…"
// (see titleLayout), and a button hides only when the border cannot hold it.
func (tv *TreeView) SetTitleButton(label, onLabel string, on func() bool, action func()) {
	tv.titleButton = titleButton{label: label, onLabel: onLabel, on: on, action: action}
}

// SetTitleButtonTip sets the hint DrawOverlay shows under the title button
// while the pointer rests on it. Empty (the default) shows none. Call it after
// SetTitleButton, which resets the button.
func (tv *TreeView) SetTitleButtonTip(tip string) { tv.titleButton.tip = tip }

// SetCloseButton adds "[x]" in the top-right corner, or removes it when action
// is nil. Like the title button, it takes its space ahead of the title.
func (tv *TreeView) SetCloseButton(action func()) {
	tv.closeButton = titleButton{action: action}
	if action != nil {
		tv.closeButton.label, tv.closeButton.tip = "x", "Close"
	}
}

// DrawOverlay draws a title button's hover hint, right-aligned to the button
// on the first row under the border and clamped to the screen. Hosts call it
// after every panel has drawn, as with Toolbar.DrawOverlay, since the hint
// overlaps the rows beneath.
func (tv *TreeView) DrawOverlay(s tcell.Screen) {
	l := tv.titleLayout()
	b, btn, ok := tv.titleButton, l.button, l.hasButton
	if tv.closeButton.hover {
		b, btn, ok = tv.closeButton, l.close, l.hasClose
	}
	if !ok || !b.hover || b.tip == "" {
		return
	}
	sw, _ := s.Size()
	w := core.DisplayWidth(b.tip) + 2
	x := max(min(btn.Right()-w, sw-w), 0)
	y := btn.Y + 1
	st := theme.StyleButtonHint()
	core.FillRect(s, core.Rect{X: x, Y: y, W: w, H: 1}, ' ', st)
	core.DrawText(s, x+1, y, st, b.tip)
}

// OverlayActive is always false: the hint only draws over the rows beneath and
// takes no input (core.Overlay).
func (tv *TreeView) OverlayActive() bool { return false }

// treeTitleLayout is where the top border's parts go: the title text as drawn
// and its column, and each button's rect with whether it shows.
type treeTitleLayout struct {
	title  string // " title " as drawn, truncated with "…"; empty draws none
	titleX int

	button, close       core.Rect
	hasButton, hasClose bool
}

// titleLayout lays out the top border, the one rule Draw, DrawOverlay and
// HandleMouse all read, so what is drawn is exactly what is clickable. From the
// top-right corner leftwards: "[x]", then the title button, one border cell
// apart; each shows only when it fits whole inside the corners. The title
// takes what is left, keeping one border cell before the leftmost button. It
// is centred over the whole border, as core.DrawBoxTitle centres it, shifted
// left as far as the buttons need, and truncated with "…" when even that
// does not fit.
//
// The buttons win because they are the tree's actions; the title only names
// it. The close button once brought a second rule, under which the title won
// on a tree without one and the button hid: adding "[x]" flipped which of the
// two survived a narrow tree.
func (tv *TreeView) titleLayout() treeTitleLayout {
	var l treeTitleLayout
	r := tv.rect
	if r.H < 1 || r.W < 2 {
		return l
	}
	left := r.X + 1      // first column inside the top-left corner
	end := r.Right() - 1 // the top-right corner: buttons and title end before it
	if tv.closeButton.action != nil {
		if x := end - 3; x >= left {
			l.close, l.hasClose = core.Rect{X: x, Y: r.Y, W: 3, H: 1}, true
			end = x - 1
		}
	}
	if b := tv.titleButton; b.label != "" {
		w := core.DisplayWidth(b.text()) + 2
		if x := end - w; x >= left {
			l.button, l.hasButton = core.Rect{X: x, Y: r.Y, W: w, H: 1}, true
			end = x - 1
		}
	}
	avail := end - left
	if tv.title == "" || avail < 3 {
		return l
	}
	t := core.Truncate(tv.title, avail-2)
	if cut, ok := strings.CutSuffix(t, "…"); ok && t != tv.title {
		// "Object E…", never "Object …"; a lone "…" names nothing.
		if cut = strings.TrimRight(cut, " "); cut == "" {
			return l
		}
		t = cut + "…"
	}
	l.title = " " + t + " "
	tw := core.DisplayWidth(l.title)
	l.titleX = min(max(r.X+(r.W-tw)/2, left), end-tw)
	if theme.Active().TreeCaptionBar {
		// A Visual Studio caption: the title starts at the left edge.
		l.titleX = left
	}
	return l
}

// SetBounds positions the tree view. An unchanged rect changes nothing; a changed
// one clamps both scroll offsets to the content without moving the selection.
//
// Without the clamp a tree scrolled to its end keeps that offset when the window
// grows taller, and the rows it could now show stay blank below the last node.
func (tv *TreeView) SetBounds(x, y, w, h int) {
	r := core.Rect{X: x, Y: y, W: w, H: h}
	if r == tv.rect {
		return
	}
	tv.rect = r
	inner := r.Inner(1)
	if inner.H > 0 {
		tv.scroll = core.Clamp(tv.scroll, 0, max(0, len(tv.nodes)-inner.H))
		tv.ensureVisible(inner.H)
	}
	tv.clampScrollX()
}

// Bounds returns the rect SetBounds last gave the tree, border included.
func (tv *TreeView) Bounds() core.Rect { return tv.rect }

// PreferredWidth is the width, border included, that shows every row without
// horizontal scrolling, capped at maxWidth.
func (tv *TreeView) PreferredWidth(maxWidth int) int {
	root, branch := tv.contentLeftPadding, tv.contentLeftPadding
	if tv.rootContentLeftPadding != nil {
		root = *tv.rootContentLeftPadding
	}
	w := max(root+tv.rootContentW, branch+tv.branchContentW) + 2
	if tv.insetScrollbar {
		w++
	}
	return min(w, maxWidth)
}

// RowCount is the number of rows shown: the visible nodes.
func (tv *TreeView) RowCount() int { return len(tv.nodes) }

// Focus marks the tree as focused, drawing its active border.
func (tv *TreeView) Focus(v bool) { tv.active = v }

func (tv *TreeView) Focused() bool { return tv.active }

// SetHideInactiveSelection hides the selected-row highlight while unfocused.
// By default, the highlight remains visible regardless of focus.
func (tv *TreeView) SetHideInactiveSelection(hide bool) { tv.hideInactiveSelection = hide }

// SetNodes replaces the entire visible node list, typically rebuilt in OnExpand
// after loading children.
// Republish depth or row-order edits through SetNodes; state flags may change
// in place, but structural guides are rebuilt only here or when mode changes.
//
// The selection follows the selected node's ID, and its row keeps its screen line
// unless that would leave blank rows below the last node while rows hide above (a
// collapse near the bottom): then the view scrolls up to fill. Keeping the index is
// wrong whenever rows are inserted or removed above the selection (children
// arriving for a folder higher up): it silently moves onto a different node, which
// every keyboard action then acts on. Only a gone ID falls back to clamping the
// index. SetNodes never fires OnSelect, so a host that
// replaces nodes resolves the selection itself (see SelectID).
func (tv *TreeView) SetNodes(nodes []TreeNode) {
	prevID, hadSel := 0, false
	if n := tv.SelectedNode(); n != nil {
		prevID, hadSel = n.ID, true
	}
	line := tv.sel - tv.scroll
	tv.nodes = nodes
	tv.rebuildBranchGuides()
	if i := tv.indexOf(prevID); hadSel && i >= 0 {
		tv.sel = i
		tv.scroll = max(0, i-line)
	} else {
		tv.sel = core.Clamp(tv.sel, 0, max(0, len(nodes)-1))
	}
	// A collapse or refresh that shrinks the list below the old scroll offset would
	// leave scroll past the end of nodes, and Draw's loop breaks on its first
	// iteration: nothing renders until an arrow key recomputes scroll.
	tv.ensureVisible(tv.rect.Inner(1).H)

	tv.measureContent()
}

func (tv *TreeView) measureContent() {
	tv.rootContentW, tv.branchContentW = 0, 0
	for _, n := range tv.nodes {
		w := tv.lineWidth(n)
		if n.Depth == 0 {
			tv.rootContentW = max(tv.rootContentW, w)
		} else {
			tv.branchContentW = max(tv.branchContentW, w)
		}
	}
	tv.contentW = max(tv.rootContentW, tv.branchContentW)
	tv.clampScrollX()
}

// indexOf returns the index of the node with the given ID in tv.nodes, or -1.
func (tv *TreeView) indexOf(id TreeNodeID) int {
	for i := range tv.nodes {
		if tv.nodes[i].ID == id {
			return i
		}
	}
	return -1
}

// lineWidth returns n's rendered width, including its prefix and icon separator.
func (tv *TreeView) lineWidth(n TreeNode) int {
	start, width := tv.prefixGeometry(n)
	return start + width + n.textWidth()
}

// SelectID selects the node with the given ID, if present, and fires OnSelect,
// unlike SetNodes, which never reports a selection. Use it for a node added or
// replaced programmatically that should end up selected and reported like a
// click.
func (tv *TreeView) SelectID(id TreeNodeID) {
	if i := tv.indexOf(id); i >= 0 {
		tv.sel = i
		tv.ensureVisible(tv.rect.Inner(1).H)
		tv.fireSelect()
	}
}

// SelectedNode returns the currently highlighted node, or nil.
func (tv *TreeView) SelectedNode() *TreeNode {
	if tv.sel >= 0 && tv.sel < len(tv.nodes) {
		return &tv.nodes[tv.sel]
	}
	return nil
}

// Draw renders the tree view.
func (tv *TreeView) Draw(s tcell.Screen) {
	if tv.rect.W <= 0 || tv.rect.H <= 0 {
		return
	}
	p := theme.Active()
	borderStyle := theme.StyleBorder()
	if tv.active {
		borderStyle = theme.StyleActiveBorder()
	}
	titleStyle := theme.StyleTreeCaption(tv.active).Bold(true)
	core.FillRect(s, tv.rect, ' ', theme.StylePanel())
	core.DrawBox(s, tv.rect, borderStyle)
	l := tv.titleLayout()
	if p.TreeCaptionBar && l.title != "" && tv.rect.W > 2 {
		titleStyle = theme.StyleTitleInactive()
		if tv.active {
			titleStyle = theme.StyleTitleActive()
		}
		core.FillRect(s, core.Rect{X: tv.rect.X, Y: tv.rect.Y, W: tv.rect.W, H: 1}, ' ', titleStyle)
	}
	if l.title != "" {
		core.DrawText(s, l.titleX, tv.rect.Y, titleStyle, l.title)
	}
	bracketStyle, labelStyle := borderStyle, theme.StylePanel()
	if p.TreeCaptionBar && l.title != "" {
		bracketStyle, labelStyle = titleStyle, titleStyle
	}
	drawButton := func(btn core.Rect, label string) {
		core.PutRune(s, btn.X, btn.Y, '[', bracketStyle)
		core.DrawText(s, btn.X+1, btn.Y, labelStyle, label)
		core.PutRune(s, btn.Right()-1, btn.Y, ']', bracketStyle)
	}
	if l.hasButton {
		drawButton(l.button, tv.titleButton.text())
	}
	if l.hasClose {
		drawButton(l.close, tv.closeButton.label)
	}

	inner := tv.rect.Inner(1)
	if inner.W <= 0 || inner.H <= 0 {
		return
	}

	for row := range inner.H {
		idx := tv.scroll + row
		if idx >= len(tv.nodes) {
			break
		}
		node := tv.nodes[idx]
		y := inner.Y + row

		style := theme.StylePanel()
		plain, selected := false, false
		inactiveSel, hasInactiveSel := theme.StyleTreeInactiveSelected()
		if idx == tv.sel && !tv.active && hasInactiveSel {
			style, selected = inactiveSel.Bold(node.Emphasis), true
		} else if idx == tv.sel && (tv.active || !tv.hideInactiveSelection) {
			style, selected = theme.StyleTreeSelected(), true
			if node.Emphasis {
				style = theme.StyleTreeCurrentSelected()
			}
		} else if node.Emphasis {
			style = theme.StyleTreeCurrent()
		} else if node.Dim {
			style = style.Foreground(theme.StyleDisabled().GetForeground())
		} else {
			plain = true
		}
		// TreeSelectionLabelOnly: the selection covers the icon and label alone,
		// the rest of the row keeps the panel ground.
		labelOnly := selected && theme.Active().TreeSelectionLabelOnly
		fill := style
		if labelOnly {
			fill = theme.StylePanel()
		}
		core.FillRect(s, core.Rect{X: inner.X, Y: y, W: tv.rowsRect().W, H: 1}, ' ', fill)

		// The whole row (indent, expander, icon, label) is built as one logical line
		// and drawn through DrawTextOffset, so tv.scrollX shifts it uniformly and wide
		// glyphs measure by display column, not rune.
		var line strings.Builder
		if tv.connectedBranches {
			tv.appendConnectedPrefix(&line, idx)
		} else {
			expander := "    "
			if node.HasKids {
				if node.Expanded {
					expander = "[-] "
				} else {
					expander = "[+] "
				}
			}
			line.WriteString(strings.Repeat(" ", node.Depth*2))
			line.WriteString(expander)
		}
		prefix := line.Len()
		if icon := node.iconText(); icon != "" {
			line.WriteString(icon)
			line.WriteByte(' ')
		}
		line.WriteString(node.Label)
		text := tv.textRect(node.Depth)
		textStyle := style
		if node.Bold {
			textStyle = style.Bold(true)
		}
		core.DrawTextOffset(s, text.X, y, tv.scrollX, text.W, textStyle, line.String())
		// An ordinary row's expander and connectors may take a lighter colour
		// than its label (TreeGlyphText), and stay regular beside a Bold label;
		// the prefix is redrawn over itself.
		prefixStyle := style
		if plain || labelOnly {
			prefixStyle = theme.StyleTreeGlyph(fill)
		}
		if prefixStyle != textStyle {
			core.DrawTextOffset(s, text.X, y, tv.scrollX, text.W, prefixStyle, line.String()[:prefix])
		}
	}

	if len(tv.nodes) > inner.H {
		sbStyle := borderStyle
		sbThumb := theme.StyleScrollThumb()
		track := '│'
		if tv.vbarX() != tv.rect.Right()-1 {
			track = '░' // inset: a │ beside the border would double it
			sbStyle = theme.On(p.PanelBg, p.Border)
		}
		core.DrawScrollbarTrack(s, tv.vbarX(), inner.Y, inner.H,
			len(tv.nodes), inner.H, tv.scroll, track, sbStyle, sbThumb)
	}
	if maxScroll := tv.maxScrollX(); maxScroll > 0 {
		text := tv.textRect(1)
		sbStyle := borderStyle
		sbThumb := theme.StyleScrollThumb()
		core.DrawScrollbarH(s, text.X, tv.rect.Bottom()-1, text.W,
			text.W+maxScroll, text.W, tv.scrollX, sbStyle, sbThumb)
	}
}

// HandleKey handles keyboard events. It reports true only when the key moved
// the selection or scroll, expanded or collapsed a node, or fired a callback:
// Up on the first node, Left on a collapsed top-level node or any key on an
// empty tree answer false, so the host can use the key itself.
//
// Left and Backspace act as in Windows Explorer's tree: an expanded node
// collapses, otherwise the selection jumps to the parent. '-' only collapses.
func (tv *TreeView) HandleKey(ev *tcell.EventKey) bool {
	inner := tv.rect.Inner(1)
	if op, i, nav := core.TreeNav(ev, len(tv.nodes), tv.navRow, tv.sel, inner.H); nav {
		switch op {
		case core.TreeNavSelect:
			return tv.moveTo(i, inner.H)
		case core.TreeNavExpand:
			return tv.expandSelected()
		case core.TreeNavCollapse:
			return tv.collapseSelected()
		}
		return false
	}
	switch ev.Key() {
	case tcell.KeyEnter:
		// Enter is "do the default thing with this node"; Right only ever expands, so
		// the activation hook hangs off Enter alone.
		return tv.activateSelected() || tv.toggleExpand()
	}
	if core.IsContextMenuKey(ev) {
		return tv.openContextMenuAtSelection()
	}
	switch core.EvRune(ev) {
	case '+':
		return tv.expandSelected()
	case '-':
		return tv.collapseSelected()
	}
	return false
}

// moveTo selects node i, clamped to the tree, scrolls it into an h-row view and
// fires OnSelect, and reports whether the selection or the scroll changed.
// OnSelect fires only on a real move: Home on the first node reports nothing to
// a host that reloads a pane per selection.
func (tv *TreeView) moveTo(i, h int) bool {
	if len(tv.nodes) == 0 {
		return false
	}
	sel, scroll := tv.sel, tv.scroll
	tv.sel = core.Clamp(i, 0, len(tv.nodes)-1)
	tv.ensureVisible(h)
	if tv.sel != sel {
		tv.fireSelect()
	}
	return tv.sel != sel || tv.scroll != scroll
}

// activateSelected runs the selected node's default action, reporting whether
// anything handled it. With no OnActivate, or one that declines this node, the
// caller falls back to expand/collapse.
func (tv *TreeView) activateSelected() bool {
	n := tv.SelectedNode()
	if n == nil || tv.OnActivate == nil {
		return false
	}
	return tv.OnActivate(n.ID)
}

// toggleExpand flips the selected node's Expanded state and fires
// OnExpand/OnCollapse. OnExpand fires on every expand, loaded or not, so the
// caller can redisplay cached children; whether to fetch is the caller's
// decision. TreeNode.Loaded is caller-supplied display metadata, not tracked or
// gated on here.
func (tv *TreeView) toggleExpand() bool {
	n := tv.SelectedNode()
	if n == nil || !n.HasKids {
		return false
	}
	n.Expanded = !n.Expanded
	if n.Expanded {
		if tv.OnExpand != nil {
			tv.OnExpand(n.ID)
		}
	} else if tv.OnCollapse != nil {
		tv.OnCollapse(n.ID)
	}
	return true
}

// expandSelected expands the selected node if it has children and is collapsed,
// firing OnExpand. Right and + only ever expand (toggling would collapse an
// expanded node, against F1 help and the Enter case).
func (tv *TreeView) expandSelected() bool {
	n := tv.SelectedNode()
	return n != nil && !n.Expanded && tv.toggleExpand()
}

// collapseSelected collapses the selected node if it is expanded, firing
// OnCollapse. No-op if nothing is selected or it is already collapsed.
func (tv *TreeView) collapseSelected() bool {
	n := tv.SelectedNode()
	if n == nil || !n.Expanded {
		return false
	}
	n.Expanded = false
	if tv.OnCollapse != nil {
		tv.OnCollapse(n.ID)
	}
	return true
}

// navRow is node i's shape for core.TreeNav.
func (tv *TreeView) navRow(i int) core.TreeNavRow {
	n := tv.nodes[i]
	return core.TreeNavRow{Depth: n.Depth, HasKids: n.HasKids, Expanded: n.Expanded}
}

// ensureVisible scrolls the selection into an h-row view. It does nothing for
// h <= 0: before the first SetBounds Inner(1).H is -2, and scrolling into that
// left a tree populated early starting at node 3.
func (tv *TreeView) ensureVisible(h int) {
	if h <= 0 {
		return
	}
	if tv.sel < tv.scroll {
		tv.scroll = tv.sel
	}
	if tv.sel >= tv.scroll+h {
		tv.scroll = tv.sel - h + 1
	}
	// Never scroll past the last full page. SetNodes keeps the selection's screen
	// line, and after a collapse that removes rows below the selection that left
	// the bottom of the view blank while rows stayed hidden above (ListBox's rule).
	// sel <= len-1, so the selection stays visible.
	tv.scroll = min(tv.scroll, max(0, len(tv.nodes)-h))
	// sel is -1 on an empty tree; a negative scroll would index nodes[-1] in Draw.
	tv.scroll = max(0, tv.scroll)
}

func (tv *TreeView) fireSelect() {
	if tv.OnSelect != nil && tv.sel >= 0 && tv.sel < len(tv.nodes) {
		tv.OnSelect(tv.nodes[tv.sel].ID)
	}
}

// openContextMenuAtSelection fires OnRightClick for the selected node,
// positioned at its row — the keyboard equivalent of a right-click.
func (tv *TreeView) openContextMenuAtSelection() bool {
	x, y, ok := tv.SelectionAnchor()
	if !ok || tv.OnRightClick == nil {
		return false
	}
	tv.OnRightClick(tv.SelectedNode().ID, x, y)
	return true
}

// SelectionAnchor returns the screen position a menu about the selected node
// should open at, and whether there is a selection. Exported so a host opening
// its own menu about the selection uses the same anchor as the context menu.
func (tv *TreeView) SelectionAnchor() (x, y int, ok bool) {
	n := tv.SelectedNode()
	if n == nil {
		return 0, 0, false
	}
	text := tv.textRect(n.Depth)
	padded := tv.contentLeftPadding > 0 || tv.rootContentLeftPadding != nil
	if padded && (text.W == 0 || text.H == 0) {
		return 0, 0, false
	}
	// The prefix starts at a virtual column, translated back
	// through tv.scrollX like the expander hit-test and clamped, so a node scrolled
	// left of the panel still pops its menu on screen.
	start, _ := tv.prefixGeometry(*n)
	offset := max(0, start-tv.scrollX)
	if tv.connectedBranches || padded {
		offset = min(offset, max(0, text.W-1))
	}
	return text.X + offset, text.Y + (tv.sel - tv.scroll), true
}
