package theme

import (
	"reflect"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
)

// SetPalette must be seen through Active's pointer; returning a copy would
// leave callers reading the old colours.
func TestSetPaletteReplacesWhatActiveReads(t *testing.T) {
	saved := *Active()
	defer SetPalette(saved)

	before := Active()
	custom := saved
	custom.Background = tcell.NewRGBColor(1, 2, 3)
	custom.MenuBar = tcell.NewRGBColor(4, 5, 6)
	SetPalette(custom)

	if got := Active().Background; got != custom.Background {
		t.Errorf("Active().Background = %v, want %v", got, custom.Background)
	}
	if got := before.MenuBar; got != custom.MenuBar {
		t.Errorf("a pointer taken before SetPalette reads MenuBar = %v, want %v", got, custom.MenuBar)
	}
	if got := StyleMenuBar(); got != tcell.StyleDefault.Background(custom.MenuBar).Foreground(custom.MenuText) {
		t.Errorf("StyleMenuBar did not follow the new palette: %v", got)
	}

	SetPalette(saved)
	if got := Active().Background; got != saved.Background {
		t.Errorf("after restoring: Background = %v, want %v", got, saved.Background)
	}
}

// Each palette must set every mandatory colour. Only named overrides may
// inherit; Retro explicitly sets them.
func TestPalettesSetEveryColour(t *testing.T) {
	optional := map[string]bool{
		"StatusBarButtonBg":       true,
		"StatusBarButtonText":     true,
		"GridText":                true,
		"GridItemText":            true,
		"MenuBarOpenText":         true,
		"PopupMenuText":           true,
		"PopupMenuShortcutText":   true,
		"EditorCurrentLineBg":     true,
		"GridInactiveSelectionBg": true,
		"ToolbarInputBg":          true,
		"ToolbarInputFg":          true,
	}
	// Roles added for Classic that only an unset value can express: every
	// palette, MCRetro included, may leave them unset. Every other role added
	// with Classic is set in the older palettes to what they drew before it.
	newerOptional := map[string]bool{
		// Unset keeps each row's ground / the track glyph: no colour can stand
		// for "the row's own ground" or "░", so only Classic sets them (the
		// others pin tcell.ColorDefault explicitly).
		"GridRowNumberBg": true,
		"GridNullBg":      true,
		"ScrollTrackBg":   true,
		// Unset keeps the frameless list / the focus-following title rows /
		// the focused tree selection while unfocused.
		"DropDownListBorder":     true,
		"InfoBarBg":              true,
		"TreeInactiveSelectedBg": true,
		// Unset draws the mark and brackets in the control's own style, which
		// no colour can stand for.
		"ControlMarkBg":  true,
		"ControlBracket": true,
		// Unset keeps TextDim, and TextDisabled on modal buttons: no one colour
		// stands for both.
		"ButtonDisabledText": true,
	}
	for name, p := range map[string]Palette{"Default": Default, "Light": Light, "Classic": Classic, "MC": MC, "MCRetro": MCRetro, "Norton": Norton} {
		v := reflect.ValueOf(p)
		for i := range v.NumField() {
			c, ok := v.Field(i).Interface().(tcell.Color)
			field := v.Type().Field(i).Name
			// DialogOverlay unset means no dimming, which only Classic and
			// Norton (NC shadows its dialogs instead) want; the older palettes
			// always dimmed.
			if field == "DialogOverlay" && (name == "Classic" || name == "Norton") {
				continue
			}
			if ok && c == tcell.ColorDefault &&
				!newerOptional[field] &&
				(name == "MCRetro" || name == "Norton" || !optional[field]) {
				t.Errorf("%s.%s is unset", name, field)
			}
		}
	}
}

func TestOptionalStatusButtonRolesFollowTheLiveFooterColors(t *testing.T) {
	saved := *Active()
	defer SetPalette(saved)
	p := Default
	for _, inheritBg := range []bool{false, true} {
		for _, inheritText := range []bool{false, true} {
			p.StatusBarButtonBg, p.StatusBarButtonText = Default.StatusBarButtonBg, Default.StatusBarButtonText
			if inheritBg {
				p.StatusBarButtonBg = tcell.ColorDefault
			}
			if inheritText {
				p.StatusBarButtonText = tcell.ColorDefault
			}
			for _, value := range []int32{10, 70} {
				p.StatusBar = tcell.NewRGBColor(value, value+5, value+10)
				p.StatusBarText = tcell.NewRGBColor(value+100, value+110, value+120)
				SetPalette(p)
				bg, fg := Default.StatusBarButtonBg, Default.StatusBarButtonText
				if inheritBg {
					bg = p.StatusBar
				}
				if inheritText {
					fg = p.StatusBarText
				}
				if got := StyleStatusBarButton(); got != On(bg, fg) {
					t.Fatal("optional status-action roles did not independently inherit the live footer colors")
				}
			}
		}
	}
}

func TestOptionalMenuRolesFollowLiveLegacyColors(t *testing.T) {
	saved := *Active()
	defer SetPalette(saved)
	custom := Default
	for _, c := range []struct{ text, dim tcell.Color }{
		{tcell.NewRGBColor(210, 220, 230), tcell.NewRGBColor(120, 130, 140)},
		{tcell.NewRGBColor(240, 200, 160), tcell.NewRGBColor(100, 150, 200)},
		{tcell.ColorDefault, tcell.ColorDefault},
	} {
		custom.MenuText, custom.MenuTextDim = c.text, c.dim
		SetPalette(custom)
		for name, st := range map[string]tcell.Style{
			"open bar": StyleMenuBarOpen(),
			"popup":    StylePopupMenu(),
		} {
			if want := On(custom.MenuBar, c.text); st != want {
				t.Errorf("%s fallback = %v, want exact legacy style %v", name, st, want)
			}

		}
		if got, want := StylePopupMenuShortcut(), On(custom.MenuBar, c.dim); got != want {
			t.Errorf("shortcut fallback = %v, want exact legacy style %v", got, want)
		}
	}
}

func TestOptionalHighlightRolesFollowLiveLegacyColors(t *testing.T) {
	saved := *Active()
	defer SetPalette(saved)
	p := Default
	for _, bg := range []tcell.Color{
		tcell.NewRGBColor(10, 20, 30),
		tcell.NewRGBColor(40, 50, 60),
		tcell.ColorDefault,
	} {
		p.GridRowAlt = bg
		SetPalette(p)
		if got, want := StyleEditorCurrentLine(), On(bg, p.Text); got != want {
			t.Errorf("editor fallback=%v, want %v", got, want)
		}

		if got, want := StyleGridInactiveSelected(), On(bg, p.TextHighlight); got != want {
			t.Errorf("inactive selection fallback=%v, want %v", got, want)
		}
	}
}

// Norton Commander's unfocused panel keeps its cursor row in the panel's bright
// cyan. TextHighlight stays white: hosts draw other emphasis with it.
func TestGridInactiveSelectionTextIsItsOwnRole(t *testing.T) {
	saved := *Active()
	defer SetPalette(saved)
	SetPalette(Norton)
	if got := StyleGridInactiveSelected().GetForeground(); got != vgaColors.BrightCyan {
		t.Errorf("Norton inactive selection text = %v, want bright cyan", got)
	}
	if Norton.TextHighlight != vgaColors.White {
		t.Errorf("Norton TextHighlight = %v, want white", Norton.TextHighlight)
	}
	p := Default
	p.GridInactiveSelectionText = tcell.ColorDefault
	p.TextHighlight = tcell.NewRGBColor(1, 2, 3)
	SetPalette(p)
	if got := StyleGridInactiveSelected().GetForeground(); got != p.TextHighlight {
		t.Errorf("unset inactive selection text = %v, want TextHighlight", got)
	}
}

func TestOptionalGridTextFollowsLiveLegacyColors(t *testing.T) {
	saved := *Active()
	defer SetPalette(saved)
	p := Default
	p.GridText, p.GridEmphasisText = tcell.ColorDefault, tcell.ColorDefault
	for _, text := range []tcell.Color{
		tcell.NewRGBColor(210, 220, 230),
		tcell.NewRGBColor(240, 200, 160),
		tcell.ColorDefault,
	} {
		p.Text = text
		SetPalette(p)
		for name, style := range map[string]tcell.Style{
			"row": StyleGridRow(), "alternate": StyleGridRowAlt(), "emphasis": StyleGridEmphasis(),
		} {
			if got := style.GetForeground(); got != text {
				t.Errorf("%s fallback = %v, want live legacy text %v", name, got, text)
			}
		}
	}
	p.Text = tcell.NewRGBColor(210, 220, 230)
	p.GridText = tcell.NewRGBColor(250, 240, 230)
	SetPalette(p)
	for _, style := range []tcell.Style{StyleGridRow(), StyleGridRowAlt(), StyleGridEmphasis()} {
		if style.GetForeground() != p.GridText {
			t.Error("explicit grid text did not override legacy text")
		}
	}
	if StylePanel().GetForeground() != p.Text {
		t.Error("grid text override changed ordinary panel text")
	}
}

func TestGridItemFallbackIsLiveAndIndependentOfEmphasis(t *testing.T) {
	saved := *Active()
	t.Cleanup(func() { SetPalette(saved) })
	text := tcell.NewRGBColor(210, 220, 230)
	grid := tcell.NewRGBColor(250, 240, 230)
	item := tcell.NewRGBColor(180, 190, 200)
	emphasis := tcell.NewRGBColor(150, 255, 100)
	for _, tc := range []struct {
		grid, item, emphasis             tcell.Color
		wantGrid, wantItem, wantEmphasis tcell.Color
	}{
		{grid, item, emphasis, grid, item, emphasis},
		{grid, item, tcell.ColorDefault, grid, item, grid},
		{grid, tcell.ColorDefault, emphasis, grid, grid, emphasis},
		{tcell.ColorDefault, item, tcell.ColorDefault, text, item, text},
		{tcell.ColorDefault, tcell.ColorDefault, tcell.ColorDefault, text, text, text},
	} {
		p := Default
		p.Text, p.GridText, p.GridItemText, p.GridEmphasisText = text, tc.grid, tc.item, tc.emphasis
		SetPalette(p)
		if got, want := StyleGridItem(), On(p.PanelBg, tc.wantItem); got != want {
			t.Errorf("item style = %v, want %v", got, want)
		}
		if StyleGridRow().GetForeground() != tc.wantGrid ||
			StyleGridRowAlt().GetForeground() != tc.wantGrid ||
			StyleGridEmphasis().GetForeground() != tc.wantEmphasis {
			t.Fatal("item text changed ordinary grid or emphasis fallback")
		}
	}
}

// The Classic roles are set on every other built-in palette to what it drew
// before they existed: each new style must equal the older one it replaced.
func TestClassicRolesLeaveOtherPalettesUnchanged(t *testing.T) {
	saved := *Active()
	defer SetPalette(saved)
	for name, p := range map[string]Palette{"Default": Default, "Light": Light, "MC": MC, "MCRetro": MCRetro} {
		SetPalette(p)
		popup := StyleMenuBar()
		if p.PopupMenuText != tcell.ColorDefault {
			popup = On(p.MenuBar, p.PopupMenuText)
		}
		row := StyleGridRowAlt()
		for role, c := range map[string][2]tcell.Style{
			"popup":             {StylePopupMenu(), popup},
			"popup frame":       {StylePopupMenuBorder(), StyleMenuLine()},
			"popup separator":   {StylePopupMenuSeparator(), StyleMenuLine()},
			"popup selected":    {StylePopupMenuSelected(), StyleMenuSelected()},
			"popup disabled":    {StylePopupMenuDisabled(), StyleDisabled()},
			"context":           {StyleContextMenu(), StylePopupMenu()},
			"context shortcut":  {StyleContextMenuShortcut(), StylePopupMenuShortcut()},
			"context frame":     {StyleContextMenuBorder(), StylePopupMenuBorder()},
			"context separator": {StyleContextMenuSeparator(), StylePopupMenuSeparator()},
			"context selected":  {StyleContextMenuSelected(), StylePopupMenuSelected()},
			"context disabled":  {StyleContextMenuDisabled(), StylePopupMenuDisabled()},
			"open title":        {StyleMenuBarOpenTitle(), StyleMenuSelected()},
			"tab well":          {StyleTabWell(), StyleMenuBar()},
			"tab glyph":         {StyleTabWellGlyph(), StyleMenuDim()},
			"last active tab":   {StyleTabLastActive(), StyleTitleInactive()},
			"tab strip":         {StyleTabBar(), StyleMenuBar()},
			"tab strip active":  {StyleTabBarActive(), StyleTitleActive()},
			"inner splitter":    {StyleInnerSplitter(), StyleSplitter()},
			"tree glyph":        {StyleTreeGlyph(StylePanel()), StylePanel()},
			"button disabled":   {StyleButtonDisabled(), On(p.ButtonBg, p.TextDim)},
			"modal disabled":    {StyleDialogButtonDisabled(), On(p.ButtonBg, p.TextDisabled)},
			"tooltip frame":     {StyleCellTooltipBorder(), StyleTooltip()},
			"grid header bars":  {StyleGridHeaderBorder(), On(p.GridHeader, p.GridBorder)},
			"grid header rule":  {StyleGridHeaderRule(), On(p.GridHeader, p.GridBorder)},
			"KPI value":         {StyleKPIValue(), StyleGridSelected()},
			"control bracket":   {StyleControlBracket(StyleDialog()), StyleDialog()},
			"input caret":       {StyleInputCaret(), StyleActiveBlock()},
			"property row":      {StylePropertyRowFocus(), StyleSelected()},
			"title weight":      {StyleTitleWeight(StyleDialog()), StyleDialog().Bold(true)},
			"grid row number":   {StyleGridRowNumber(row), row.Foreground(p.TextDim)},
			"editor margin":     {StyleEditorLineNum(), On(p.EditorBg, p.EditorLineNum)},
			"editor inactive":   {StyleEditorInactiveSelection(), StyleSelected()},
			"system function":   {On(p.EditorBg, p.EditorSystemFunction), On(p.EditorBg, p.EditorKeyword)},
			"operator":          {On(p.EditorBg, p.EditorOperator), On(p.EditorBg, p.Text)},
			"DBCC command name": {On(p.EditorBg, p.EditorBuiltin), On(p.EditorBg, p.Text)},
			"dialog list":       {StyleDialogList(), StyleDialog()},
			"dialog list line":  {StyleDialogListBorder(), StyleDialogLine()},
			"dialog list blur":  {StyleDialogListInactiveSelected(), StyleDialogHighlight()},
			"dialog list focus": {StyleDialogListSelected(), StyleSelected()},
			"check box mark":    {StyleControlMark(StyleDialogAccent()), StyleDialogAccent()},
			"focused mark":      {StyleControlFocusMark(), StyleDialogAccent()},
			"frame":             {StyleBorder(), On(p.PanelBg, p.Border)},
			"focused label":     {StyleControlFocusLabel(), StyleDialogAccent()},
			"combo field":       {StyleDropDownField(p.InputBorder), On(p.DialogBg, p.InputBorder)},
			"combo list":        {StyleDropDownList(), StyleMenuBar()},
			"combo selected":    {StyleDropDownListSelected(), StyleMenuSelected()},
			"panel title":       {StylePanelTitle(true), StyleTitleActive()},
			"panel title blur":  {StylePanelTitle(false), StyleTitleInactive()},
			"active frame":      {StyleActiveBorder(), On(p.PanelBg, p.BorderActive)},
			"scroll thumb":      {StyleScrollThumb(), On(p.BorderActive, p.BorderActive)},
			"splitter":          {StyleSplitter(), On(p.Splitter, p.TextDim)},
			"title blur":        {StyleTitleInactive(), On(p.MenuBar, p.MenuText)},
			"selection":         {StyleSelected(), On(p.TreeSelected, p.SelectedText)},
			"grid selection":    {StyleGridSelected(), On(p.GridSelected, p.SelectedText)},
			"button hint":       {StyleButtonHint(), StyleGridStatus()},
			"grid blur text":    {StyleGridInactiveSelected(), StyleGridInactiveSelected().Foreground(p.TextHighlight)},
		} {
			if c[0] != c[1] {
				t.Errorf("%s %s = %v, want the older %v", name, role, c[0], c[1])
			}
		}
		if r, st := ScrollTrack('░', StyleBorder()); r != '░' || st != StyleBorder() {
			t.Errorf("%s scroll track = %q %v, want the glyph unchanged", name, r, st)
		}
		if _, ok := StyleTreeInactiveSelected(); ok {
			t.Errorf("%s gives the unfocused tree its own selection", name)
		}
		if _, framed := StyleDropDownListBorder(); framed {
			t.Errorf("%s frames the combo list", name)
		}
		if p.MenuBarOpenTitleOnPopup || p.EditorOperatorWordsAsOperators || p.InnerSplitterPlain ||
			p.TabWellFillsRow || p.TreeSelectionLabelOnly || p.ShowGridItemIcons || PanelTitleIsStatic() ||
			p.TabGroupAsTabBar || p.HideOutputLineNumbers || p.GridSelectionKeepsGridlines ||
			p.PopupMenuSeparatorInset {
			t.Errorf("%s turns on a Classic-only flag", name)
		}
	}
}

// The dialog title chip, alert ground, unfocused field, help title, panel
// property form and completion roles came with Norton (Classic re-colours the
// completion popup); every other palette draws them as before.
func TestNortonDialogRolesLeaveOtherPalettesUnchanged(t *testing.T) {
	saved := *Active()
	defer SetPalette(saved)
	for name, p := range map[string]Palette{"Default": Default, "Light": Light, "MC": MC, "MCRetro": MCRetro, "Classic": Classic} {
		SetPalette(p)
		for role, c := range map[string][2]tcell.Style{
			"dialog title":   {StyleDialogTitle(StyleDialog()), On(p.DialogBg, p.DialogTitle)},
			"alert dialog":   {StyleAlertDialog(), StyleDialog()},
			"inactive input": {StyleInputInactive(), StyleInput()},
			"help title":     {StyleTextDialogTitle(), StyleDialogTitle(StyleTextDialog())},
			"pane values":    {StylePropertyPane(), StyleDialog()},
			"pane labels":    {StylePropertyPaneLabel(), StyleDialogDim()},
			"pane section":   {StylePropertyPaneSection(), StyleDialogSection()},
			"pane line":      {StylePropertyPaneLine(), StyleDialogLine()},
		} {
			if c[0] != c[1] {
				t.Errorf("%s %s = %v, want the older %v", name, role, c[0], c[1])
			}
		}
		if name == "Classic" { // SSMS's own white IntelliSense list
			continue
		}
		for role, c := range map[string][2]tcell.Style{
			"completion":          {StyleCompletion(), StyleDialog()},
			"completion detail":   {StyleCompletionDim(), StyleDialogDim()},
			"completion track":    {StyleCompletionLine(), StyleDialogLine()},
			"completion selected": {StyleCompletionSelected(), StyleSelected()},
		} {
			if c[0] != c[1] {
				t.Errorf("%s %s = %v, want the older %v", name, role, c[0], c[1])
			}
		}
	}
}

func TestClassicPopupAndTabRolesUseTheirOwnColours(t *testing.T) {
	saved := *Active()
	defer SetPalette(saved)
	SetPalette(Classic)
	ground := Classic.PopupMenuBg
	if StylePopupMenu().GetBackground() != ground || StylePopupMenuBorder().GetBackground() != ground {
		t.Error("popup rows and frame must share the popup ground, or the frame shows a second edge")
	}
	if StyleMenuBarOpenTitle() != StylePopupMenu() {
		t.Error("the open title must join its dropdown on the popup ground")
	}
	if got := StyleTabWell().GetBackground(); got != Classic.TabWellBg {
		t.Errorf("tab well = %v, want %v", got, Classic.TabWellBg)
	}
	if got := StyleTabLastActive().GetBackground(); got != Classic.TabLastActiveBg {
		t.Errorf("last-active tab = %v, want %v", got, Classic.TabLastActiveBg)
	}
	if StyleBorder().GetBackground() != Classic.FrameBg || StyleActiveBorder().GetBackground() != Classic.FrameBg {
		t.Error("window frames must sit on the navy frame ground")
	}
	if r, st := ScrollTrack('░', StyleBorder()); r != ' ' || st.GetBackground() != Classic.ScrollTrackBg {
		t.Errorf("scroll track = %q on %v, want a blank on %v", r, st.GetBackground(), Classic.ScrollTrackBg)
	}
}

// WithContainerDialog swaps each Container* role in for its twin (Norton's
// cyan container) and restores the palette after; every other palette sets
// each equal to its twin, so they draw as before.
func TestWithContainerDialog(t *testing.T) {
	saved := *Active()
	defer SetPalette(saved)
	var n int
	for f := range reflect.TypeFor[Palette]().Fields() {
		if strings.HasPrefix(f.Name, "Container") {
			n++
		}
	}
	if got := len(containerTwins(&Palette{})); got != n {
		t.Errorf("containerTwins pairs %d roles, Palette has %d Container* fields", got, n)
	}
	for name, p := range map[string]Palette{"Default": Default, "Light": Light, "Classic": Classic, "MC": MC, "MCRetro": MCRetro} {
		for _, tw := range containerTwins(&p) {
			if *tw.role != *tw.container {
				t.Errorf("%s: a Container* role is %v, its twin %v", name, *tw.container, *tw.role)
			}
		}
	}
	SetPalette(Norton)
	WithContainerDialog(func() {
		ground := StyleDialog().GetBackground()
		if ground != Norton.MenuBar {
			t.Errorf("dialog ground = %v, want the menu's %v", ground, Norton.MenuBar)
		}
		if got := Active().DialogTitle; got != ground {
			t.Errorf("title text = %v, want the ground's %v on its white chip", got, ground)
		}
		if got := StyleInputInactive().GetBackground(); got != ground {
			t.Errorf("inactive field ground = %v, want %v", got, ground)
		}
		if got := StyleInput().GetBackground(); got != Norton.InputBg {
			t.Errorf("focused field ground = %v, want %v", got, Norton.InputBg)
		}
		if got := StyleDialogListInactiveSelected().GetBackground(); got == ground {
			t.Errorf("an unfocused list's bar is %v, lost on the ground", got)
		}
		if got := StyleDropDownList().GetBackground(); got == ground {
			t.Errorf("an open drop-down is %v, lost on the ground", got)
		}
		if got := StyleTabBar().GetBackground(); got == ground {
			t.Errorf("a tab strip is %v, lost on the ground", got)
		}
		if got, bar := StyleTabBarActive().GetBackground(), StyleTabBar().GetBackground(); got == ground || got == bar {
			t.Errorf("the active tab is %v, lost on the ground %v or strip %v", got, ground, bar)
		}
	})
	if !reflect.DeepEqual(*Active(), Norton) {
		t.Error("WithContainerDialog did not restore the palette")
	}
}
