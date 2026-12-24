package controls

import (
	"slices"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

// ToolRowGap is the blank column between two ToolRow cells; a cell's label is
// drawn with one space of padding either side (only after a numbered label).
const ToolRowGap = 1

// ToolCell is one clickable cell of a ToolRow.
//
// Selected and Disabled are what Draw paints (Disabled unless the host passes its
// own predicate); the row never enforces them outside Run. A host that dims a cell
// still refuses the click through Run, since a dimmed control that acts on a click is the failure the
// context-gating rule exists to prevent. A host whose gate is a predicate asked
// per draw and per click (one that depends on a probe not yet run when the row was
// built) leaves them unset.
type ToolCell struct {
	// Label is the cell's text. An empty Label is an empty slot: a Uniform
	// layout draws it as a blank button, any other layout neither places it
	// nor lists it behind More, though it keeps its number on a Numbered row.
	Label string
	// Shorts are progressively shorter labels Layout falls back to when Label
	// does not fit: a Uniform slot draws the longest that fits it, the packed
	// row the last when that saves hiding a cell (see Layout). Run's refusal
	// and the More menu still name the cell by Label.
	Shorts   []string
	Selected bool
	Disabled bool
	Action   func()

	// Gate adds a live, value-bound eligibility check. It returns whether the
	// cell can run and the refusal reason. Row predicates still apply.
	// Overflow retains this callback with its captured action.
	Gate func() (bool, string)

	// KeepVisible hides ordinary cells first when space runs out. Kept cells
	// follow More when the row overflows, and enter More only as a last resort.
	KeepVisible bool
	// MinWidth reserves label-field columns including padding, not the number.
	MinWidth int

	// AlignRight pins the cell to the row's right edge. Only the trailing
	// run of placed cells that all set it is pinned, and only when nothing
	// overflowed into More; LayoutWithText's text then sits between the two
	// groups. A Uniform layout ignores it.
	AlignRight bool
	// Link underlines the label, for a command that opens something
	// elsewhere (a new panel, a browser) rather than acting in place.
	Link bool

	// Reason is what to tell the user when they click the cell while it is
	// disabled — the rights they are missing, typically. Swallowing the click
	// silently is the thing the context-gating rule exists to prevent. Empty
	// for a cell whose greyed state speaks for itself (a Refresh already
	// running).
	Reason string

	// Rect is where Layout placed the cell; zero when it is hidden, which is
	// "neither drawn nor hit-tested". Truncating instead would put half a label
	// on the row and still accept clicks on it.
	Rect core.Rect

	// ID, when set, names the cell's command: an open More item for the cell
	// acts on the live cell with that ID (see OverflowMenu), and RunID runs
	// the row's first cell with it. A cell without an ID is positional: its
	// open More item can take the Disabled state of an in-place replacement.
	ID string

	// LiveID, when set, supplies the ID in ID's place, asked at each use. For a
	// cell that stays in place while what it acts on changes (a toggle, an action
	// on the selected row): name the command and its target, and a menu item or
	// painted cell for the old target is inert even before the host rebuilds
	// its cells.
	LiveID func() string

	// shown is the label Layout chose to draw (Label or one of Shorts).
	shown string
}

// id is the cell's command name now: LiveID's answer, else ID.
func (c ToolCell) id() string {
	if c.LiveID != nil {
		return c.LiveID()
	}
	return c.ID
}

// text is the label Draw paints: the one Layout chose, else Label.
func (c ToolCell) text() string {
	if c.shown != "" {
		return c.shown
	}
	return c.Label
}

func (c ToolCell) width() int {
	return max(core.DisplayWidth(c.Label)+2, c.MinWidth)
}

// ToolRow is a panel's one-row text toolbar: layout, hit-testing, the "More ▾"
// overflow, Run (the gate every path that acts on a cell goes through) and Draw.
// What a cell does and when it is dimmed stay with the host, because the hosts
// disagree on it (one dims per cell from its Disabled field, one dims the whole
// row while a read is in flight, one asks a predicate per cell); the host sets
// the gate once (Disabled, Reason, Status) or passes it to each call. Toolbar is the other kind: an application's icon strip.
type ToolRow struct {
	Cells []ToolCell
	// Numbered reserves a position number on the bar before each cell.
	// Numbers follow visible layout order, including More; empty slots keep
	// their numbers even where the packed layout leaves them out. The host can bind
	// keyboard shortcuts through RunPosition. Overflow items keep their original
	// cell numbers, with Alt+1..9 and Alt+0 (the tenth) active while their menu
	// box is open.
	Numbered bool
	// MaxVisible caps visible positions, including More. Zero is unlimited.
	MaxVisible int
	// KeepFirst leaves the first cell ahead of More, even when KeepVisible
	// would otherwise move it behind the overflow control.
	KeepFirst bool
	// OverflowAbove opens More above the row, for bottom-screen toolbars.
	OverflowAbove bool
	// Uniform divides the whole row into one equal-width slot per cell, as
	// Midnight Commander's function-key bar does, whenever every cell's Label
	// or one of its Shorts fits its slot; empty-Label cells stay as blank slots and the
	// prefix is not drawn. A row too narrow for that falls back to the
	// ordinary layout, More included (see Uniformed).
	Uniform bool

	// More is the stand-in cell for the hidden ones: zero Rect when everything
	// fitted or the row is too narrow even for it.
	More ToolCell

	// Hidden holds the indexes of the Cells Layout could not place, in cell
	// order. It is a suffix unless a cell opts into KeepVisible.
	Hidden []int

	// NoOverflow drops the cells that do not fit instead of collapsing them
	// behind More. Only for a row whose host sizes the labels to fit (Plan
	// Compare's two pickers): a dropped cell is unreachable by mouse.
	NoOverflow bool

	// Disabled and Reason are the host's gate for the row, set once when the
	// cells are built: Run, OverflowItems and Draw ask them wherever they are
	// passed a nil predicate, before falling back to each cell's own Disabled
	// and Reason fields. Set here, the click, the More menu and the dimming
	// cannot be wired to different predicates. Either may be nil.
	Disabled func(i int) bool
	Reason   func(i int) string

	// Status receives Run's refusal ("Label: reason") wherever Run is passed a
	// nil status, RunCell and OverflowMenu included. Nil says nothing.
	Status func(string)

	// Menu receives keyboard-opened overflow using the same geometry and gates
	// as Press. The host retains popup routing and lifetime.
	Menu MenuShower

	// ReasonOnly makes Run's refusal the reason alone, without "Label: ", for
	// a row whose reasons are whole sentences and whose labels carry a value
	// ("Metric: Duration ▾"), where the prefix reads as a second colon clause.
	ReasonOnly bool

	prefixHidden bool
	uniformed    bool
	textEnd      int
	pinStart     int // X of the first AlignRight-pinned cell; 0 when none
	rect         core.Rect
	focused      bool
	focus        int
	painted      []paintedCell // what the last Draw put on screen
}

// paintedCell is one cell as last drawn: where, and the command it named.
type paintedCell struct {
	index int
	rect  core.Rect
	id    string
}

// Focus sets keyboard ownership without changing the retained cell.
func (tr *ToolRow) Focus(focused bool) { tr.focused = focused }

// Focused reports whether the row owns keyboard focus.
func (tr *ToolRow) Focused() bool { return tr.focused }

// HasVisibleCells reports whether the last layout placed a cell or More.
func (tr *ToolRow) HasVisibleCells() bool { return len(tr.focusPositions()) > 0 }

// FocusedCell returns the placed keyboard cell, with -1 meaning More.
func (tr *ToolRow) FocusedCell() (int, bool) {
	tr.normalizeFocus()
	return tr.focus, tr.HasVisibleCells()
}

// FocusFirst selects the leftmost placed cell without taking keyboard ownership.
func (tr *ToolRow) FocusFirst() bool { return tr.focusEdge(false) }

// FocusLast selects the rightmost placed cell without taking keyboard ownership.
func (tr *ToolRow) FocusLast() bool { return tr.focusEdge(true) }

func (tr *ToolRow) focusEdge(last bool) bool {
	positions := tr.focusPositions()
	if len(positions) == 0 {
		return false
	}
	i := 0
	if last {
		i = len(positions) - 1
	}
	tr.focus = positions[i]
	return true
}

func (tr *ToolRow) focusPositions() []int {
	var positions []int
	for i, c := range tr.Cells {
		if !c.Rect.IsZero() {
			positions = append(positions, i)
		}
	}
	if !tr.More.Rect.IsZero() {
		positions = append(positions, -1)
	}
	slices.SortFunc(positions, func(a, b int) int { return tr.cell(a).Rect.X - tr.cell(b).Rect.X })
	return positions
}

func (tr *ToolRow) normalizeFocus() {
	positions := tr.focusPositions()
	if len(positions) > 0 && !slices.Contains(positions, tr.focus) {
		tr.focus = positions[0]
		if !tr.More.Rect.IsZero() {
			tr.focus = -1
		}
	}
}

// HandleKey navigates placed cells and activates through RunCell or Menu.
// Arrow boundaries are consumed; Tab and modified keys remain with the host.
func (tr *ToolRow) HandleKey(ev *tcell.EventKey) bool {
	if !tr.focused || ev.Modifiers() != tcell.ModNone {
		return false
	}
	tr.normalizeFocus()
	positions := tr.focusPositions()
	if len(positions) == 0 {
		return false
	}
	index := slices.Index(positions, tr.focus)
	switch ev.Key() {
	case tcell.KeyLeft:
		tr.focus = positions[max(0, index-1)]
	case tcell.KeyRight:
		tr.focus = positions[min(len(positions)-1, index+1)]
	case tcell.KeyHome:
		tr.FocusFirst()
	case tcell.KeyEnd:
		tr.FocusLast()
	case tcell.KeyEnter:
		tr.activateFocused()
	default:
		if core.EvRune(ev) != ' ' {
			return false
		}
		tr.activateFocused()
	}
	return true
}

func (tr *ToolRow) activateFocused() {
	if tr.focus == -1 {
		tr.OverflowMenu(tr.Menu, tr.rect)
		return
	}
	for _, p := range tr.painted {
		if p.index == tr.focus {
			tr.runPainted(p.id, tr.focus)
			return
		}
	}
	tr.RunCell(tr.focus)
}

// runPainted acts on a cell the user saw naming command id, where live cell i
// (-1 for none) is now: it runs the live cell of that ID, wherever it moved,
// and nothing when none has it. A cell painted without an ID runs cell i,
// unless that one has an ID and so is another command.
func (tr *ToolRow) runPainted(id string, i int) {
	if id != "" {
		i = tr.cellWithID(id, i)
	} else if i >= 0 && tr.Cells[i].id() != "" {
		return
	}
	if i >= 0 {
		tr.focus = i
		tr.RunCell(i)
	}
}

// LayoutWithText fits a prefix and right-hand text around the existing cells.
// reserveText protects right text without displacing the first kept control.
// Other kept controls remain ahead of ordinary cells in Layout's overflow policy.
// Pair with FittedText/DrawWithText's same flag: true truncates text to fit;
// false omits text that cannot fit without reserving columns.
func (tr *ToolRow) LayoutWithText(r core.Rect, prefix, text string, reserveText bool) int {
	if r.H <= 0 {
		r.W = 0
	}
	full := r
	if reserveText && text != "" {
		keep := tr.cellWidth(ToolCell{Label: Strings.More}) + 1
		for _, cell := range tr.Cells {
			if cell.KeepVisible && cell.Label != "" {
				keep += tr.cellWidth(cell) + ToolRowGap
				break
			}
		}
		reserve := min(core.DisplayWidth(text)+2, max(r.W-keep, 0))
		r.W -= reserve
	}
	tr.textEnd = tr.Layout(r, prefix)
	if tr.pinStart > 0 && full.Right() > r.Right() {
		// The reserve was cut from the right: the pinned cells still belong
		// at the full row's edge, the reserved columns between the groups.
		shift := full.Right() - r.Right()
		for i := range tr.Cells {
			if c := &tr.Cells[i]; c.AlignRight && !c.Rect.IsZero() && c.Rect.X >= tr.pinStart {
				c.Rect.X += shift
			}
		}
		tr.pinStart += shift
	}
	return tr.textEnd
}

// TextEnd is the column past the cells placed by LayoutWithText, More included.
func (tr *ToolRow) TextEnd() int { return tr.textEnd }

// FittedText returns text fitting beside the LayoutWithText cells, optionally
// truncated; a non-truncating row omits text that cannot fit.
func (tr *ToolRow) FittedText(r core.Rect, text string, truncate bool) string {
	if r.H != 1 {
		return ""
	}
	width := max(tr.textLimit(r)-tr.textEnd-1, 0)
	if core.DisplayWidth(text) <= width {
		return text
	}
	if truncate {
		return core.Truncate(text, width)
	}
	return ""
}

// DrawWithText draws the cells, surviving prefix and fitted right text from
// LayoutWithText. It preserves ToolRow's existing dimming and gate semantics.
func (tr *ToolRow) DrawWithText(s tcell.Screen, r core.Rect, prefix, text string, reserveText bool) {
	tr.drawWithText(s, r, prefix, text, reserveText, false)
}

// drawWithText is DrawWithText; asTabBar draws it in a TabBar's styles
// instead (theme.Palette.TabGroupAsTabBar): the row, its cells and its text
// on the tab bar, the selected cell as the bar's selected tab.
func (tr *ToolRow) drawWithText(s tcell.Screen, r core.Rect, prefix, text string, reserveText, asTabBar bool) {
	tr.LayoutWithText(r, prefix, text, reserveText)
	if r.H != 1 || r.W <= 0 {
		return
	}
	style := theme.StyleMenuDim()
	if asTabBar {
		bar := theme.StyleTabBar()
		tr.drawStyled(s, r, bar, bar, theme.StyleTabBarActive(), bar.Foreground(theme.Active().TextDisabled), nil, false)
		style = bar
	} else {
		tr.Draw(s, r, nil, false)
	}
	if prefix != "" && !tr.Uniformed() && tr.PrefixShown(r) {
		core.DrawTextClipped(s, r.X+1, r.Y, max(r.W-2, 0), style, prefix)
	}
	if text = tr.FittedText(r, text, reserveText); text != "" {
		width := max(tr.textLimit(r)-tr.textEnd-1, 0)
		if tr.pinStart > 0 {
			// The right edge belongs to the pinned cells: the text follows
			// the left group instead of floating against them.
			core.DrawTextClipped(s, tr.textEnd, r.Y, width, style, text)
		} else {
			core.DrawTextRight(s, tr.textEnd, r.Y, width, style, text)
		}
	}
}

// textLimit is the column the right text must end before: the first pinned
// AlignRight cell, else r's right edge.
func (tr *ToolRow) textLimit(r core.Rect) int {
	if tr.pinStart > 0 {
		return tr.pinStart
	}
	return r.Right()
}

// Uniformed reports whether the last Layout placed the row as Uniform slots.
func (tr *ToolRow) Uniformed() bool { return tr.uniformed }

// layoutUniform places every cell in its equal-width slot of r, drawn by the
// longest of its Label and Shorts that fits, or places nothing and returns
// false when a cell's Label and Shorts all overflow it. Leftover columns widen
// the last slots by one each, and a label is fitted to its own slot's width:
// measured against the narrow width instead, a label that fits a widened slot
// (the query footer's Close at 74..79 columns) pushed the whole row into the
// packed layout. Each slot is fitted on its own for the same reason: one
// shortening level for the whole row drew Dtls in a slot that holds Details.
func (tr *ToolRow) layoutUniform(r core.Rect) bool {
	n := len(tr.Cells)
	if n == 0 || r.W < n {
		return false
	}
	base, wide := r.W/n, n-r.W%n
	slotW := func(i int) int {
		if i >= wide {
			return base + 1
		}
		return base
	}
	fits := func(label string, c ToolCell, w int) bool {
		c.Label = label
		return label != "" && tr.cellWidth(c) <= w
	}
	shown := make([]string, n)
	for i, c := range tr.Cells {
		if c.Label == "" {
			continue
		}
		labels := append([]string{c.Label}, c.Shorts...)
		k := slices.IndexFunc(labels, func(label string) bool { return fits(label, c, slotW(i)) })
		if k < 0 {
			return false
		}
		shown[i] = labels[k]
	}
	x := r.X
	for i := range tr.Cells {
		w := slotW(i)
		tr.Cells[i].Rect = core.Rect{X: x, Y: r.Y, W: w, H: 1}
		tr.Cells[i].shown = shown[i]
		x += w
	}
	tr.uniformed = true
	return true
}

func (tr *ToolRow) numberWidth() int {
	if tr.Numbered {
		count := len(tr.Cells)
		// Uniform numbers every slot; a packed cap does not remove blank positions.
		if tr.MaxVisible > 0 && !tr.Uniform {
			blanks := 0
			count = 0
			for i, cell := range tr.Cells {
				if cell.Label == "" {
					blanks++
				} else {
					count = max(count, min(i+1, tr.MaxVisible+blanks))
				}
			}
		}
		return core.DisplayWidth(strconv.Itoa(count))
	}
	return 0
}

func (tr *ToolRow) cellWidth(c ToolCell) int {
	if tr.Numbered {
		return max(core.DisplayWidth(c.Label)+1, c.MinWidth) + tr.numberWidth()
	}
	return c.width()
}

// MenuShower is what OverflowMenu pops its menu on; *ContextMenu is one.
type MenuShower interface {
	Show(x, y int, items []MenuItem)
}

// disabledFn resolves a predicate argument: the argument, else the row's
// Disabled, else the cell's own Disabled field.
func (tr *ToolRow) disabledFn(arg func(int) bool) func(int) bool {
	return gatedFn(tr, arg, tr.Disabled,
		func(c *ToolCell) bool { return c.Disabled },
		func(string) bool { return true })
}

// reasonFn resolves a reason argument as disabledFn does a predicate.
func (tr *ToolRow) reasonFn(arg func(int) string) func(int) string {
	return gatedFn(tr, arg, tr.Reason,
		func(c *ToolCell) string { return c.Reason },
		func(why string) string { return why })
}

// gatedFn is the resolution disabledFn and reasonFn share: arg, else row,
// else the cell's own field; a cell whose Gate refuses answers refused with
// the gate's reason before any of them.
func gatedFn[T any](tr *ToolRow, arg, row func(int) T, cell func(*ToolCell) T, refused func(why string) T) func(int) T {
	resolve := arg
	if resolve == nil {
		resolve = row
	}
	if resolve == nil {
		resolve = func(i int) T { return cell(&tr.Cells[i]) }
	}
	return func(i int) T {
		if gate := tr.Cells[i].Gate; gate != nil {
			if allowed, why := gate(); !allowed {
				return refused(why)
			}
		}
		return resolve(i)
	}
}

// RunCell is Run through the row's own gate and Status: what a host binds its
// clicks and keys to once Disabled, Reason and Status are set.
func (tr *ToolRow) RunCell(i int) { tr.Run(i, nil, nil, nil) }

// RunPosition activates a numbered visible position, including More, through
// the same gates as a press. Missing positions and unnumbered rows return false.
func (tr *ToolRow) RunPosition(position int, menu MenuShower, fallback core.Rect) bool {
	if !tr.Numbered || position < 1 {
		return false
	}
	for i, c := range tr.Cells {
		if !c.Rect.IsZero() && tr.position(i) == position {
			tr.RunCell(i)
			return true
		}
	}
	if !tr.More.Rect.IsZero() && tr.position(-1) == position {
		tr.OverflowMenu(menu, fallback)
		return true
	}
	return false
}

// OverflowMenu shows the More menu (OverflowItems through the row's own gate,
// each item running through RunCell) on menu, anchored under More or at
// fallback's top-left (MenuAnchor). A nil menu is ignored.
//
// An item for a cell without an ID (ToolCell.ID) is positional, as before IDs:
// its label, Action and Gate, and the row's Disabled and Reason functions, are
// those of when More opened. Without row functions a gated item keeps its
// open-time Disabled and Reason, and a gate-less one reads the Disabled field
// of the cell now at its index, its Note fixed at opening; so an in-place
// replacement can lend the item its Disabled state.
//
// An item for a cell with an ID acts on the live row's cell of that ID: its
// own slot while that keeps the ID, else the first, and it is inert while
// none has it. It asks the row's current Disabled and Reason.
func (tr *ToolRow) OverflowMenu(menu MenuShower, fallback core.Rect) {
	if menu == nil {
		return
	}
	x, y := tr.MenuAnchor(-1, fallback)
	binding := *tr
	snapshot := binding
	snapshot.Cells = slices.Clone(binding.Cells)
	// Keep live gates without letting reused cell storage replace menu actions.
	snapshot.Disabled = binding.Disabled
	if snapshot.Disabled == nil {
		snapshot.Disabled = func(i int) bool {
			if snapshot.Cells[i].Gate != nil {
				return snapshot.Cells[i].Disabled
			}
			return binding.Cells[i].Disabled
		}
	}
	snapshot.Reason = binding.Reason
	if snapshot.Reason == nil {
		snapshot.Reason = func(i int) string {
			if snapshot.Cells[i].Gate != nil {
				return snapshot.Cells[i].Reason
			}
			return binding.Cells[i].Reason
		}
	}
	items := snapshot.OverflowItems(nil, nil, snapshot.RunCell)
	hidden := snapshot.hiddenCells()
	if slices.ContainsFunc(hidden, func(i int) bool { return snapshot.Cells[i].id() != "" }) {
		disabled := func(i int) bool {
			if tr.Disabled != nil {
				return tr.Disabled(i)
			}
			return tr.Cells[i].Disabled
		}
		reason := func(i int) string {
			if tr.Reason != nil {
				return tr.Reason(i)
			}
			return tr.Cells[i].Reason
		}
		live := tr.OverflowItems(disabled, reason, tr.RunCell)
		for k, i := range hidden {
			if snapshot.Cells[i].id() != "" {
				items[k] = live[k]
			}
		}
	}
	if len(items) == 0 {
		return // the row lost every cell More stood for; nothing to choose
	}
	if tr.OverflowAbove {
		y = max(0, y-len(items)-3)
	}
	menu.Show(x, y, items)
}

// Press acts on a Button1 press at (mx, my) on the row Layout placed in r:
// More pops OverflowMenu on menu (anchored at fallback when More has no
// rect), a cell runs through RunCell, and a gap — the prefix, the padding,
// the columns a host draws after the row — does nothing. It reports whether
// the press fell on the row at all, so the host claims it (arms its gesture
// zone) either way: a dimmed cell or a gap swallows the press rather than
// passing it to whatever lies under the row. Pass the same rect as Layout.
// A host with its own control on the
// row (a filter field) tests that first.
//
// State can change between a frame and the press on it, so a cell with an ID
// (ToolCell.ID, LiveID) is pressed as last drawn: the press runs the command
// painted under the pointer, or nothing once no live cell has it. Cells without
// IDs, and a row not drawn yet, are pressed as they are now.
//
// More is tested before the cells. Layout never overlaps them, but a press
// on More must open the menu even if a host moved a rect by hand, and owning
// the order here is what keeps the hosts from disagreeing about it.
func (tr *ToolRow) Press(r core.Rect, mx, my int, menu MenuShower, fallback core.Rect) bool {
	if r.H != 1 || !r.Contains(mx, my) {
		return false
	}
	painted := ""
	for _, p := range tr.painted {
		if p.rect.Contains(mx, my) {
			painted = p.id
			break
		}
	}
	i := tr.CellAt(mx, my)
	switch {
	case painted != "":
		tr.runPainted(painted, i)
	case !tr.More.Rect.IsZero() && tr.More.Rect.Contains(mx, my):
		tr.focus = -1
		tr.OverflowMenu(menu, fallback)
	case i >= 0 && len(tr.painted) == 0:
		tr.focus = i
		tr.RunCell(i)
	case i >= 0:
		tr.runPainted("", i)
	}
	return true
}

// Layout places the cells left to right inside r, after prefix (a label the host
// draws, such as "Refresh rate:"), and returns the column past the last cell
// placed plus one gap — More included — which is where a host puts whatever shares
// the row (a filter field, a right-aligned status).
//
// Cells that do not fit are hidden right to left, ordinary cells before
// KeepVisible cells, by the policy Toolbar uses (hideToFit), with room for More
// taken out of the row first, or the cell that
// stands in for the overflow would overflow. More is placed even when it holds the
// whole row: a menu that is the entire toolbar still reaches every action. It also
// takes the prefix's place on a row too narrow for both, since a label naming
// controls that are not on the row is worse than no label. Only a row too narrow
// for More itself goes without (see PrefixShown).
//
// A row that hides cells with their Labels is laid out again with every cell
// that has Shorts drawn as the last of them, keeping whichever hides fewer
// cells — ties go to the Labels. Run's refusal and the More menu still name a cell by Label.
func (tr *ToolRow) Layout(r core.Rect, prefix string) int {
	tr.rect = r
	defer tr.normalizeFocus()
	tr.uniformed = false
	tr.clearLayout()
	if r.H != 1 {
		return r.X
	}
	if tr.Uniform && tr.layoutUniform(r) {
		return r.Right()
	}
	end := tr.layoutPacked(r, prefix, false)
	if len(tr.Hidden) == 0 || !slices.ContainsFunc(tr.Cells, func(c ToolCell) bool { return len(c.Shorts) > 0 }) {
		return tr.pinRight(r, end)
	}
	hidden := len(tr.Hidden)
	tr.clearLayout()
	if end = tr.layoutPacked(r, prefix, true); len(tr.Hidden) >= hidden {
		tr.clearLayout()
		end = tr.layoutPacked(r, prefix, false)
	}
	return tr.pinRight(r, end)
}

// pinRight moves the trailing run of placed AlignRight cells against r's
// right edge, keeping the one-column margin the left edge has, and returns
// the end of the cells left in place. A row with More pins nothing: More
// must stay last.
func (tr *ToolRow) pinRight(r core.Rect, end int) int {
	if !tr.More.Rect.IsZero() {
		return end
	}
	first, last := -1, -1
	for i := len(tr.Cells) - 1; i >= 0; i-- {
		c := tr.Cells[i]
		if c.Rect.IsZero() {
			continue
		}
		if !c.AlignRight {
			break
		}
		first = i
		if last < 0 {
			last = i
		}
	}
	if first < 0 {
		return end
	}
	start := tr.Cells[first].Rect.X
	delta := r.Right() - 1 - tr.Cells[last].Rect.Right()
	if delta < 0 {
		return end
	}
	for i := first; i <= last; i++ {
		if !tr.Cells[i].Rect.IsZero() {
			tr.Cells[i].Rect.X += delta
		}
	}
	tr.pinStart = start + delta
	return start
}

// LayoutCompact uses Layout's uniform slots when they fit, otherwise shortens
// labels together through their supplied display widths before using More.
// It returns Layout's end coordinate and retains the chosen placement without
// changing public Labels or Shorts, so later widening can restore longer forms.
func (tr *ToolRow) LayoutCompact(r core.Rect, prefix string) (end int) {
	focus := tr.focus
	defer func() {
		// Trial layouts may hide a cell that the winning layout can still place.
		tr.focus = focus
		tr.normalizeFocus()
	}()
	end = tr.Layout(r, prefix)
	if tr.uniformed || r.H != 1 {
		return end
	}
	shorts := make([][]string, len(tr.Cells))
	var limits []int
	for i, c := range tr.Cells {
		shorts[i] = c.Shorts
		if c.Label != "" {
			limits = append(limits, core.DisplayWidth(c.Label))
			for _, short := range c.Shorts {
				limits = append(limits, core.DisplayWidth(short))
			}
		}
	}
	defer func() {
		for i, forms := range shorts {
			tr.Cells[i].Shorts = forms
		}
	}()
	slices.Sort(limits)
	limits = slices.Compact(limits)
	slices.Reverse(limits)
	for _, limit := range limits {
		for i, c := range tr.Cells {
			if c.Label == "" {
				continue
			}
			label := c.Label
			for _, short := range shorts[i] {
				if core.DisplayWidth(label) <= limit {
					break
				}
				label = short
			}
			tr.Cells[i].Shorts = []string{label}
		}
		if end = tr.Layout(r, prefix); len(tr.Hidden) == 0 {
			return end
		}
	}
	return end
}

// clearLayout forgets the last Layout's placement.
func (tr *ToolRow) clearLayout() {
	tr.More, tr.Hidden, tr.prefixHidden, tr.pinStart = ToolCell{}, nil, false, 0
	for i := range tr.Cells {
		tr.Cells[i].Rect, tr.Cells[i].shown = core.Rect{}, ""
	}
}

// layoutPacked is Layout's ordinary left-to-right placement, each cell
// measured and drawn by the last of its Shorts when short and it has any.
func (tr *ToolRow) layoutPacked(r core.Rect, prefix string, short bool) int {
	face := func(i int) ToolCell {
		c := tr.Cells[i]
		if short && len(c.Shorts) > 0 {
			c.Label = c.Shorts[len(c.Shorts)-1]
		}
		return c
	}
	blank := func(i int) bool { return tr.Cells[i].Label == "" }
	x0 := r.X + 1
	if prefix != "" {
		x0 += core.DisplayWidth(prefix) + 1
	}
	moreW := tr.cellWidth(ToolCell{Label: Strings.More})

	shown := make([]bool, len(tr.Cells))
	order := make([]int, 0, len(tr.Cells))
	for i := range shown {
		shown[i] = !blank(i)
	}
	for _, kept := range []bool{false, true} {
		for i := len(tr.Cells) - 1; i >= 0; i-- {
			if !blank(i) && tr.Cells[i].KeepVisible == kept {
				order = append(order, i)
			}
		}
	}
	if tr.MaxVisible > 0 && len(order) > tr.MaxVisible {
		limit := tr.MaxVisible
		if !tr.NoOverflow {
			limit--
		}
		for _, i := range order[:len(order)-limit] {
			shown[i] = false
		}
	}
	keptWidth, totalWidth, ordinary, hidden := 0, x0, false, false
	for i, c := range tr.Cells {
		if !shown[i] {
			hidden = hidden || !blank(i)
			continue
		}
		w := tr.cellWidth(face(i)) + ToolRowGap
		totalWidth += w
		if c.KeepVisible {
			keptWidth += w
		} else {
			ordinary = true
		}
	}
	if hidden && !tr.NoOverflow {
		totalWidth += moreW + ToolRowGap
	}
	if keptWidth > 0 && totalWidth-ToolRowGap > r.Right() {
		if (ordinary || hidden) && !tr.NoOverflow {
			keptWidth += moreW + ToolRowGap
		}
		if x0+keptWidth-ToolRowGap > r.Right() {
			x0 = r.X + 1
			tr.prefixHidden = prefix != ""
		}
	}
	need := func(shown []bool) int {
		x, placed, hidden := x0, false, false
		for i := range tr.Cells {
			if !shown[i] {
				hidden = hidden || !blank(i)
				continue
			}
			x += tr.cellWidth(face(i)) + ToolRowGap
			placed = true
		}
		if hidden && !tr.NoOverflow {
			x += moreW + ToolRowGap
			placed = true
		}
		if placed {
			x -= ToolRowGap
		}
		return x - r.X
	}
	hideToFit(shown, order, need, r.W)

	for i := range tr.Cells {
		if !shown[i] && !blank(i) {
			tr.Hidden = append(tr.Hidden, i)
		}
	}
	x := x0
	place := func(i int) {
		c := face(i)
		w := tr.cellWidth(c)
		tr.Cells[i].Rect, tr.Cells[i].shown = core.Rect{X: x, Y: r.Y, W: w, H: 1}, c.Label
		x += w + ToolRowGap
	}
	for i := range tr.Cells {
		if shown[i] && (len(tr.Hidden) == 0 || tr.NoOverflow || !tr.Cells[i].KeepVisible || (tr.KeepFirst && i == 0)) {
			place(i)
		}
	}
	if len(tr.Hidden) == 0 || tr.NoOverflow {
		return x
	}
	if x+moreW > r.Right() && prefix != "" {
		x = r.X + 1
	}
	if x+moreW <= r.Right() {
		tr.More = ToolCell{Label: Strings.More, Rect: core.Rect{X: x, Y: r.Y, W: moreW, H: 1}}
		x += moreW + ToolRowGap
	}
	for i := range tr.Cells {
		if shown[i] && tr.Cells[i].KeepVisible && !(tr.KeepFirst && i == 0) {
			place(i)
		}
	}
	return x
}

// PrefixShown reports whether the prefix Layout was given still has its place
// — More takes it on a row too narrow for both. r is the rect Layout was given.
func (tr *ToolRow) PrefixShown(r core.Rect) bool {
	return !tr.prefixHidden && (tr.More.Rect.IsZero() || tr.More.Rect.X > r.X+1)
}

// CellAt returns the index of the cell under (mx, my), or -1. A hidden cell is
// never hit; neither is More (test More.Rect).
func (tr *ToolRow) CellAt(mx, my int) int {
	for i := range tr.Cells {
		if !tr.Cells[i].Rect.IsZero() && tr.Cells[i].Rect.Contains(mx, my) {
			return i
		}
	}
	return -1
}

// MenuAnchor is where a popup for cell i (i < 0: the More cell) drops: one row
// below the cell's left edge. A hidden cell uses More's anchor instead. An
// index past the row or a missing More falls back to one row below fallback's
// top-left. A host passes its own rect as
// fallback, so a menu reached by key binding for a cell folded into More still
// opens inside the panel rather than at the screen origin.
func (tr *ToolRow) MenuAnchor(i int, fallback core.Rect) (x, y int) {
	var r core.Rect
	switch {
	case i < 0:
		r = tr.More.Rect
	case i < len(tr.Cells):
		r = tr.Cells[i].Rect
		if r.IsZero() {
			r = tr.More.Rect
		}
	}
	if r.IsZero() {
		r = fallback
	}
	return r.X, r.Y + 1
}

// RunID runs the row's first cell with id through RunCell, whether or not that
// cell is withheld (RunCell then reports why). With two cells of one ID it
// never tries the second, though an open More item for the second acts on its
// own cell. It does nothing when no cell has id.
func (tr *ToolRow) RunID(id string) {
	if i := tr.cellByID(id); i >= 0 {
		tr.RunCell(i)
	}
}

// cellByID is the index of the row's first cell with id, or -1.
func (tr *ToolRow) cellByID(id string) int {
	if id == "" {
		return -1
	}
	return slices.IndexFunc(tr.Cells, func(c ToolCell) bool { return c.id() == id })
}

// cellWithID is i while cell i has id, else cellByID.
func (tr *ToolRow) cellWithID(id string, i int) int {
	if i >= 0 && i < len(tr.Cells) && tr.Cells[i].id() == id {
		return i
	}
	return tr.cellByID(id)
}

// hiddenCells is Hidden without the indexes the row no longer has: a host may
// replace Cells with fewer after a Layout, and a key or press can open More
// before the next one.
func (tr *ToolRow) hiddenCells() []int {
	n := len(tr.Cells)
	if k := len(tr.Hidden); k == 0 || tr.Hidden[k-1] < n {
		return tr.Hidden
	}
	i, _ := slices.BinarySearch(tr.Hidden, n)
	return tr.Hidden[:i]
}

// ShowMenu pops items on menu for cell i, at MenuAnchor(i, fallback). A nil
// menu is ignored.
func (tr *ToolRow) ShowMenu(menu MenuShower, i int, fallback core.Rect, items []MenuItem) {
	if menu == nil {
		return
	}
	x, y := tr.MenuAnchor(i, fallback)
	menu.Show(x, y, items)
}

// OverflowItems builds the menu behind More: one entry per hidden cell, each
// carrying the gate its cell would have — and its reason as the item's Note,
// which a MenuItem shows precisely while it is disabled, so a withheld action
// still explains itself the way the dimmed cell does. A nil disabled or reason
// reads the row's Disabled or Reason, else the cell's own field. A selected
// cell keeps a bullet, since the point of drawing a rate selector selected is
// to say which is in force.
func (tr *ToolRow) OverflowItems(disabled func(int) bool, reason func(int) string, run func(int)) []MenuItem {
	disabled, reason = tr.disabledFn(disabled), tr.reasonFn(reason)
	hidden := tr.hiddenCells()
	items := make([]MenuItem, 0, len(hidden))
	// Numbers are right-aligned to the widest, so " 9 Details" and "10 Quit"
	// start their labels in one column. Hidden is in cell order: the last is widest.
	numberW := 0
	if n := len(hidden); n > 0 {
		numberW = len(strconv.Itoa(hidden[n-1] + 1))
	}
	for _, i := range hidden {
		label := tr.Cells[i].Label
		if tr.Cells[i].Selected {
			label = ChoiceMark + label
		}
		// Note is fixed when the menu is built, while Enabled is asked on every draw.
		// Ask reason only for a cell withheld right now: a reason function may answer
		// for a state the cell isn't in (Query Store's returns the permission text
		// whenever the login can't force a plan, including for cells that don't need
		// it), and an enabled item never shows its note anyway. Value-bound gates
		// and cells with an ID additionally supply a live note for state changes
		// while the menu is open.
		note := ""
		if disabled(i) {
			note = reason(i)
		}
		item := MenuItem{
			Label:   label,
			Enabled: func() bool { return !disabled(i) },
			Note:    note,
			Action:  func() { run(i) },
		}
		if tr.Cells[i].Gate != nil {
			item.NoteText = func() string { return reason(i) }
		}
		if id := tr.Cells[i].id(); id != "" {
			// at is the live cell of the ID (OverflowMenu), or -1 while none
			// has it; the item is then inert and draws no shortcut.
			at := func() int { return tr.cellWithID(id, i) }
			item.Enabled = func() bool { j := at(); return j >= 0 && !disabled(j) }
			item.NoteText = func() string {
				if j := at(); j >= 0 {
					return reason(j)
				}
				return ""
			}
			item.Action = func() {
				if j := at(); j >= 0 {
					run(j)
				}
			}
			item.absent = func() bool { return at() < 0 }
		}
		if tr.Numbered {
			number := strconv.Itoa(i + 1)
			item.Label = strings.Repeat(" ", numberW-len(number)) + number + " " + item.Label
			// Alt+0 is the tenth, as F10 follows F9 on a function-key bar.
			if i < 10 {
				item.AltKey = rune('0' + (i+1)%10)
				item.Shortcut = "Alt+" + string(item.AltKey)
			}
		}
		items = append(items, item)
	}
	return items
}

// Run invokes cell i's action, or reports why it did not: the one gate a host
// gives clicks, key bindings and the More menu, so none of them can act on a
// cell another shows dimmed. disabled and reason are the pair the host passes
// OverflowItems, nil resolving as there; a nil status is the row's Status. A
// withheld cell with a reason sends status "Label: reason" (runLabel; the
// reason alone under ReasonOnly); one without says
// nothing, its grey speaking for itself (a Refresh already running). An index
// outside the row, or a cell with no Action, does nothing.
func (tr *ToolRow) Run(i int, disabled func(int) bool, reason func(int) string, status func(string)) {
	if i < 0 || i >= len(tr.Cells) {
		return
	}
	disabled, reason = tr.disabledFn(disabled), tr.reasonFn(reason)
	if status == nil {
		status = tr.Status
	}
	if disabled(i) {
		if r := reason(i); r != "" && status != nil {
			if !tr.ReasonOnly {
				r = runLabel(tr.Cells[i].Label) + ": " + r
			}
			status(r)
		}
		return
	}
	if a := tr.Cells[i].Action; a != nil {
		a()
	}
}

// Draw paints the row Layout placed in r: the bar in the menu-bar style, every
// shown cell in the tooltip scheme — dimmed when disabled, else in the selected
// look when Selected — then More, dimmed when moreDim. disabled nil reads the
// row's Disabled, else each cell's Disabled field, as Run and OverflowItems do;
// pass the same predicate as to Run (or set Disabled), so a cell that looks
// inert is. A host draws whatever else shares the
// row (a prefix, a status, a filter field) after Draw, into the columns Layout
// left free. A rect that is not one row high draws nothing.
//
// Disabled wins over Selected: a selected cell the host refuses is drawn dimmed,
// not as the one in force. Selected is painted at all because a row that marks a
// choice (a refresh rate, Fit) and never shows it hides state the More menu's
// bullet would reveal only once the cell has overflowed.
func (tr *ToolRow) Draw(s tcell.Screen, r core.Rect, disabled func(int) bool, moreDim bool) {
	tr.DrawWithStyle(s, r, theme.StyleMenuBar(), disabled, moreDim)
}

// DrawWithStyle is Draw with a host-supplied bar style; cell styles are unchanged.
// A palette with ToolCellsAsTabs draws the cells as TabBar draws its tabs.
func (tr *ToolRow) DrawWithStyle(s tcell.Screen, r core.Rect, barStyle tcell.Style, disabled func(int) bool, moreDim bool) {
	p := theme.Active()
	if p.ToolCellsAsTabs {
		// The menu-bar ground, not barStyle: on the toolbar a cell reads as an
		// inactive tab, and on another host row it stays a visible chip.
		cell := theme.StyleMenuBar()
		tr.drawStyled(s, r, barStyle, cell, theme.StyleToolCellSelected(),
			cell.Foreground(p.TextDisabled), disabled, moreDim)
		return
	}
	tr.drawStyled(s, r, barStyle, theme.StyleTooltip(), theme.StyleToolCellSelected(),
		theme.StyleTooltip().Foreground(p.TextDim), disabled, moreDim)
}

// DrawOnGround paints the cells as plain text on ground, with no chip of their
// own: for a bar that already has its own look (a Find row under its selected
// cell), where chips with gaps between them break the bar into pieces.
// Disabled cells are dimmed and selected or focused ones bold.
func (tr *ToolRow) DrawOnGround(s tcell.Screen, r core.Rect, ground tcell.Style, disabled func(int) bool, moreDim bool) {
	plain := ground.Bold(false)
	tr.drawStyled(s, r, plain, plain, plain.Bold(true), plain.Dim(true), disabled, moreDim)
}

// DrawStatus paints a status-action row with palette-owned bar and button colors.
// Disabled and selected fields keep their button background, using dim/bold text.
func (tr *ToolRow) DrawStatus(s tcell.Screen, r core.Rect, disabled func(int) bool) {
	button := theme.StyleStatusBarButton()
	tr.drawStyled(s, r, theme.StyleStatusBar(), button, button.Bold(true), button.Dim(true), disabled, false)
}

func (tr *ToolRow) drawStyled(s tcell.Screen, r core.Rect, barStyle, cellStyle, selectedStyle, dim tcell.Style, disabled func(int) bool, moreDim bool) {
	if r.H != 1 {
		return
	}
	disabled = tr.disabledFn(disabled)
	core.FillRect(s, r, ' ', barStyle)
	tr.painted = nil
	if !tr.More.Rect.IsZero() {
		tr.painted = append(tr.painted, paintedCell{index: -1, rect: tr.More.Rect})
	}
	for i, c := range tr.Cells {
		if c.Rect.IsZero() {
			continue
		}
		tr.painted = append(tr.painted, paintedCell{index: i, rect: c.Rect, id: c.id()})
		style := cellStyle
		switch {
		case disabled(i):
			style = dim
		case c.Selected || tr.focused && tr.focus == i:
			style = selectedStyle
		}
		tr.drawCell(s, i, style, barStyle)
	}
	if !tr.More.Rect.IsZero() {
		style := cellStyle
		if moreDim {
			style = dim
		} else if tr.focused && tr.focus == -1 {
			style = selectedStyle
		}
		tr.drawCell(s, -1, style, barStyle)
	}
	if tr.focused {
		if i, ok := tr.FocusedCell(); ok {
			r := tr.cell(i).Rect
			s.ShowCursor(r.X, r.Y)
		}
	}
}

// drawCell paints cell i, or More for i < 0.
func (tr *ToolRow) drawCell(s tcell.Screen, i int, style, barStyle tcell.Style) {
	c := tr.cell(i)
	if n := tr.numberWidth(); n > 0 {
		number := strconv.Itoa(tr.position(i))
		core.DrawText(s, c.Rect.X+n-core.DisplayWidth(number), c.Rect.Y, barStyle, number)
		c.Rect.X += n
		c.Rect.W -= n
		core.FillRect(s, c.Rect, ' ', style)
		core.DrawText(s, c.Rect.X, c.Rect.Y, labelStyle(c, style), c.text())
		return
	}
	drawToolCell(s, c, style)
}

// labelStyle is the style a cell's label text takes: underlined for a Link.
// Only the text, not the padding, so the cell reads as a link, not a bar.
func labelStyle(c ToolCell, style tcell.Style) tcell.Style {
	if c.Link {
		return style.Underline(true)
	}
	return style
}

// cell is Cells[i], or More for i < 0.
func (tr *ToolRow) cell(i int) ToolCell {
	if i < 0 {
		return tr.More
	}
	return tr.Cells[i]
}

// position is the number of cell i (i < 0: More): one past the placed cells
// and More to its left. The packed layout does not place empty slots, but
// they keep their numbers there, as in the Uniform layout, so a cell after
// them (a function-key bar's 10Quit) is not renumbered by a narrower row;
// More counts the slots ahead of the first cell it holds, whose number it
// takes. Kept cells after More also inherit those preceding blank slots.
func (tr *ToolRow) position(i int) int {
	c := tr.cell(i)
	number := 1
	for _, other := range tr.Cells {
		if !other.Rect.IsZero() && other.Rect.X < c.Rect.X {
			number++
		}
	}
	if !tr.More.Rect.IsZero() && tr.More.Rect.X < c.Rect.X {
		number++
	}
	if !tr.uniformed {
		ahead, hidden := i, tr.hiddenCells()
		if i < 0 {
			ahead = len(tr.Cells)
			if len(hidden) > 0 {
				ahead = hidden[0]
			}
		} else if !tr.More.Rect.IsZero() && tr.More.Rect.X < c.Rect.X && len(hidden) > 0 {
			ahead = max(ahead, hidden[0])
		}
		for _, other := range tr.Cells[:ahead] {
			if other.Label == "" {
				number++
			}
		}
	}
	return number
}

// drawToolCell paints one cell: its rect filled, the label after one space of
// padding.
func drawToolCell(s tcell.Screen, c ToolCell, style tcell.Style) {
	core.FillRect(s, c.Rect, ' ', style)
	core.DrawText(s, c.Rect.X+1, c.Rect.Y, labelStyle(c, style), c.text())
}

// runLabel is a cell's label as Run's refusal names it: without the trailing
// "..." or "▾" that promise a dialog or a menu, which read as noise before the
// colon ("Recycle...: Requires ...").
func runLabel(label string) string {
	label = strings.TrimSpace(strings.TrimSuffix(label, "▾"))
	for _, dots := range []string{"...", "…"} {
		label = strings.TrimSuffix(label, dots)
	}
	return label
}
