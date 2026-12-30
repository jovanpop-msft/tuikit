package theme

import "github.com/gdamore/tcell/v3"

// Palette holds every named colour used by tuikit.
//
// Optional roles: a colour whose doc names a fallback may be left unset
// (ColorDefault), and the role named is drawn instead, so a palette predating
// it draws unchanged; a bool flag's zero value keeps the original behaviour.
// The built-in palettes other than Classic set most such roles to what they
// drew before the role existed.
type Palette struct {
	// Backgrounds
	Background    tcell.Color
	MenuBar       tcell.Color
	StatusBar     tcell.Color
	PanelBg       tcell.Color
	Border        tcell.Color
	BorderActive  tcell.Color
	Splitter      tcell.Color
	SplitterHover tcell.Color
	// StatusBarText is text on the footer base, independent of accent selections.
	StatusBarText tcell.Color
	// StatusBarButtonBg/Text are a status-bar action. Fallbacks:
	// StatusBar/StatusBarText.
	StatusBarButtonBg   tcell.Color
	StatusBarButtonText tcell.Color
	// Optional decorative prefix for an application's footer spacer row.
	StatusBarSpacerPrefix string
	// BackgroundText is text on the screen ground (StyleDefault). Fallback: Text.
	BackgroundText tcell.Color
	// ContentBg/ContentText are panes that draw content straight on the screen
	// ground (info pane, picture viewer, XEvent details; StyleContent), so a
	// palette can keep the ground behind windows dark and content light.
	// Fallbacks: Background, Text.
	ContentBg   tcell.Color
	ContentText tcell.Color
	// FrameBg is the ground of window frame cells (StyleBorder,
	// StyleActiveBorder): panel and tool-window borders and the junctions
	// between them. SSMS 2012 draws its windows on the navy environment
	// background. Fallback: PanelBg.
	FrameBg tcell.Color
	// BorderActiveLine is the focused frame's lines, when the active caption
	// colour is too pale to draw a line on PanelBg. Fallback: BorderActive.
	BorderActiveLine tcell.Color
	// ScrollThumbBg is a scrollbar thumb. Fallback: BorderActive.
	ScrollThumbBg tcell.Color
	// ScrollTrackBg makes scrollbar tracks, and the corner cell between two
	// scrollbars, a solid ground in this colour. Optional: unset keeps the
	// drawn track glyph (░, │, ─).
	ScrollTrackBg tcell.Color
	// SplitterText is a splitter's label on Splitter. Fallback: TextDim.
	SplitterText tcell.Color
	// InnerSplitterBg/Text are a Splitter marked SetInner: the bar between two
	// panes of one window (a query editor and its results), not the gap
	// between tool windows. Fallback: StyleSplitter.
	InnerSplitterBg   tcell.Color
	InnerSplitterText tcell.Color
	// InnerSplitterPlain draws an inner splitter (Splitter.SetInner) as a bare
	// rule, without its label, until it is focused or dragged: SSMS's
	// editor/results bar blends into the results tab strip.
	InnerSplitterPlain bool
	// TitleInactiveBg/Text are an unfocused title bar. Fallbacks:
	// MenuBar/MenuText.
	TitleInactiveBg   tcell.Color
	TitleInactiveText tcell.Color
	// TitlesPlain draws active titles, tabs, grid column headers, dialog titles
	// and dialog section headings in regular weight, not bold (Visual Studio
	// 2010 captions, SSMS grid headers and Windows dialogs). StyleTitleWeight
	// applies it to a host's own heading.
	TitlesPlain bool
	// InfoBarBg/Text make a panel's own title row (core.DrawTitleBar, a
	// controls.HeaderBar in Title mode) a static information bar, as SSMS's
	// Object Explorer Details path bar, rather than a caption following focus;
	// its action button draws plain. Optional: an unset InfoBarBg keeps
	// StyleTitleActive and StyleTitleInactive. InfoBarText falls back to Text.
	InfoBarBg   tcell.Color
	InfoBarText tcell.Color

	// Text
	Text          tcell.Color
	TextDim       tcell.Color
	TextHighlight tcell.Color
	TextDisabled  tcell.Color
	// SelectedText is text on the active block (BorderActive: the focused
	// caption, the active tab, the caret). Not TextHighlight, which also
	// emphasises text on panel and dialog grounds: in a light theme the two
	// need opposite lightness.
	SelectedText tcell.Color
	// SelectedRowText is text on a selection ground (TreeSelected,
	// GridSelected), when it must differ from text on the active block.
	// Fallback: SelectedText.
	SelectedRowText tcell.Color

	// Tree
	// TreeSelected is the shared selection ground used by StyleSelected.
	TreeSelected tcell.Color
	TreeHover    tcell.Color
	// TreeSelectedBg and TreeSelectedText are the tree-only selection pair,
	// independent of the shared selection colours.
	// Unset colours inherit TreeSelected/SelectedText for existing custom palettes.
	TreeSelectedBg   tcell.Color
	TreeSelectedText tcell.Color
	// TreeCurrentText is a tree row marked current (TreeNode.Emphasis), bold on
	// PanelBg. Its own role, not TextHighlight: in Default, white beside the
	// 220-gray rows barely stood out, while Light and the mc themes keep their
	// TextHighlight.
	TreeCurrentText tcell.Color
	// TreeCurrentSelectedBg and TreeCurrentSelectedText are the current row's
	// selection pair: yellow on a blue dark enough to keep it readable.
	TreeCurrentSelectedBg   tcell.Color
	TreeCurrentSelectedText tcell.Color
	// TreeInactiveSelectedBg/Text are a tree's selected row while unfocused.
	// An unset TreeInactiveSelectedBg keeps the focused colours, or no
	// highlight under SetHideInactiveSelection; TreeInactiveSelectedText falls
	// back to Text.
	TreeInactiveSelectedBg   tcell.Color
	TreeInactiveSelectedText tcell.Color
	// TreeGlyphText is a TreeView's expander and connector lines on an
	// unselected row. Fallback: the row's text.
	TreeGlyphText tcell.Color
	// TreeSelectionLabelOnly fills only a selected TreeView row's icon and
	// label: its indent and expander stay on the panel ground in TreeGlyphText.
	TreeSelectionLabelOnly bool
	// TreeCaptionBar draws a TreeView's title as a full-width caption bar in
	// StyleTitleActive/StyleTitleInactive (the Visual Studio 2010 tool-window
	// caption), not as bold text on the frame.
	TreeCaptionBar bool
	// TreeCaptionBg/Text are a TreeView's bold title on its frame while the
	// tree does not have focus, TreeCaptionActiveBg/Text while it does: NC's
	// panel path, a bright cyan chip on the active panel. TreeCaptionBar
	// replaces all four. Fallbacks: PanelBg/TextHighlight.
	TreeCaptionBg         tcell.Color
	TreeCaptionText       tcell.Color
	TreeCaptionActiveBg   tcell.Color
	TreeCaptionActiveText tcell.Color

	// Menu
	MenuSelected tcell.Color
	MenuHover    tcell.Color
	// MenuSelectedText is text on MenuSelected: the highlighted menu row, a
	// hovered toolbar button, Activity Monitor's selected tab.
	MenuSelectedText tcell.Color
	// MenuText, MenuTextDim and MenuLine are text, hints and rules on a MenuBar
	// ground — menus, toolbars, tab strips and panel title bars. Not Text: in
	// the mc themes the bars are cyan while panels are blue, and one
	// foreground cannot read on both.
	MenuText    tcell.Color
	MenuTextDim tcell.Color
	MenuLine    tcell.Color
	// MenuBarOpenText, PopupMenuText and PopupMenuShortcutText are the open
	// menu title, a popup row and its shortcut. Fallbacks: MenuText, MenuText,
	// MenuTextDim. Selected and disabled styles keep their own roles.
	MenuBarOpenText       tcell.Color
	PopupMenuText         tcell.Color
	PopupMenuShortcutText tcell.Color
	// MenuTextHighlight is an emphasised word on a MenuBar ground (the
	// dashboard header's instance name). Not a chart colour: mc's cyan bar
	// leaves only its black readable in the Tango colours, so StyleMenuBarEmphasis
	// adds bold to set the word apart there.
	MenuTextHighlight tcell.Color
	// PopupMenuBg, PopupMenuBorder, PopupMenuSeparator, PopupMenuSelectedBg and
	// PopupMenuDisabledText are a popup or context menu's ground, frame,
	// separator rules, highlighted row and disabled items. Fallbacks: MenuBar,
	// MenuLine, MenuLine, MenuSelected, TextDisabled.
	PopupMenuBg           tcell.Color
	PopupMenuBorder       tcell.Color
	PopupMenuSeparator    tcell.Color
	PopupMenuSelectedBg   tcell.Color
	PopupMenuDisabledText tcell.Color
	// PopupMenuSeparatorInset draws a popup's separator rule inset between
	// the frame's sides, in PopupMenuSeparator only, rather than joined to the
	// frame by ├ ┤ junctions in PopupMenuBorder.
	PopupMenuSeparatorInset bool
	// MenuBarOpenTitleOnPopup draws the open menu's title on the popup ground,
	// joined to its dropdown, instead of in the MenuSelected highlight.
	MenuBarOpenTitleOnPopup bool
	// ContextMenuBg, ContextMenuText, ContextMenuShortcutText,
	// ContextMenuBorder, ContextMenuSeparator, ContextMenuSelectedBg,
	// ContextMenuSelectedText and ContextMenuDisabledText are the PopupMenu
	// roles of a right-click menu and its submenus (ContextMenu.MarkContext):
	// SSMS 2012 draws those as flat WinForms menus beside its gradient
	// command-bar menus, NC frames its floating menus in white. Fallbacks: the
	// matching StylePopupMenu* colour.
	ContextMenuBg           tcell.Color
	ContextMenuText         tcell.Color
	ContextMenuShortcutText tcell.Color
	ContextMenuBorder       tcell.Color
	ContextMenuSeparator    tcell.Color
	ContextMenuSelectedBg   tcell.Color
	ContextMenuSelectedText tcell.Color
	ContextMenuDisabledText tcell.Color

	// Tabs
	// TabWellBg, TabWellText and TabWellGlyph are a PanelManager's tab
	// strip behind its inactive tabs, their labels and their close and drop-down
	// glyphs. Fallbacks: MenuBar, MenuText, MenuTextDim.
	TabWellBg    tcell.Color
	TabWellText  tcell.Color
	TabWellGlyph tcell.Color
	// TabWellFillsRow paints a framed PanelManager's whole tab row in
	// TabWellBg, so the gaps between and after the tabs are the well rather
	// than the frame's top edge.
	TabWellFillsRow bool
	// TabLastActiveBg/Text are the selected tab of a framed PanelManager that
	// does not have focus. Fallback: StyleTitleInactive.
	TabLastActiveBg   tcell.Color
	TabLastActiveText tcell.Color
	// TabBarBg/Text and TabBarActiveBg/Text are a TabBar (a TabGroup's
	// tabs, e.g. a query's Results/Messages) and its selected tab. Fallbacks:
	// MenuBar/MenuText and StyleTitleActive.
	TabBarBg         tcell.Color
	TabBarText       tcell.Color
	TabBarActiveBg   tcell.Color
	TabBarActiveText tcell.Color
	// TabGroupAsTabBar draws a TabGroup under a title header (Activity
	// Monitor's sections) as a TabBar of its own, Results/Messages style: the
	// strip, its tool cells and its selected tab in the TabBar roles rather
	// than the chart-section ground and the focus-following title styles.
	TabGroupAsTabBar bool

	// Grid
	// GridText is ordinary grid text; unset inherits Text.
	GridText     tcell.Color
	GridHeader   tcell.Color
	GridRowAlt   tcell.Color
	GridSelected tcell.Color
	GridBorder   tcell.Color
	// GridItemText is optional, host-applied item text; unset inherits GridText/Text.
	GridItemText tcell.Color
	// GridEmphasisText is static emphasis for host-marked data cells.
	// Unset inherits GridText/Text; selection and NULL keep their own foregrounds.
	GridEmphasisText tcell.Color
	// GridInactiveSelectionBg is optional; unset inherits GridRowAlt.
	GridInactiveSelectionBg tcell.Color
	// GridInactiveSelectionText is the text on it. Fallback: TextHighlight.
	GridInactiveSelectionText tcell.Color
	// GridVerticalSeparatorRune is optional; zero or invalid glyphs use ASCII '|'.
	GridVerticalSeparatorRune rune
	// GridHeaderJunctionRune joins column bars to the line below headings.
	// Zero or invalid glyphs keep the plain horizontal line.
	GridHeaderJunctionRune rune
	// Host-applied outer-edge defaults; separators between columns are unchanged.
	ShowGridLeadingSeparator  bool
	ShowGridTrailingSeparator bool
	// GridShowParentRow replaces the separator in grids with OnParentClick.
	GridShowParentRow bool
	// ToolCellsAsTabs draws ToolRow cells like TabBar tabs: an ordinary cell on
	// the menu-bar ground, the selected one in the active-tab style. For
	// palettes whose tooltip ground equals the active tab's (mc's light grey),
	// where a selected cell could not reuse it.
	ToolCellsAsTabs bool
	// GridFolderPrefix is display-only decoration for host-identified folders.
	// Empty leaves folder names unchanged.
	GridFolderPrefix string
	// GridHeaderText is column-heading text on GridHeader.
	GridHeaderText tcell.Color
	// GridStatusBg and GridStatusText are the results grids' status line, SSMS's
	// yellow execution status bar; the fallback for ButtonHintBg/Text.
	GridStatusBg   tcell.Color
	GridStatusText tcell.Color
	// GridHeaderBorder is the column bars beside a grid's headings. Fallback:
	// GridBorder.
	GridHeaderBorder tcell.Color
	// GridHeaderRule is the rule under a grid's headings and its junctions with
	// the column bars. Fallback: GridHeaderBorder.
	GridHeaderRule tcell.Color
	// GridRowNumberText is a grid's row-number column on an unselected row.
	// Fallback: TextDim.
	GridRowNumberText tcell.Color
	// GridRowNumberBg is the row-number column's ground. Optional: unset keeps
	// each row's own ground.
	GridRowNumberBg tcell.Color
	// GridSelectionKeepsText draws a selected row's number and its NULL cells
	// in the selection's text colour instead of TextDim.
	GridSelectionKeepsText bool
	// GridSelectionKeepsGridlines draws the column separators beside a
	// selected cell as gridlines, rather than in the selection's colours.
	GridSelectionKeepsGridlines bool
	// GridNullText is a NULL cell's text (StyleGridNull); a selected NULL
	// keeps the selection's text under GridSelectionKeepsText. Fallback:
	// TextDim. GridNullBg is an unselected NULL cell's ground, SSMS's pale
	// yellow; unset keeps the row's own ground.
	GridNullText tcell.Color
	GridNullBg   tcell.Color

	// Editor
	EditorBg      tcell.Color
	EditorCursor  tcell.Color
	EditorKeyword tcell.Color
	EditorString  tcell.Color
	EditorComment tcell.Color
	EditorNumber  tcell.Color
	EditorLineNum tcell.Color
	// EditorCurrentLineBg is optional; unset inherits GridRowAlt.
	EditorCurrentLineBg tcell.Color
	// EditorMatch backs every find/replace hit except the current one, which
	// wears the selection colour; the two must stay distinguishable.
	EditorMatch tcell.Color
	// EditorMatchText is text on EditorMatch.
	EditorMatchText tcell.Color
	// EditorPairBg and EditorPairText are the token at the caret and its partner
	// (editor.SetPairFinder). Optional: an unset ground swaps EditorBg and Text,
	// an unset text on a set ground is Text.
	EditorPairBg   tcell.Color
	EditorPairText tcell.Color
	// EditorOperator is punctuation and operators in the T-SQL highlighter;
	// EditorBuiltin is the command name after DBCC; EditorSystemObject is a
	// system catalog object (sys.objects, INFORMATION_SCHEMA.TABLES). Equal to
	// Text leaves those tokens uncoloured.
	EditorOperator     tcell.Color
	EditorBuiltin      tcell.Color
	EditorSystemObject tcell.Color
	// EditorStoredProc is a system stored procedure (sp_who, xp_cmdshell);
	// equal to Text leaves it uncoloured.
	EditorStoredProc tcell.Color
	// EditorSystemFunction is a built-in function or @@variable name in the
	// T-SQL highlighter. Fallback: EditorKeyword.
	EditorSystemFunction tcell.Color
	// EditorLineNumBg is the editor's line-number gutter. Fallback: EditorBg.
	EditorLineNumBg tcell.Color
	// EditorInactiveSelectionBg/Text are the editor's selection while it does
	// not have focus. Fallback: StyleSelected.
	EditorInactiveSelectionBg   tcell.Color
	EditorInactiveSelectionText tcell.Color

	// Dialog
	DialogBg     tcell.Color
	DialogBorder tcell.Color
	DialogTitle  tcell.Color
	// DialogTitleBg is the ground of a modal's title, set into its top
	// border: NC's white title chip. Fallback: the dialog's own ground.
	DialogTitleBg tcell.Color
	// DialogOverlay is what DimBehindPopup fades the screen toward behind a
	// modal; ColorDefault leaves the screen undimmed, as Windows does.
	DialogOverlay tcell.Color
	// The Dialog* foregrounds are their unprefixed namesakes (Text, TextDim,
	// TextHighlight, Border, BorderActive, Error, Warning) on a DialogBg ground.
	// The mc themes pair blue panels with light-grey dialogs, so every
	// panel foreground needs a dialog twin; Dark and Light set them equal except
	// where that reads below 4.5:1 on DialogBg.
	DialogText          tcell.Color
	DialogTextDim       tcell.Color
	DialogTextHighlight tcell.Color
	DialogLine          tcell.Color
	DialogAccent        tcell.Color
	DialogError         tcell.Color
	DialogWarning       tcell.Color
	// DialogSectionText is a section heading over a rule
	// (dialogs.DrawSectionHeading): NC's yellow group heading. Fallback:
	// DialogText.
	DialogSectionText tcell.Color
	// AlertDialogBg/Text are an AlertDialog's ground and message: NC's red
	// error box. Its frame, separator and buttons keep their Dialog* and
	// Button* colours. Fallbacks: DialogBg/DialogText.
	AlertDialogBg   tcell.Color
	AlertDialogText tcell.Color
	// AlertDialogTitleText is an AlertDialog's title on DialogTitleBg: NC's
	// red on white. Fallback: DialogTitle.
	AlertDialogTitleText tcell.Color
	// TextDialogBg/Text/Heading/Border are a TextDialog's (the help screen's)
	// ground, body, heading lines and frame: NC's black on cyan help with
	// white headings. Its title chip, scrollbar and buttons keep their Dialog*
	// and Button* colours. Fallbacks: DialogBg, DialogText, DialogAccent,
	// DialogBorder.
	TextDialogBg      tcell.Color
	TextDialogText    tcell.Color
	TextDialogHeading tcell.Color
	TextDialogBorder  tcell.Color
	// TextDialogTitleBg/Text are a TextDialog's title chip: NC's cyan on
	// black help title. Fallbacks: DialogTitleBg (else the ground) and
	// DialogTitle.
	TextDialogTitleBg   tcell.Color
	TextDialogTitleText tcell.Color
	// Container<Role> stands in for <Role> while a container dialog
	// (dialogs.ModalDialog.SetContainer) draws, under WithContainerDialog:
	// NC draws a dialog that opens others in cyan, so a grey one opened over
	// it stands out. Every palette but Norton sets each equal to its <Role>.
	ContainerDialogBg                     tcell.Color
	ContainerDialogTitle                  tcell.Color
	ContainerDialogTitleBg                tcell.Color
	ContainerInputInactiveBg              tcell.Color
	ContainerDropDownFieldBg              tcell.Color
	ContainerDropDownListBg               tcell.Color
	ContainerDropDownListText             tcell.Color
	ContainerDialogListBg                 tcell.Color
	ContainerDialogListInactiveSelectedBg tcell.Color
	ContainerTabBarBg                     tcell.Color
	// DialogListBg is the ground of a dialog's list box (a property sheet's
	// page list): SSMS draws its dialog lists white on the grey dialog.
	// Fallback: DialogBg.
	DialogListBg tcell.Color
	// DialogListBorder colours the line beside a dialog's list box (the page
	// list's divider). Fallback: DialogLine.
	DialogListBorder tcell.Color
	// DialogListInactiveSelectedBg/Text are a dialog list's selected row while
	// the list does not have focus. Fallback: DialogBg / DialogTextHighlight.
	DialogListInactiveSelectedBg   tcell.Color
	DialogListInactiveSelectedText tcell.Color
	// DialogListSelectedBg/Text are a dialog list's selected row while the
	// list has focus (a page list, a file dialog's list, a list dialog):
	// Norton Commander draws it red on yellow, like a focused button.
	// Fallback: StyleSelected.
	DialogListSelectedBg   tcell.Color
	DialogListSelectedText tcell.Color
	// PropertyRowFocusBg/Text are a focused read-only property-sheet row
	// (label, value or mark drawn flat). Fallback: StyleSelected.
	PropertyRowFocusBg   tcell.Color
	PropertyRowFocusText tcell.Color
	// PropertyPaneBg, PropertyLabelText and PropertyValueText are a read-only
	// property form drawn in a panel rather than a dialog (propsheet
	// Form.SetPane: the Object Explorer Details summary, a plan operator's
	// details): NC's info panel, bright cyan labels and yellow values on
	// blue. Fallbacks: DialogBg, DialogTextDim, DialogText.
	PropertyPaneBg    tcell.Color
	PropertyLabelText tcell.Color
	PropertyValueText tcell.Color
	// CompletionBg/Text are the editor's completion popup ground and items,
	// CompletionSelectedBg/Text its highlighted item: SSMS's white
	// IntelliSense list with a pale gold selection. Fallbacks: DialogBg,
	// DialogText, TreeSelected, SelectedRowText.
	CompletionBg           tcell.Color
	CompletionText         tcell.Color
	CompletionSelectedBg   tcell.Color
	CompletionSelectedText tcell.Color

	// Button
	ButtonBg     tcell.Color
	ButtonFg     tcell.Color
	ButtonActive tcell.Color
	ButtonHover  tcell.Color
	// ButtonActiveText is a focused button's label on ButtonActive.
	ButtonActiveText tcell.Color
	// ButtonDisabledText is a disabled button's label outside a modal dialog's
	// button row. Fallback: TextDim.
	ButtonDisabledText tcell.Color
	// DialogButtonDisabledText is a disabled button's label in a modal
	// dialog's own button row (ModalDialog.DrawButtonsGated, or a ButtonGroup
	// with ButtonStyleModal). Fallback: TextDisabled.
	DialogButtonDisabledText tcell.Color
	// ButtonHintBg/Text are the one-line hint of a toolbar or title button.
	// Fallbacks: GridStatusBg/GridStatusText.
	ButtonHintBg   tcell.Color
	ButtonHintText tcell.Color

	// Input — text fields, check boxes, radio options and drop-downs
	InputBg      tcell.Color
	InputFg      tcell.Color
	InputBorder  tcell.Color
	InputFocused tcell.Color
	// InputInactiveBg/Text are a dialog's text field or closed drop-down while
	// it does not have focus: NC's grey field. Fallbacks: InputBg/InputFg.
	InputInactiveBg   tcell.Color
	InputInactiveText tcell.Color
	// ToolbarInputBg/Fg are a text field hosted on a toolbar row
	// (InputField.SetOnToolbar), where InputBg can equal MenuBar (mc's cyan).
	// Fallbacks: InputBg/InputFg.
	ToolbarInputBg tcell.Color
	ToolbarInputFg tcell.Color
	// InputCaretBg/Text are a focused text field's caret cell. Fallback:
	// StyleActiveBlock.
	InputCaretBg   tcell.Color
	InputCaretText tcell.Color
	// ControlBracket is an enabled, unfocused check box's or radio option's
	// brackets. Fallback: the control's own style.
	ControlBracket tcell.Color
	// ControlMarkBg is the ground of a check box's or radio option's mark
	// cell, between its brackets; when set, the mark is DialogText on it,
	// focused or not. Optional: unset draws the mark in the control's style.
	ControlMarkBg tcell.Color
	// ControlFocusMark is a focused check box's or radio option's brackets,
	// and its mark when ControlMarkBg is unset: the focus colour shared with
	// text boxes and drop-downs. Fallback: DialogAccent.
	ControlFocusMark tcell.Color
	// ControlFocusLabel is a focused check box's or radio option's label; its
	// brackets use ControlFocusMark. Fallback: DialogAccent.
	ControlFocusLabel tcell.Color
	// DropDownFieldBg is the ground of a closed DropDown's brackets and arrow.
	// Fallback: DialogBg.
	DropDownFieldBg tcell.Color
	// DropDownListBg/Text and DropDownListSelectedBg/Text are an open
	// DropDown's item list and its highlighted item. Fallbacks: MenuBar/MenuText
	// and MenuSelected/MenuSelectedText.
	DropDownListBg           tcell.Color
	DropDownListText         tcell.Color
	DropDownListSelectedBg   tcell.Color
	DropDownListSelectedText tcell.Color
	// DropDownListBorder frames an open DropDown's list: a line down each side
	// and across its far end. Optional: unset draws no frame.
	DropDownListBorder tcell.Color

	// Tooltip — chart pointer popups and toolbar buttons share this scheme, so
	// a control and the box it produces read as one surface.
	TooltipBg tcell.Color
	TooltipFg tcell.Color
	// TooltipBorder is the chart readout's frame.
	TooltipBorder tcell.Color
	// CellTooltipBorder is the box drawn around a grid cell or form field
	// tooltip. Fallback: TooltipFg.
	CellTooltipBorder tcell.Color

	// Status
	Success tcell.Color
	Error   tcell.Color
	Warning tcell.Color
	Info    tcell.Color
	// AlertBg and AlertText are a shout on a ground of its own: the results
	// status line's truncation alert. Not Error, which is a foreground on panel
	// grounds: VGA's bright red is too light under white, so the mc themes use
	// mc's own error pair, white on dark red.
	AlertBg   tcell.Color
	AlertText tcell.Color

	// Chart — the tuikit/charts series palette. These are roles, not metrics:
	// the app maps each metric to a role once, so a series keeps its colour
	// across refreshes and dashboards.
	//
	// ChartPlotBg sets the plot apart from PanelBg (darker in Default, a
	// recessed well; white in Light); a stacked column's partial top cell blends
	// against it, so it must differ from the series colours.
	//
	// ChartSectionBg backs section title strips; it contrasts with panel and
	// grid-header backgrounds so strips divide the chart wall.
	ChartCyan      tcell.Color
	ChartGreen     tcell.Color
	ChartYellow    tcell.Color
	ChartBlue      tcell.Color
	ChartRed       tcell.Color
	ChartPurple    tcell.Color
	ChartNeutral   tcell.Color
	ChartGrid      tcell.Color
	ChartAxis      tcell.Color
	ChartPlotBg    tcell.Color
	ChartSectionBg tcell.Color
	// ChartSectionText is neutral text on ChartSectionBg; menu hint colours
	// are only guaranteed readable on MenuBar.
	ChartSectionText tcell.Color
	// ChartHeading is a chart's title and its section strip's text, on PanelBg
	// and ChartSectionBg. Not ChartCyan: a series colour bright enough to plot
	// on Light's white well is too pale to read as text there.
	ChartHeading tcell.Color
	// KPIValueBg/Text are a KPI tile's value chip. Fallbacks: GridSelected and
	// the selection's text (SelectedRowText, else SelectedText).
	KPIValueBg   tcell.Color
	KPIValueText tcell.Color

	// Host hints — tuikit does not read these; hosts may. Each asks a host to
	// draw its own content the way the palette's look expects.
	//
	// EditorKeywordPlain: SQL keywords in regular weight, not bold.
	EditorKeywordPlain bool
	// EditorOperatorWordsAsOperators: the T-SQL operator words (AND, OR, NOT,
	// IN, LIKE, JOIN, ...) in EditorOperator, as SSMS does, not as keywords.
	EditorOperatorWordsAsOperators bool
	// ShowGridItemIcons: grids listing catalog objects draw each item's icon
	// before its name, as SSMS 2012's Object Explorer Details does.
	ShowGridItemIcons bool
	// HideOutputLineNumbers: read-only output text (a query's Messages)
	// without a line-number gutter.
	HideOutputLineNumbers bool
}

// Default is the built-in SSMS dark theme.
var Default = Palette{
	Background:          tcell.NewRGBColor(30, 30, 30),
	MenuBar:             tcell.NewRGBColor(45, 45, 48),
	StatusBar:           tcell.NewRGBColor(30, 30, 30),
	PanelBg:             tcell.NewRGBColor(37, 37, 38),
	Border:              tcell.NewRGBColor(63, 63, 70),
	BorderActive:        tcell.NewRGBColor(0, 122, 204),
	Splitter:            tcell.NewRGBColor(63, 63, 70),
	SplitterHover:       tcell.NewRGBColor(0, 122, 204),
	StatusBarText:       tcell.NewRGBColor(220, 220, 220),
	StatusBarButtonBg:   tcell.NewRGBColor(191, 191, 191),
	StatusBarButtonText: tcell.NewRGBColor(30, 30, 30),

	Text:          tcell.NewRGBColor(220, 220, 220),
	TextDim:       tcell.NewRGBColor(150, 150, 150),
	TextHighlight: tcell.NewRGBColor(255, 255, 255),
	TextDisabled:  tcell.NewRGBColor(100, 100, 100),
	SelectedText:  tcell.NewRGBColor(255, 255, 255),

	TreeSelected:     tcell.NewRGBColor(0, 122, 204),
	TreeHover:        tcell.NewRGBColor(62, 62, 64),
	TreeSelectedBg:   tcell.NewRGBColor(0, 122, 204),
	TreeSelectedText: tcell.NewRGBColor(255, 255, 255),
	// Bright yellow: the ChartHeading teal did not stand out enough.
	TreeCurrentText: tcell.NewRGBColor(255, 255, 0),
	// Yellow needs a slightly darker blue than ordinary white selection text.
	TreeCurrentSelectedBg:   tcell.NewRGBColor(0, 114, 191),
	TreeCurrentSelectedText: tcell.NewRGBColor(255, 255, 0),
	TreeCaptionBg:           tcell.NewRGBColor(37, 37, 38),    // PanelBg
	TreeCaptionText:         tcell.NewRGBColor(255, 255, 255), // TextHighlight
	TreeCaptionActiveBg:     tcell.NewRGBColor(37, 37, 38),
	TreeCaptionActiveText:   tcell.NewRGBColor(255, 255, 255),

	MenuSelected:      tcell.NewRGBColor(0, 122, 204),
	MenuHover:         tcell.NewRGBColor(62, 62, 64),
	MenuSelectedText:  tcell.NewRGBColor(255, 255, 255),
	MenuText:          tcell.NewRGBColor(220, 220, 220),
	MenuTextDim:       tcell.NewRGBColor(150, 150, 150),
	MenuLine:          tcell.NewRGBColor(63, 63, 70),
	MenuTextHighlight: tcell.NewRGBColor(78, 205, 196),

	GridHeader:                tcell.NewRGBColor(45, 45, 48),
	GridRowAlt:                tcell.NewRGBColor(40, 40, 42),
	GridSelected:              tcell.NewRGBColor(0, 86, 153),
	GridBorder:                tcell.NewRGBColor(63, 63, 70),
	GridNullText:              tcell.NewRGBColor(150, 150, 150), // TextDim
	GridNullBg:                tcell.ColorDefault,               // the row's ground
	GridEmphasisText:          tcell.NewRGBColor(220, 220, 220),
	GridInactiveSelectionText: tcell.NewRGBColor(255, 255, 255), // TextHighlight
	GridHeaderText:            tcell.NewRGBColor(220, 220, 220),
	GridStatusBg:              tcell.NewRGBColor(255, 255, 224),
	GridStatusText:            tcell.NewRGBColor(0, 0, 0),
	GridHeaderJunctionRune:    '┼',
	ShowGridLeadingSeparator:  true,
	ShowGridTrailingSeparator: true,

	EditorBg:           tcell.NewRGBColor(30, 30, 30),
	EditorCursor:       tcell.NewRGBColor(220, 220, 220),
	EditorKeyword:      tcell.NewRGBColor(86, 156, 214),
	EditorString:       tcell.NewRGBColor(206, 145, 120),
	EditorComment:      tcell.NewRGBColor(106, 153, 85),
	EditorNumber:       tcell.NewRGBColor(181, 206, 168),
	EditorLineNum:      tcell.NewRGBColor(100, 100, 100),
	EditorMatch:        tcell.NewRGBColor(88, 76, 22),
	EditorMatchText:    tcell.NewRGBColor(255, 255, 255),
	EditorPairBg:       tcell.NewRGBColor(82, 82, 88),
	EditorPairText:     tcell.NewRGBColor(255, 255, 255),
	EditorOperator:     tcell.NewRGBColor(220, 220, 220), // Text: operators were uncoloured
	EditorBuiltin:      tcell.NewRGBColor(220, 220, 220), // Text
	EditorSystemObject: tcell.NewRGBColor(106, 153, 85),  // EditorComment's green, as SSMS pairs them
	EditorStoredProc:   tcell.NewRGBColor(220, 220, 220), // Text

	DialogBg:            tcell.NewRGBColor(45, 45, 48),
	DialogBorder:        tcell.NewRGBColor(0, 122, 204),
	DialogTitle:         tcell.NewRGBColor(255, 255, 255),
	DialogTitleBg:       tcell.NewRGBColor(45, 45, 48),
	DialogOverlay:       tcell.NewRGBColor(0, 0, 0),
	DialogText:          tcell.NewRGBColor(220, 220, 220),
	DialogTextDim:       tcell.NewRGBColor(150, 150, 150),
	DialogTextHighlight: tcell.NewRGBColor(255, 255, 255),
	DialogLine:          tcell.NewRGBColor(63, 63, 70),
	DialogAccent:        tcell.NewRGBColor(86, 156, 214),  // the keyword blue; 0,122,204 read 3.0:1 here
	DialogError:         tcell.NewRGBColor(244, 135, 113), // VS Code dark errorForeground; 220,50,50 read 3.0:1
	DialogWarning:       tcell.NewRGBColor(220, 180, 50),
	DialogSectionText:   tcell.NewRGBColor(220, 220, 220), // DialogText
	AlertDialogBg:       tcell.NewRGBColor(45, 45, 48),
	AlertDialogText:     tcell.NewRGBColor(220, 220, 220),
	// The Dialog* colours they fell back to.
	AlertDialogTitleText: tcell.NewRGBColor(255, 255, 255),
	TextDialogBg:         tcell.NewRGBColor(45, 45, 48),
	TextDialogText:       tcell.NewRGBColor(220, 220, 220),
	TextDialogHeading:    tcell.NewRGBColor(86, 156, 214),
	TextDialogBorder:     tcell.NewRGBColor(0, 122, 204),
	TextDialogTitleBg:    tcell.NewRGBColor(45, 45, 48),
	TextDialogTitleText:  tcell.NewRGBColor(255, 255, 255),

	// Each Container* equals its twin.
	ContainerDialogBg:                     tcell.NewRGBColor(45, 45, 48),
	ContainerDialogTitle:                  tcell.NewRGBColor(255, 255, 255),
	ContainerDialogTitleBg:                tcell.NewRGBColor(45, 45, 48),
	ContainerInputInactiveBg:              tcell.NewRGBColor(51, 51, 55),
	ContainerDropDownFieldBg:              tcell.NewRGBColor(45, 45, 48),
	ContainerDropDownListBg:               tcell.NewRGBColor(45, 45, 48),
	ContainerDropDownListText:             tcell.NewRGBColor(220, 220, 220),
	ContainerDialogListBg:                 tcell.NewRGBColor(45, 45, 48),
	ContainerDialogListInactiveSelectedBg: tcell.NewRGBColor(45, 45, 48),
	ContainerTabBarBg:                     tcell.NewRGBColor(45, 45, 48),

	ButtonBg:         tcell.NewRGBColor(63, 63, 70),
	ButtonFg:         tcell.NewRGBColor(220, 220, 220),
	ButtonActive:     tcell.NewRGBColor(0, 122, 204),
	ButtonHover:      tcell.NewRGBColor(80, 80, 85),
	ButtonActiveText: tcell.NewRGBColor(255, 255, 255),

	DialogButtonDisabledText: tcell.NewRGBColor(100, 100, 100), // TextDisabled

	InputBg:           tcell.NewRGBColor(51, 51, 55),
	InputFg:           tcell.NewRGBColor(220, 220, 220),
	InputBorder:       tcell.NewRGBColor(63, 63, 70),
	InputFocused:      tcell.NewRGBColor(0, 122, 204),
	InputInactiveBg:   tcell.NewRGBColor(51, 51, 55),
	InputInactiveText: tcell.NewRGBColor(220, 220, 220),

	TooltipBg:     tcell.NewRGBColor(58, 58, 64),
	TooltipFg:     tcell.NewRGBColor(230, 230, 230),
	TooltipBorder: tcell.NewRGBColor(95, 95, 105),

	Success:   tcell.NewRGBColor(75, 175, 75),
	Error:     tcell.NewRGBColor(220, 50, 50),
	Warning:   tcell.NewRGBColor(220, 180, 50),
	Info:      tcell.NewRGBColor(100, 160, 220),
	AlertBg:   tcell.NewRGBColor(220, 50, 50),
	AlertText: tcell.NewRGBColor(255, 255, 255),

	ChartCyan:        tcell.NewRGBColor(78, 205, 196),
	ChartGreen:       tcell.NewRGBColor(60, 200, 80),
	ChartYellow:      tcell.NewRGBColor(212, 160, 23),
	ChartBlue:        tcell.NewRGBColor(66, 110, 240),
	ChartRed:         tcell.NewRGBColor(230, 60, 70),
	ChartPurple:      tcell.NewRGBColor(170, 60, 190),
	ChartNeutral:     tcell.NewRGBColor(200, 200, 200),
	ChartGrid:        tcell.NewRGBColor(70, 70, 70),
	ChartAxis:        tcell.NewRGBColor(150, 150, 150),
	ChartPlotBg:      tcell.NewRGBColor(0, 0, 0),
	ChartSectionBg:   tcell.NewRGBColor(66, 66, 72),
	ChartSectionText: tcell.NewRGBColor(175, 175, 175),
	ChartHeading:     tcell.NewRGBColor(78, 205, 196),

	// SSMS Classic roles, as Default drew them before they existed.
	PopupMenuBg:                    tcell.NewRGBColor(45, 45, 48),
	PopupMenuBorder:                tcell.NewRGBColor(63, 63, 70),
	PopupMenuSeparator:             tcell.NewRGBColor(63, 63, 70),
	PopupMenuSelectedBg:            tcell.NewRGBColor(0, 122, 204),
	PopupMenuDisabledText:          tcell.NewRGBColor(100, 100, 100),
	ContextMenuBg:                  tcell.NewRGBColor(45, 45, 48),
	ContextMenuText:                tcell.NewRGBColor(220, 220, 220),
	ContextMenuShortcutText:        tcell.NewRGBColor(150, 150, 150),
	ContextMenuBorder:              tcell.NewRGBColor(63, 63, 70),
	ContextMenuSeparator:           tcell.NewRGBColor(63, 63, 70),
	ContextMenuSelectedBg:          tcell.NewRGBColor(0, 122, 204),
	ContextMenuSelectedText:        tcell.NewRGBColor(255, 255, 255),
	ContextMenuDisabledText:        tcell.NewRGBColor(100, 100, 100),
	BackgroundText:                 tcell.NewRGBColor(220, 220, 220),
	ContentBg:                      tcell.NewRGBColor(30, 30, 30),
	ContentText:                    tcell.NewRGBColor(220, 220, 220),
	TabWellBg:                      tcell.NewRGBColor(45, 45, 48),
	TabWellText:                    tcell.NewRGBColor(220, 220, 220),
	TabWellGlyph:                   tcell.NewRGBColor(150, 150, 150),
	TabLastActiveBg:                tcell.NewRGBColor(45, 45, 48),
	TabLastActiveText:              tcell.NewRGBColor(220, 220, 220),
	TabBarBg:                       tcell.NewRGBColor(45, 45, 48),
	TabBarText:                     tcell.NewRGBColor(220, 220, 220),
	TabBarActiveBg:                 tcell.NewRGBColor(0, 122, 204),
	TabBarActiveText:               tcell.NewRGBColor(255, 255, 255),
	InnerSplitterBg:                tcell.NewRGBColor(63, 63, 70),
	InnerSplitterText:              tcell.NewRGBColor(150, 150, 150),
	TreeGlyphText:                  tcell.NewRGBColor(220, 220, 220),
	CellTooltipBorder:              tcell.NewRGBColor(230, 230, 230),
	GridHeaderBorder:               tcell.NewRGBColor(63, 63, 70),
	GridRowNumberText:              tcell.NewRGBColor(150, 150, 150),
	EditorSystemFunction:           tcell.NewRGBColor(86, 156, 214),
	EditorLineNumBg:                tcell.NewRGBColor(30, 30, 30),
	EditorInactiveSelectionBg:      tcell.NewRGBColor(0, 122, 204),
	EditorInactiveSelectionText:    tcell.NewRGBColor(255, 255, 255),
	DialogListBg:                   tcell.NewRGBColor(45, 45, 48),
	DialogListBorder:               tcell.NewRGBColor(63, 63, 70),
	DialogListInactiveSelectedBg:   tcell.NewRGBColor(45, 45, 48),
	DialogListInactiveSelectedText: tcell.NewRGBColor(255, 255, 255),
	DialogListSelectedBg:           tcell.NewRGBColor(0, 122, 204),
	DialogListSelectedText:         tcell.NewRGBColor(255, 255, 255),
	ControlFocusLabel:              tcell.NewRGBColor(86, 156, 214),
	DropDownFieldBg:                tcell.NewRGBColor(45, 45, 48),
	DropDownListBg:                 tcell.NewRGBColor(45, 45, 48),
	DropDownListText:               tcell.NewRGBColor(220, 220, 220),
	DropDownListSelectedBg:         tcell.NewRGBColor(0, 122, 204),
	DropDownListSelectedText:       tcell.NewRGBColor(255, 255, 255),
	FrameBg:                        tcell.NewRGBColor(37, 37, 38),
	ControlFocusMark:               tcell.NewRGBColor(86, 156, 214),
	BorderActiveLine:               tcell.NewRGBColor(0, 122, 204),
	ScrollThumbBg:                  tcell.NewRGBColor(0, 122, 204),
	SplitterText:                   tcell.NewRGBColor(150, 150, 150),
	TitleInactiveBg:                tcell.NewRGBColor(45, 45, 48),
	TitleInactiveText:              tcell.NewRGBColor(220, 220, 220),
	InfoBarText:                    tcell.NewRGBColor(220, 220, 220),
	SelectedRowText:                tcell.NewRGBColor(255, 255, 255),
	TreeInactiveSelectedText:       tcell.NewRGBColor(220, 220, 220),
	GridHeaderRule:                 tcell.NewRGBColor(63, 63, 70),
	PropertyRowFocusBg:             tcell.NewRGBColor(0, 122, 204),
	PropertyRowFocusText:           tcell.NewRGBColor(255, 255, 255),
	PropertyPaneBg:                 tcell.NewRGBColor(45, 45, 48),
	PropertyLabelText:              tcell.NewRGBColor(150, 150, 150),
	PropertyValueText:              tcell.NewRGBColor(220, 220, 220),
	CompletionBg:                   tcell.NewRGBColor(45, 45, 48),
	CompletionText:                 tcell.NewRGBColor(220, 220, 220),
	CompletionSelectedBg:           tcell.NewRGBColor(0, 122, 204),
	CompletionSelectedText:         tcell.NewRGBColor(255, 255, 255),
	ButtonHintBg:                   tcell.NewRGBColor(255, 255, 224),
	ButtonHintText:                 tcell.NewRGBColor(0, 0, 0),
	InputCaretBg:                   tcell.NewRGBColor(0, 122, 204),
	InputCaretText:                 tcell.NewRGBColor(255, 255, 255),
	KPIValueBg:                     tcell.NewRGBColor(0, 86, 153),
	KPIValueText:                   tcell.NewRGBColor(255, 255, 255),
}

// mcColors is the 16-colour set a Midnight Commander skin names, plus the
// off-panel shades mc itself lacks and the dim, error and warning text for its
// light grey dialogs. RGB, not the ANSI palette indices: DimArea
// blends colours and needs their RGB values, and a terminal palette would make
// the theme vary by terminal.
type mcColors struct {
	Black, Blue, Green, Cyan, Red, Brown, LightGray, Gray         tcell.Color
	BrightBlue, BrightGreen, BrightCyan, BrightRed, BrightMagenta tcell.Color
	Yellow, White                                                 tcell.Color
	PanelShade, RowShade                                          tcell.Color // TreeHover, GridRowAlt
	// DialogDim and DialogRed are hint and error text on the LightGray dialog:
	// Gray and Red in Tango, darker shades in VGA, where Gray (3.2:1) and Red
	// (3.3:1) on LightGray fall below WCAG AA. mc draws neither (its dialogs
	// have no hints; its errors are white on a red dialog).
	// DialogBrown is warning text there, a darker shade in both: Brown on
	// LightGray is 1.7:1 in Tango and 3.3:1 in VGA.
	DialogDim, DialogRed, DialogBrown tcell.Color
}

// vgaColors start from VGA, with panel, cyan, grey and off-panel shades matched
// to the Windows Midnight Commander comparison.
var vgaColors = mcColors{
	Black:         tcell.NewRGBColor(12, 12, 12),
	Blue:          tcell.NewRGBColor(0, 55, 218),
	Green:         tcell.NewRGBColor(0, 170, 0),
	Cyan:          tcell.NewRGBColor(58, 150, 221),
	Red:           tcell.NewRGBColor(170, 0, 0),
	Brown:         tcell.NewRGBColor(170, 85, 0),
	LightGray:     tcell.NewRGBColor(204, 204, 204),
	Gray:          tcell.NewRGBColor(85, 85, 85),
	BrightBlue:    tcell.NewRGBColor(85, 85, 255),
	BrightGreen:   tcell.NewRGBColor(85, 255, 85),
	BrightCyan:    tcell.NewRGBColor(85, 255, 255),
	BrightRed:     tcell.NewRGBColor(255, 85, 85),
	BrightMagenta: tcell.NewRGBColor(255, 85, 255),
	Yellow:        tcell.NewRGBColor(255, 255, 85),
	White:         tcell.NewRGBColor(255, 255, 255),
	PanelShade:    tcell.NewRGBColor(0, 43, 170),
	RowShade:      tcell.NewRGBColor(0, 48, 191),
	DialogDim:     tcell.NewRGBColor(60, 60, 60),
	DialogRed:     tcell.NewRGBColor(128, 0, 0),
	DialogBrown:   tcell.NewRGBColor(128, 64, 0),
}

// tangoColors are the Tango terminal palette (the xfce4-terminal and GNOME
// Terminal default), which is how mc looks in most Linux terminals today.
var tangoColors = mcColors{
	Black:         tcell.NewRGBColor(46, 52, 54),
	Blue:          tcell.NewRGBColor(52, 101, 164),
	Green:         tcell.NewRGBColor(78, 154, 6),
	Cyan:          tcell.NewRGBColor(6, 152, 154),
	Red:           tcell.NewRGBColor(204, 0, 0),
	Brown:         tcell.NewRGBColor(196, 160, 0),
	LightGray:     tcell.NewRGBColor(211, 215, 207),
	Gray:          tcell.NewRGBColor(85, 87, 83),
	BrightBlue:    tcell.NewRGBColor(114, 159, 207),
	BrightGreen:   tcell.NewRGBColor(138, 226, 52),
	BrightCyan:    tcell.NewRGBColor(52, 226, 226),
	BrightRed:     tcell.NewRGBColor(239, 41, 41),
	BrightMagenta: tcell.NewRGBColor(173, 127, 168),
	Yellow:        tcell.NewRGBColor(252, 233, 79),
	White:         tcell.NewRGBColor(238, 238, 236),
	PanelShade:    tcell.NewRGBColor(42, 84, 138),
	RowShade:      tcell.NewRGBColor(46, 91, 150),
	DialogDim:     tcell.NewRGBColor(85, 87, 83),
	DialogRed:     tcell.NewRGBColor(204, 0, 0),
	DialogBrown:   tcell.NewRGBColor(128, 80, 0),
}

// MC follows mc's default skin rendered in the Tango terminal palette: the
// softer blue, grey and teal mc shows in a modern Linux terminal.
var MC = mcSkin(tangoColors)

// MCRetro follows mc's default skin with Windows MC colours and scoped overrides.
var MCRetro = func() Palette {
	p := mcSkin(vgaColors)
	p.StatusBar = vgaColors.Black
	p.StatusBarText = vgaColors.White
	p.StatusBarButtonBg = vgaColors.Cyan
	p.StatusBarButtonText = vgaColors.Black
	p.StatusBarSpacerPrefix = "$"
	p.TreeSelectedBg = vgaColors.Cyan
	p.TreeSelectedText = vgaColors.Black
	p.BorderActive = p.Border
	p.TabBarActiveBg = p.BorderActive // the active block, as before the role
	p.BorderActiveLine = p.BorderActive
	p.ScrollThumbBg = p.BorderActive
	p.InputCaretBg = p.BorderActive
	p.GridHeaderText = tcell.NewRGBColor(249, 241, 165)
	p.MenuBarOpenText = vgaColors.White
	p.PopupMenuText = vgaColors.White
	p.PopupMenuShortcutText = vgaColors.White
	p.ContextMenuText = vgaColors.White
	p.ContextMenuShortcutText = vgaColors.White
	p.GridRowAlt = p.PanelBg
	p.GridText = vgaColors.White
	p.GridItemText = p.Text
	p.GridVerticalSeparatorRune = '│'
	p.GridHeaderJunctionRune = '┼'
	p.ShowGridLeadingSeparator = false
	p.ShowGridTrailingSeparator = false
	p.GridShowParentRow = true
	p.GridFolderPrefix = "/"
	p.GridEmphasisText = tcell.NewRGBColor(255, 180, 64)
	p.EditorCurrentLineBg = vgaColors.RowShade
	p.GridInactiveSelectionBg = vgaColors.RowShade
	p.DialogButtonDisabledText = vgaColors.Gray // TextDisabled
	p.ChartSectionBg = tcell.NewRGBColor(21, 32, 141)
	return p
}()

// ncColors are the CGA/VGA text-mode colours Norton Commander 5 draws with,
// measured from DOSBox screenshots: vgaColors where those match, else the
// canonical VGA values vgaColors replaced with Windows-console shades.
var ncColors = struct {
	Black, Blue, Cyan, LightGray tcell.Color
}{
	Black:     tcell.NewRGBColor(0, 0, 0),
	Blue:      tcell.NewRGBColor(0, 0, 170),
	Cyan:      tcell.NewRGBColor(0, 170, 170),
	LightGray: tcell.NewRGBColor(170, 170, 170),
}

// Norton is Norton Commander 5 in colour mode, a copy of MCRetro with NC's
// differences: bright cyan on blue panels with bright cyan frames, yellow
// headings and marked items, a bright cyan cursor bar with blue text, black on
// cyan menus with white pull-down items, white on light grey dialogs with
// yellow headings, white buttons and a yellow focused one, black input fields,
// and a light grey on black command line over black-on-cyan key labels. Text
// mode has no bold and NC no dimming behind dialogs. Fidelity to NC wins over
// WCAG: white on its grey (2.32:1) and cyan (2.9:1), yellow on both.
var Norton = func() Palette {
	p := MCRetro
	c, v := ncColors, vgaColors
	p.Background = c.Blue
	p.PanelBg = c.Blue
	p.FrameBg = c.Blue
	p.ContentBg = c.Blue
	p.EditorBg = c.Blue
	p.EditorLineNumBg = c.Blue
	p.GridHeader = c.Blue
	p.GridRowAlt = c.Blue
	p.Splitter = c.Blue
	p.InnerSplitterBg = c.Blue
	p.Text = v.BrightCyan
	p.BackgroundText = v.BrightCyan
	p.ContentText = v.BrightCyan
	p.InfoBarText = v.BrightCyan
	p.GridText = v.BrightCyan
	p.GridItemText = v.BrightCyan
	p.TreeGlyphText = v.BrightCyan
	p.TreeInactiveSelectedText = v.BrightCyan
	p.TextDim = c.Cyan
	p.GridNullText = c.Cyan
	p.GridNullBg = tcell.ColorDefault
	p.SplitterText = c.Cyan
	p.InnerSplitterText = c.Cyan
	p.GridRowNumberText = c.Cyan
	p.EditorLineNum = c.Cyan
	p.Border = v.BrightCyan
	p.BorderActive = v.BrightCyan
	p.BorderActiveLine = v.BrightCyan
	p.ScrollThumbBg = v.BrightCyan
	p.GridBorder = v.BrightCyan
	p.GridHeaderBorder = v.BrightCyan
	p.GridHeaderRule = v.BrightCyan
	p.SelectedText = c.Blue
	p.TitleInactiveBg = c.Blue
	p.TitleInactiveText = v.BrightCyan
	p.TitlesPlain = true

	p.TreeSelected = v.BrightCyan
	p.TreeSelectedBg = v.BrightCyan
	p.GridSelected = v.BrightCyan
	p.SelectedRowText = c.Blue
	p.TreeSelectedText = c.Blue
	p.TreeCurrentText = v.Yellow
	p.TreeCurrentSelectedBg = v.BrightCyan
	p.TreeCurrentSelectedText = c.Blue
	p.TreeHover = c.Black
	p.TreeCaptionBg = c.Blue
	p.TreeCaptionText = v.BrightCyan
	p.TreeCaptionActiveBg = v.BrightCyan
	p.TreeCaptionActiveText = c.Blue
	p.GridHeaderText = v.Yellow
	p.GridEmphasisText = v.Yellow
	// NC draws no cursor bar on an unfocused panel, as the tree: the panel ground.
	p.GridInactiveSelectionBg = p.GridRowAlt
	p.GridInactiveSelectionText = v.BrightCyan
	p.EditorCurrentLineBg = c.Blue
	p.GridStatusBg = v.BrightCyan
	p.GridStatusText = c.Blue

	p.MenuBar = c.Cyan
	p.MenuTextHighlight = v.Yellow
	p.MenuBarOpenText = c.Black
	p.MenuLine = c.Black
	p.PopupMenuBg = c.Cyan
	p.PopupMenuBorder = c.Black
	p.PopupMenuSeparator = c.Black
	// NC's floating menus (F2 User Menu, Alt+F8 History) are the pull-down's
	// white on cyan with a black bar, but framed in white, not black.
	p.ContextMenuBg = c.Cyan
	p.ContextMenuText = v.White
	p.ContextMenuShortcutText = v.White
	p.ContextMenuBorder = v.White
	p.ContextMenuSeparator = v.White
	p.ContextMenuSelectedBg = c.Black
	p.ContextMenuSelectedText = v.White
	p.ContextMenuDisabledText = v.Gray
	p.TabWellBg = c.Blue
	p.TabWellText = v.BrightCyan
	p.TabWellGlyph = v.BrightCyan
	p.TabLastActiveBg = c.Blue
	p.TabLastActiveText = v.BrightCyan
	p.TabBarBg = c.Cyan
	p.TabBarActiveBg = v.BrightCyan
	p.TabBarActiveText = c.Blue
	p.DropDownListBg = c.Cyan
	p.DropDownListText = v.White

	p.StatusBar = c.Black
	p.StatusBarText = c.LightGray
	p.StatusBarButtonBg = c.Cyan
	p.StatusBarSpacerPrefix = `C:\>`

	p.DialogBg = c.LightGray
	// A container is NC's cyan Find File: its grey elements turn cyan, and
	// its cyan ones (an open drop-down, an unfocused list's bar, a tab strip)
	// grey.
	p.ContainerDialogBg = c.Cyan
	p.ContainerDialogTitle = c.Cyan
	p.ContainerDialogTitleBg = v.White
	p.ContainerInputInactiveBg = c.Cyan
	p.ContainerDropDownFieldBg = c.Cyan
	p.ContainerDropDownListBg = c.LightGray
	p.ContainerDropDownListText = c.Black
	p.ContainerDialogListBg = c.Cyan
	p.ContainerDialogListInactiveSelectedBg = c.LightGray
	p.ContainerTabBarBg = c.LightGray
	p.DialogOverlay = tcell.ColorDefault
	p.DialogText = v.White
	p.DialogTextDim = c.Black
	p.DialogTitle = c.LightGray
	p.DialogTitleBg = v.White
	p.DialogBorder = v.White
	p.DialogLine = v.White
	p.DialogTextHighlight = v.Yellow
	p.DialogAccent = v.Yellow
	p.DialogError = v.Red
	// Brown on grey (2.3:1) is unreadable and red is the error; NC writes plain
	// dialog text black.
	p.DialogWarning = c.Black
	p.AlertDialogBg = v.Red
	p.AlertDialogText = v.White
	p.AlertDialogTitleText = v.Red
	p.DialogSectionText = v.Yellow
	p.TextDialogBg = c.Cyan
	p.TextDialogText = c.Black
	p.TextDialogHeading = v.White
	p.TextDialogBorder = c.Black
	p.TextDialogTitleBg = c.Black
	p.TextDialogTitleText = c.Cyan
	p.DialogListBg = c.LightGray
	p.DialogListBorder = v.White
	// No NC capture shows a blurred list; its cyan secondary ground (menus, key
	// labels) keeps the row visible.
	p.DialogListInactiveSelectedBg = c.Cyan
	p.DialogListInactiveSelectedText = c.Black
	p.DialogListSelectedBg = v.Yellow
	p.DialogListSelectedText = v.Red
	p.DropDownFieldBg = c.LightGray
	p.PropertyRowFocusBg = v.Yellow
	p.PropertyRowFocusText = v.Red
	p.PropertyPaneBg = c.Blue
	p.PropertyLabelText = v.BrightCyan
	p.PropertyValueText = v.Yellow
	p.TooltipBg = c.LightGray

	p.ButtonBg = v.White
	p.ButtonFg = c.LightGray
	// LightGray would now match ButtonFg; NC's disabled grey (as in its menus).
	p.ButtonDisabledText = v.Gray
	p.DialogButtonDisabledText = v.Gray
	p.ButtonActive = v.Yellow
	p.ButtonActiveText = v.Red // NC: red label on yellow, only the hotkey is black
	p.InputBg = c.Black
	p.InputFg = v.White
	p.InputBorder = v.White
	p.InputFocused = v.Yellow
	p.InputInactiveBg = c.LightGray
	p.InputInactiveText = v.White
	p.ToolbarInputBg = c.Black
	p.ToolbarInputFg = v.White
	p.InputCaretBg = v.BrightCyan
	p.InputCaretText = c.Black
	p.ControlFocusMark = v.Yellow
	p.ControlFocusLabel = v.White

	p.EditorOperator = v.BrightCyan
	p.EditorBuiltin = v.BrightCyan
	p.EditorSystemObject = v.BrightGreen
	p.EditorStoredProc = v.BrightCyan
	p.EditorInactiveSelectionBg = c.Cyan
	p.EditorKeywordPlain = true
	// NC has no comments; Brown on blue (2.5:1) is unreadable, light grey is NC's own text.
	p.EditorComment = c.LightGray

	p.ChartNeutral = c.LightGray
	p.ChartAxis = c.LightGray
	p.ChartSectionBg = c.Black
	p.KPIValueBg = c.Cyan
	p.ChartPlotBg = c.Black

	// The rest of MCRetro's Windows-console black, as VGA's.
	p.MenuSelected = c.Black
	p.MenuHover = c.Black
	p.MenuText = c.Black
	p.MenuTextDim = c.Black
	p.PopupMenuSelectedBg = c.Black
	p.TabBarText = c.Black
	p.StatusBarButtonText = c.Black
	p.DropDownListSelectedBg = c.Black
	p.TooltipFg = c.Black
	p.TooltipBorder = c.Black
	p.CellTooltipBorder = c.Black
	p.EditorMatchText = c.Black
	p.EditorInactiveSelectionText = c.Black
	p.ButtonHintText = c.Black
	p.KPIValueText = c.Black
	// The completion popup is a pop-up list: NC's pull-down colours.
	p.CompletionBg = p.PopupMenuBg
	p.CompletionText = p.PopupMenuText
	p.CompletionSelectedBg = p.PopupMenuSelectedBg
	p.CompletionSelectedText = p.MenuSelectedText
	return p
}()

// mcSkin follows mc's default skin (/usr/share/mc/skins/default.ini) in the
// colour set c: light grey on blue panels and editor, black on light grey
// dialogs, cyan menus, input fields and shared selection, yellow headers, and the
// editor colours of mc's sql.syntax. Text on the cyan grounds that stand for an
// accent (status action, focused button, selection) is black; white there falls
// below 3:1 in VGA colours. The footer base is dark to separate action numbers.
// Tree rows use separate blue selection pairs for readable white/yellow text.
func mcSkin(c mcColors) Palette {
	return Palette{
		Background:          c.Blue,
		MenuBar:             c.Cyan,
		StatusBar:           c.Black,
		PanelBg:             c.Blue,
		Border:              c.LightGray,
		BorderActive:        c.BrightCyan,
		Splitter:            c.Blue,
		SplitterHover:       c.BrightCyan,
		StatusBarText:       c.LightGray,
		StatusBarButtonBg:   c.Cyan,
		StatusBarButtonText: c.Black,

		Text:          c.LightGray,
		TextDim:       c.Cyan,
		TextHighlight: c.White,
		TextDisabled:  c.Gray,
		SelectedText:  c.Black,

		TreeSelected:            c.Cyan,
		TreeHover:               c.PanelShade,
		TreeSelectedBg:          Default.TreeSelectedBg,
		TreeSelectedText:        Default.TreeSelectedText,
		TreeCurrentText:         c.White,
		TreeCurrentSelectedBg:   Default.TreeCurrentSelectedBg,
		TreeCurrentSelectedText: Default.TreeCurrentSelectedText,
		TreeCaptionBg:           c.Blue,  // PanelBg
		TreeCaptionText:         c.White, // TextHighlight
		TreeCaptionActiveBg:     c.Blue,
		TreeCaptionActiveText:   c.White,

		MenuSelected:      c.Black,
		MenuHover:         c.Black,
		MenuSelectedText:  c.White,
		MenuText:          c.Black,
		MenuTextDim:       c.Black, // mc's menuinactive; Gray on Cyan read 2.1-2.6:1
		MenuLine:          c.White,
		MenuTextHighlight: c.Black,

		// GridRowAlt is a shade off the panel blue; mc has no zebra striping, but a
		// wide result grid is unreadable without it.
		GridHeader:                c.Blue,
		GridRowAlt:                c.RowShade,
		GridSelected:              c.Cyan,
		GridBorder:                c.LightGray,
		GridNullText:              c.Cyan, // TextDim
		GridNullBg:                tcell.ColorDefault,
		GridEmphasisText:          c.LightGray,
		GridInactiveSelectionText: c.White, // TextHighlight
		GridHeaderText:            c.Yellow,
		GridStatusBg:              c.Yellow,
		GridStatusText:            c.Black,
		GridHeaderJunctionRune:    '┼',
		ShowGridLeadingSeparator:  true,
		ShowGridTrailingSeparator: true,

		EditorBg:           c.Blue,
		EditorCursor:       c.White,
		EditorKeyword:      c.Yellow,
		EditorString:       c.Green,
		EditorComment:      c.Brown,
		EditorNumber:       c.BrightCyan,
		EditorLineNum:      c.Cyan,
		EditorMatch:        c.Green,
		EditorMatchText:    c.Black,
		EditorPairBg:       c.LightGray,
		EditorPairText:     c.Black,
		EditorOperator:     c.LightGray,   // Text: operators were uncoloured
		EditorBuiltin:      c.LightGray,   // Text
		EditorSystemObject: c.BrightGreen, // not Green: strings wear it, and it is dim on Blue
		EditorStoredProc:   c.LightGray,   // Text

		DialogBg:            c.LightGray,
		DialogBorder:        c.Black,
		DialogTitle:         c.Blue,
		DialogTitleBg:       c.LightGray,
		DialogOverlay:       c.Black,
		DialogText:          c.Black,
		DialogTextDim:       c.DialogDim,
		DialogTextHighlight: c.Blue,
		DialogLine:          c.Gray,
		DialogAccent:        c.Blue,
		DialogError:         c.DialogRed,
		DialogWarning:       c.DialogBrown,
		DialogSectionText:   c.Black, // DialogText
		AlertDialogBg:       c.LightGray,
		AlertDialogText:     c.Black,
		// The Dialog* colours they fell back to.
		AlertDialogTitleText: c.Blue,
		TextDialogBg:         c.LightGray,
		TextDialogText:       c.Black,
		TextDialogHeading:    c.Blue,
		TextDialogBorder:     c.Black,
		TextDialogTitleBg:    c.LightGray,
		TextDialogTitleText:  c.Blue,

		// Each Container* equals its twin.
		ContainerDialogBg:                     c.LightGray,
		ContainerDialogTitle:                  c.Blue,
		ContainerDialogTitleBg:                c.LightGray,
		ContainerInputInactiveBg:              c.Cyan,
		ContainerDropDownFieldBg:              c.LightGray,
		ContainerDropDownListBg:               c.Cyan,
		ContainerDropDownListText:             c.Black,
		ContainerDialogListBg:                 c.LightGray,
		ContainerDialogListInactiveSelectedBg: c.LightGray,
		ContainerTabBarBg:                     c.Cyan,

		ButtonBg:         c.LightGray,
		ButtonFg:         c.Black,
		ButtonActive:     c.Cyan,
		ButtonHover:      c.BrightCyan,
		ButtonActiveText: c.Black,

		DialogButtonDisabledText: c.Gray, // TextDisabled

		InputBg:           c.Cyan,
		InputFg:           c.Black,
		InputBorder:       c.Black,
		InputFocused:      c.Blue,
		InputInactiveBg:   c.Cyan,
		InputInactiveText: c.Black,
		// The toolbar is cyan too: a toolbar field is mc's panel blue.
		ToolbarInputBg:  c.Blue,
		ToolbarInputFg:  c.LightGray,
		ToolCellsAsTabs: true,

		TooltipBg:     c.LightGray,
		TooltipFg:     c.Black,
		TooltipBorder: c.Black,

		Success:   c.BrightGreen,
		Error:     c.BrightRed,
		Warning:   c.Yellow,
		Info:      c.BrightCyan,
		AlertBg:   c.Red,
		AlertText: c.White,

		ChartCyan:        c.BrightCyan,
		ChartGreen:       c.BrightGreen,
		ChartYellow:      c.Yellow,
		ChartBlue:        c.BrightBlue,
		ChartRed:         c.BrightRed,
		ChartPurple:      c.BrightMagenta,
		ChartNeutral:     c.LightGray,
		ChartGrid:        c.Gray,
		ChartAxis:        c.LightGray,
		ChartPlotBg:      c.Black,
		ChartSectionBg:   c.Gray,
		ChartSectionText: c.White,
		ChartHeading:     c.BrightCyan,

		// SSMS Classic roles, as mc drew them before they existed.
		PopupMenuBg:                    c.Cyan,
		PopupMenuBorder:                c.White,
		PopupMenuSeparator:             c.White,
		PopupMenuSelectedBg:            c.Black,
		PopupMenuDisabledText:          c.Gray,
		ContextMenuBg:                  c.Cyan,
		ContextMenuText:                c.Black,
		ContextMenuShortcutText:        c.Black,
		ContextMenuBorder:              c.White,
		ContextMenuSeparator:           c.White,
		ContextMenuSelectedBg:          c.Black,
		ContextMenuSelectedText:        c.White,
		ContextMenuDisabledText:        c.Gray,
		BackgroundText:                 c.LightGray,
		ContentBg:                      c.Blue,
		ContentText:                    c.LightGray,
		TabWellBg:                      c.Cyan,
		TabWellText:                    c.Black,
		TabWellGlyph:                   c.Black,
		TabLastActiveBg:                c.Cyan,
		TabLastActiveText:              c.Black,
		TabBarBg:                       c.Cyan,
		TabBarText:                     c.Black,
		TabBarActiveBg:                 c.BrightCyan,
		TabBarActiveText:               c.Black,
		InnerSplitterBg:                c.Blue,
		InnerSplitterText:              c.Cyan,
		TreeGlyphText:                  c.LightGray,
		CellTooltipBorder:              c.Black,
		GridHeaderBorder:               c.LightGray,
		GridRowNumberText:              c.Cyan,
		EditorSystemFunction:           c.Yellow,
		EditorLineNumBg:                c.Blue,
		EditorInactiveSelectionBg:      c.Cyan,
		EditorInactiveSelectionText:    c.Black,
		DialogListBg:                   c.LightGray,
		DialogListBorder:               c.Gray,
		DialogListInactiveSelectedBg:   c.LightGray,
		DialogListInactiveSelectedText: c.Blue,
		DialogListSelectedBg:           c.Cyan,
		DialogListSelectedText:         c.Black,
		ControlFocusLabel:              c.Blue,
		DropDownFieldBg:                c.LightGray,
		DropDownListBg:                 c.Cyan,
		DropDownListText:               c.Black,
		DropDownListSelectedBg:         c.Black,
		DropDownListSelectedText:       c.White,
		FrameBg:                        c.Blue,
		ControlFocusMark:               c.Blue,
		BorderActiveLine:               c.BrightCyan,
		ScrollThumbBg:                  c.BrightCyan,
		SplitterText:                   c.Cyan,
		TitleInactiveBg:                c.Cyan,
		TitleInactiveText:              c.Black,
		InfoBarText:                    c.LightGray,
		SelectedRowText:                c.Black,
		TreeInactiveSelectedText:       c.LightGray,
		GridHeaderRule:                 c.LightGray,
		PropertyRowFocusBg:             c.Cyan,
		PropertyRowFocusText:           c.Black,
		PropertyPaneBg:                 c.LightGray,
		PropertyLabelText:              c.DialogDim,
		PropertyValueText:              c.Black,
		CompletionBg:                   c.LightGray,
		CompletionText:                 c.Black,
		CompletionSelectedBg:           c.Cyan,
		CompletionSelectedText:         c.Black,
		ButtonHintBg:                   c.Yellow,
		ButtonHintText:                 c.Black,
		InputCaretBg:                   c.BrightCyan,
		InputCaretText:                 c.Black,
		KPIValueBg:                     c.Cyan,
		KPIValueText:                   c.Black,
	}
}

// Light is the built-in SSMS light (Blue/Light) theme. Accent backgrounds keep
// the dark theme's blue, with white text on them as in Default.
var Light = Palette{
	Background:          tcell.NewRGBColor(255, 255, 255),
	MenuBar:             tcell.NewRGBColor(238, 238, 242),
	StatusBar:           tcell.NewRGBColor(238, 238, 242),
	PanelBg:             tcell.NewRGBColor(245, 245, 245),
	Border:              tcell.NewRGBColor(204, 206, 219),
	BorderActive:        tcell.NewRGBColor(0, 122, 204),
	Splitter:            tcell.NewRGBColor(204, 206, 219),
	SplitterHover:       tcell.NewRGBColor(0, 122, 204),
	StatusBarText:       tcell.NewRGBColor(30, 30, 30),
	StatusBarButtonBg:   tcell.NewRGBColor(63, 63, 70),
	StatusBarButtonText: tcell.NewRGBColor(255, 255, 255),

	Text:          tcell.NewRGBColor(30, 30, 30),
	TextDim:       tcell.NewRGBColor(110, 110, 110),
	TextHighlight: tcell.NewRGBColor(0, 0, 0),
	TextDisabled:  tcell.NewRGBColor(160, 160, 160),
	SelectedText:  tcell.NewRGBColor(255, 255, 255),

	TreeSelected:            tcell.NewRGBColor(0, 122, 204),
	TreeHover:               tcell.NewRGBColor(220, 230, 244),
	TreeSelectedBg:          tcell.NewRGBColor(0, 122, 204),
	TreeSelectedText:        tcell.NewRGBColor(255, 255, 255),
	TreeCurrentText:         tcell.NewRGBColor(0, 0, 0),
	TreeCurrentSelectedBg:   tcell.NewRGBColor(0, 114, 191),
	TreeCurrentSelectedText: tcell.NewRGBColor(255, 255, 0),
	TreeCaptionBg:           tcell.NewRGBColor(245, 245, 245), // PanelBg
	TreeCaptionText:         tcell.NewRGBColor(0, 0, 0),       // TextHighlight
	TreeCaptionActiveBg:     tcell.NewRGBColor(245, 245, 245),
	TreeCaptionActiveText:   tcell.NewRGBColor(0, 0, 0),

	MenuSelected:      tcell.NewRGBColor(0, 122, 204),
	MenuHover:         tcell.NewRGBColor(220, 230, 244),
	MenuSelectedText:  tcell.NewRGBColor(255, 255, 255),
	MenuText:          tcell.NewRGBColor(30, 30, 30),
	MenuTextDim:       tcell.NewRGBColor(105, 105, 105),
	MenuLine:          tcell.NewRGBColor(204, 206, 219),
	MenuTextHighlight: tcell.NewRGBColor(0, 100, 100),

	GridHeader:                tcell.NewRGBColor(225, 225, 230),
	GridRowAlt:                tcell.NewRGBColor(236, 236, 240),
	GridSelected:              tcell.NewRGBColor(0, 118, 210),
	GridBorder:                tcell.NewRGBColor(204, 206, 219),
	GridNullText:              tcell.NewRGBColor(110, 110, 110), // TextDim
	GridNullBg:                tcell.ColorDefault,
	GridEmphasisText:          tcell.NewRGBColor(30, 30, 30),
	GridInactiveSelectionText: tcell.NewRGBColor(0, 0, 0), // TextHighlight
	GridHeaderText:            tcell.NewRGBColor(30, 30, 30),
	GridStatusBg:              tcell.NewRGBColor(255, 255, 224),
	GridStatusText:            tcell.NewRGBColor(0, 0, 0),
	GridHeaderJunctionRune:    '┼',
	ShowGridLeadingSeparator:  true,
	ShowGridTrailingSeparator: true,

	EditorBg:           tcell.NewRGBColor(255, 255, 255),
	EditorCursor:       tcell.NewRGBColor(30, 30, 30),
	EditorKeyword:      tcell.NewRGBColor(0, 0, 255),
	EditorString:       tcell.NewRGBColor(163, 21, 21),
	EditorComment:      tcell.NewRGBColor(0, 128, 0),
	EditorNumber:       tcell.NewRGBColor(9, 134, 88),
	EditorLineNum:      tcell.NewRGBColor(43, 145, 175),
	EditorMatch:        tcell.NewRGBColor(255, 226, 130),
	EditorMatchText:    tcell.NewRGBColor(0, 0, 0),
	EditorPairBg:       tcell.NewRGBColor(196, 208, 176),
	EditorPairText:     tcell.NewRGBColor(0, 0, 0),
	EditorOperator:     tcell.NewRGBColor(30, 30, 30), // Text: operators were uncoloured
	EditorBuiltin:      tcell.NewRGBColor(30, 30, 30), // Text
	EditorSystemObject: tcell.NewRGBColor(0, 128, 0),  // EditorComment's green, as SSMS pairs them
	EditorStoredProc:   tcell.NewRGBColor(30, 30, 30), // Text

	// DialogOverlay is mid-grey, not black: what a modal dims is mostly light
	// ground, which a blend toward black turns muddy.
	DialogBg:            tcell.NewRGBColor(240, 240, 240),
	DialogBorder:        tcell.NewRGBColor(0, 122, 204),
	DialogTitle:         tcell.NewRGBColor(0, 0, 0),
	DialogTitleBg:       tcell.NewRGBColor(240, 240, 240),
	DialogOverlay:       tcell.NewRGBColor(128, 128, 128),
	DialogText:          tcell.NewRGBColor(30, 30, 30),
	DialogTextDim:       tcell.NewRGBColor(105, 105, 105),
	DialogTextHighlight: tcell.NewRGBColor(0, 0, 0),
	DialogLine:          tcell.NewRGBColor(204, 206, 219),
	DialogAccent:        tcell.NewRGBColor(0, 106, 177), // VS Code light textLink; 0,122,204 read 4.0:1 here
	DialogError:         tcell.NewRGBColor(196, 30, 30),
	DialogWarning:       tcell.NewRGBColor(156, 87, 0), // Classic's; Warning's 170,110,0 read 3.7:1 here
	DialogSectionText:   tcell.NewRGBColor(30, 30, 30), // DialogText
	AlertDialogBg:       tcell.NewRGBColor(240, 240, 240),
	AlertDialogText:     tcell.NewRGBColor(30, 30, 30),
	// The Dialog* colours they fell back to.
	AlertDialogTitleText: tcell.NewRGBColor(0, 0, 0),
	TextDialogBg:         tcell.NewRGBColor(240, 240, 240),
	TextDialogText:       tcell.NewRGBColor(30, 30, 30),
	TextDialogHeading:    tcell.NewRGBColor(0, 106, 177),
	TextDialogBorder:     tcell.NewRGBColor(0, 122, 204),
	TextDialogTitleBg:    tcell.NewRGBColor(240, 240, 240),
	TextDialogTitleText:  tcell.NewRGBColor(0, 0, 0),

	// Each Container* equals its twin.
	ContainerDialogBg:                     tcell.NewRGBColor(240, 240, 240),
	ContainerDialogTitle:                  tcell.NewRGBColor(0, 0, 0),
	ContainerDialogTitleBg:                tcell.NewRGBColor(240, 240, 240),
	ContainerInputInactiveBg:              tcell.NewRGBColor(255, 255, 255),
	ContainerDropDownFieldBg:              tcell.NewRGBColor(240, 240, 240),
	ContainerDropDownListBg:               tcell.NewRGBColor(238, 238, 242),
	ContainerDropDownListText:             tcell.NewRGBColor(30, 30, 30),
	ContainerDialogListBg:                 tcell.NewRGBColor(240, 240, 240),
	ContainerDialogListInactiveSelectedBg: tcell.NewRGBColor(240, 240, 240),
	ContainerTabBarBg:                     tcell.NewRGBColor(238, 238, 242),

	ButtonBg:         tcell.NewRGBColor(221, 221, 221),
	ButtonFg:         tcell.NewRGBColor(30, 30, 30),
	ButtonActive:     tcell.NewRGBColor(0, 122, 204),
	ButtonHover:      tcell.NewRGBColor(229, 241, 251),
	ButtonActiveText: tcell.NewRGBColor(255, 255, 255),

	DialogButtonDisabledText: tcell.NewRGBColor(160, 160, 160), // TextDisabled

	InputBg:           tcell.NewRGBColor(255, 255, 255),
	InputFg:           tcell.NewRGBColor(30, 30, 30),
	InputBorder:       tcell.NewRGBColor(171, 173, 179),
	InputFocused:      tcell.NewRGBColor(0, 122, 204),
	InputInactiveBg:   tcell.NewRGBColor(255, 255, 255),
	InputInactiveText: tcell.NewRGBColor(30, 30, 30),

	TooltipBg:     tcell.NewRGBColor(255, 255, 225),
	TooltipFg:     tcell.NewRGBColor(30, 30, 30),
	TooltipBorder: tcell.NewRGBColor(118, 118, 118),

	Success:   tcell.NewRGBColor(16, 124, 16),
	Error:     tcell.NewRGBColor(196, 30, 30),
	Warning:   tcell.NewRGBColor(170, 110, 0),
	Info:      tcell.NewRGBColor(0, 90, 170),
	AlertBg:   tcell.NewRGBColor(196, 30, 30),
	AlertText: tcell.NewRGBColor(255, 255, 255),

	ChartCyan:        tcell.NewRGBColor(0, 140, 140),
	ChartGreen:       tcell.NewRGBColor(30, 150, 50),
	ChartYellow:      tcell.NewRGBColor(200, 140, 0),
	ChartBlue:        tcell.NewRGBColor(40, 80, 220),
	ChartRed:         tcell.NewRGBColor(210, 40, 50),
	ChartPurple:      tcell.NewRGBColor(150, 50, 170),
	ChartNeutral:     tcell.NewRGBColor(120, 120, 120),
	ChartGrid:        tcell.NewRGBColor(200, 200, 200),
	ChartAxis:        tcell.NewRGBColor(90, 90, 90),
	ChartPlotBg:      tcell.NewRGBColor(255, 255, 255),
	ChartSectionBg:   tcell.NewRGBColor(218, 220, 228),
	ChartSectionText: tcell.NewRGBColor(95, 95, 95),
	ChartHeading:     tcell.NewRGBColor(0, 100, 100),

	// SSMS Classic roles, as Light drew them before they existed.
	PopupMenuBg:                    tcell.NewRGBColor(238, 238, 242),
	PopupMenuBorder:                tcell.NewRGBColor(204, 206, 219),
	PopupMenuSeparator:             tcell.NewRGBColor(204, 206, 219),
	PopupMenuSelectedBg:            tcell.NewRGBColor(0, 122, 204),
	PopupMenuDisabledText:          tcell.NewRGBColor(160, 160, 160),
	ContextMenuBg:                  tcell.NewRGBColor(238, 238, 242),
	ContextMenuText:                tcell.NewRGBColor(30, 30, 30),
	ContextMenuShortcutText:        tcell.NewRGBColor(105, 105, 105),
	ContextMenuBorder:              tcell.NewRGBColor(204, 206, 219),
	ContextMenuSeparator:           tcell.NewRGBColor(204, 206, 219),
	ContextMenuSelectedBg:          tcell.NewRGBColor(0, 122, 204),
	ContextMenuSelectedText:        tcell.NewRGBColor(255, 255, 255),
	ContextMenuDisabledText:        tcell.NewRGBColor(160, 160, 160),
	BackgroundText:                 tcell.NewRGBColor(30, 30, 30),
	ContentBg:                      tcell.NewRGBColor(255, 255, 255),
	ContentText:                    tcell.NewRGBColor(30, 30, 30),
	TabWellBg:                      tcell.NewRGBColor(238, 238, 242),
	TabWellText:                    tcell.NewRGBColor(30, 30, 30),
	TabWellGlyph:                   tcell.NewRGBColor(105, 105, 105),
	TabLastActiveBg:                tcell.NewRGBColor(238, 238, 242),
	TabLastActiveText:              tcell.NewRGBColor(30, 30, 30),
	TabBarBg:                       tcell.NewRGBColor(238, 238, 242),
	TabBarText:                     tcell.NewRGBColor(30, 30, 30),
	TabBarActiveBg:                 tcell.NewRGBColor(0, 122, 204),
	TabBarActiveText:               tcell.NewRGBColor(255, 255, 255),
	InnerSplitterBg:                tcell.NewRGBColor(204, 206, 219),
	InnerSplitterText:              tcell.NewRGBColor(110, 110, 110),
	TreeGlyphText:                  tcell.NewRGBColor(30, 30, 30),
	CellTooltipBorder:              tcell.NewRGBColor(30, 30, 30),
	GridHeaderBorder:               tcell.NewRGBColor(204, 206, 219),
	GridRowNumberText:              tcell.NewRGBColor(110, 110, 110),
	EditorSystemFunction:           tcell.NewRGBColor(0, 0, 255),
	EditorLineNumBg:                tcell.NewRGBColor(255, 255, 255),
	EditorInactiveSelectionBg:      tcell.NewRGBColor(0, 122, 204),
	EditorInactiveSelectionText:    tcell.NewRGBColor(255, 255, 255),
	DialogListBg:                   tcell.NewRGBColor(240, 240, 240),
	DialogListBorder:               tcell.NewRGBColor(204, 206, 219),
	DialogListInactiveSelectedBg:   tcell.NewRGBColor(240, 240, 240),
	DialogListInactiveSelectedText: tcell.NewRGBColor(0, 0, 0),
	DialogListSelectedBg:           tcell.NewRGBColor(0, 122, 204),
	DialogListSelectedText:         tcell.NewRGBColor(255, 255, 255),
	ControlFocusLabel:              tcell.NewRGBColor(0, 106, 177),
	DropDownFieldBg:                tcell.NewRGBColor(240, 240, 240),
	DropDownListBg:                 tcell.NewRGBColor(238, 238, 242),
	DropDownListText:               tcell.NewRGBColor(30, 30, 30),
	DropDownListSelectedBg:         tcell.NewRGBColor(0, 122, 204),
	DropDownListSelectedText:       tcell.NewRGBColor(255, 255, 255),
	FrameBg:                        tcell.NewRGBColor(245, 245, 245),
	ControlFocusMark:               tcell.NewRGBColor(0, 106, 177),
	BorderActiveLine:               tcell.NewRGBColor(0, 122, 204),
	ScrollThumbBg:                  tcell.NewRGBColor(0, 122, 204),
	SplitterText:                   tcell.NewRGBColor(110, 110, 110),
	TitleInactiveBg:                tcell.NewRGBColor(238, 238, 242),
	TitleInactiveText:              tcell.NewRGBColor(30, 30, 30),
	InfoBarText:                    tcell.NewRGBColor(30, 30, 30),
	SelectedRowText:                tcell.NewRGBColor(255, 255, 255),
	TreeInactiveSelectedText:       tcell.NewRGBColor(30, 30, 30),
	GridHeaderRule:                 tcell.NewRGBColor(204, 206, 219),
	PropertyRowFocusBg:             tcell.NewRGBColor(0, 122, 204),
	PropertyRowFocusText:           tcell.NewRGBColor(255, 255, 255),
	PropertyPaneBg:                 tcell.NewRGBColor(240, 240, 240),
	PropertyLabelText:              tcell.NewRGBColor(105, 105, 105),
	PropertyValueText:              tcell.NewRGBColor(30, 30, 30),
	CompletionBg:                   tcell.NewRGBColor(240, 240, 240),
	CompletionText:                 tcell.NewRGBColor(30, 30, 30),
	CompletionSelectedBg:           tcell.NewRGBColor(0, 122, 204),
	CompletionSelectedText:         tcell.NewRGBColor(255, 255, 255),
	ButtonHintBg:                   tcell.NewRGBColor(255, 255, 224),
	ButtonHintText:                 tcell.NewRGBColor(0, 0, 0),
	InputCaretBg:                   tcell.NewRGBColor(0, 122, 204),
	InputCaretText:                 tcell.NewRGBColor(255, 255, 255),
	KPIValueBg:                     tcell.NewRGBColor(0, 118, 210),
	KPIValueText:                   tcell.NewRGBColor(255, 255, 255),
}

// Classic follows SSMS 2012/2014, which ran in the Visual Studio 2010 shell:
// navy status bar and gaps, blue-grey command bars, white tool windows, pale
// yellow active caption and tab, Windows 7 grey dialogs, SSMS's default T-SQL
// colours and Activity Monitor's black, green-gridded charts. Values are
// measured from SSMS 2012/2014 screenshots and named after the VS2010 token they match, where one does; a
// gradient takes one representative stop. Fidelity to SSMS wins over WCAG:
// white on Windows' #3399FF selection (2.9:1), #808080 disabled text and
// #F0F0F0 grid lines are as SSMS drew them.
var Classic = Palette{
	Background:          tcell.NewRGBColor(41, 57, 85),    // EnvironmentBackground #293955 behind the windows
	MenuBar:             tcell.NewRGBColor(188, 199, 216), // CommandBarGradientBegin #BCC7D8
	StatusBar:           tcell.NewRGBColor(41, 57, 85),    // StatusBarDefault #293955
	PanelBg:             tcell.NewRGBColor(255, 255, 255), // ToolWindowBackground
	Border:              tcell.NewRGBColor(130, 135, 144), // docked tool-window edge #828790, measured
	BorderActive:        tcell.NewRGBColor(255, 232, 166), // TitleBarActiveGradientEnd #FFE8A6
	Splitter:            tcell.NewRGBColor(53, 73, 106),   // EnvironmentBackgroundTexture2 #35496A, measured gaps
	SplitterHover:       tcell.NewRGBColor(229, 195, 101), // CommandBarSelectedBorder #E5C365
	StatusBarText:       tcell.NewRGBColor(255, 255, 255),
	StatusBarButtonBg:   tcell.NewRGBColor(188, 199, 216),
	StatusBarButtonText: tcell.NewRGBColor(27, 41, 62),

	TitleInactiveBg:                tcell.NewRGBColor(77, 96, 130),   // TitleBarInactiveGradientBegin #4D6082, gradient top
	TitleInactiveText:              tcell.NewRGBColor(255, 255, 255), // TitleBarInactiveText
	BorderActiveLine:               tcell.NewRGBColor(229, 195, 101), // CommandBarSelectedBorder #E5C365
	ScrollThumbBg:                  tcell.NewRGBColor(205, 205, 205), // native Windows thumb #CDCDCD, measured
	SelectedRowText:                tcell.NewRGBColor(255, 255, 255), // HighlightText on #3399FF
	TreeInactiveSelectedBg:         tcell.NewRGBColor(240, 240, 240), // unfocused Object Explorer row, measured
	TreeInactiveSelectedText:       tcell.NewRGBColor(0, 0, 0),
	SplitterText:                   tcell.NewRGBColor(188, 199, 216),
	ButtonHintBg:                   tcell.NewRGBColor(241, 242, 247), // the Windows 7 tooltip, as TooltipBg
	ButtonHintText:                 tcell.NewRGBColor(0, 0, 0),
	EditorKeywordPlain:             true, // SSMS keywords are regular weight
	EditorOperatorWordsAsOperators: true, // SSMS greys AND, OR, NOT, IN, LIKE, JOIN, ...
	TreeCaptionBar:                 true, // Object Explorer's navy/yellow caption
	TitlesPlain:                    true, // captions, tabs and grid headers are regular weight

	Text:          tcell.NewRGBColor(0, 0, 0),
	TextDim:       tcell.NewRGBColor(95, 102, 115), // FileTabInactiveGlyph #5F6673
	TextHighlight: tcell.NewRGBColor(0, 0, 0),
	TextDisabled:  tcell.NewRGBColor(128, 128, 128), // CommandBarTextInactive #808080, measured
	SelectedText:  tcell.NewRGBColor(0, 0, 0),       // black on the yellow active caption

	TreeSelected:            tcell.NewRGBColor(51, 153, 255),  // Windows 7 Highlight #3399FF
	TreeHover:               tcell.NewRGBColor(253, 244, 191), // #FDF4BF
	TreeSelectedBg:          tcell.NewRGBColor(51, 153, 255),
	TreeSelectedText:        tcell.NewRGBColor(255, 255, 255),
	TreeCurrentText:         tcell.NewRGBColor(41, 57, 85),
	TreeCurrentSelectedBg:   tcell.NewRGBColor(51, 153, 255),
	TreeCurrentSelectedText: tcell.NewRGBColor(255, 255, 255),
	// TreeCaptionBar draws the caption instead; PanelBg/TextHighlight.
	TreeCaptionBg:         tcell.NewRGBColor(255, 255, 255),
	TreeCaptionText:       tcell.NewRGBColor(0, 0, 0),
	TreeCaptionActiveBg:   tcell.NewRGBColor(255, 255, 255),
	TreeCaptionActiveText: tcell.NewRGBColor(0, 0, 0),

	MenuSelected:          tcell.NewRGBColor(255, 236, 181), // menu item hover #FFECB5, measured
	MenuHover:             tcell.NewRGBColor(253, 244, 191),
	MenuSelectedText:      tcell.NewRGBColor(0, 0, 0),
	MenuText:              tcell.NewRGBColor(27, 41, 62),    // CommandBarTextActive #1B293E
	MenuTextDim:           tcell.NewRGBColor(95, 102, 115),  // FileTabLastActiveGlyph #5F6673
	MenuLine:              tcell.NewRGBColor(155, 167, 183), // CommandBarMenuBorder #9BA7B7
	MenuTextHighlight:     tcell.NewRGBColor(41, 57, 85),
	PopupMenuShortcutText: tcell.NewRGBColor(27, 41, 62), // shortcuts match their label

	GridHeader:                tcell.NewRGBColor(255, 255, 255), // results grid header, measured
	GridRowAlt:                tcell.NewRGBColor(255, 255, 255), // SSMS grids have no zebra rows
	GridSelected:              tcell.NewRGBColor(51, 153, 255),
	GridBorder:                tcell.NewRGBColor(240, 240, 240), // GridLine #F0F0F0, measured
	GridNullText:              tcell.NewRGBColor(0, 0, 0),       // SSMS NULL: black on pale yellow
	GridNullBg:                tcell.NewRGBColor(255, 255, 225), // InfoBackground #FFFFE1
	GridEmphasisText:          tcell.NewRGBColor(0, 0, 0),
	GridHeaderText:            tcell.NewRGBColor(0, 0, 0),
	GridStatusBg:              tcell.NewRGBColor(240, 230, 140), // query status bar, Khaki #F0E68C
	GridStatusText:            tcell.NewRGBColor(0, 0, 0),
	GridInactiveSelectionBg:   tcell.NewRGBColor(232, 237, 242), // unfocused grid cell #E8EDF2, measured
	GridInactiveSelectionText: tcell.NewRGBColor(0, 0, 0),       // TextHighlight
	GridVerticalSeparatorRune: '│',
	GridHeaderJunctionRune:    '┼',
	ShowGridLeadingSeparator:  true,
	ShowGridTrailingSeparator: true,
	// Flat toolbar buttons on the command bar, not tooltip chips.
	ToolCellsAsTabs: true,

	EditorBg:            tcell.NewRGBColor(255, 255, 255),
	EditorCursor:        tcell.NewRGBColor(0, 0, 0),
	EditorKeyword:       tcell.NewRGBColor(0, 0, 255),
	EditorString:        tcell.NewRGBColor(255, 0, 0),
	EditorComment:       tcell.NewRGBColor(0, 128, 0),
	EditorNumber:        tcell.NewRGBColor(0, 0, 0),
	EditorLineNum:       tcell.NewRGBColor(43, 145, 175),  // VS2010 line numbers #2B91AF
	EditorCurrentLineBg: tcell.NewRGBColor(255, 255, 255), // VS2010 has no current-line band
	EditorMatch:         tcell.NewRGBColor(255, 232, 166),
	EditorMatchText:     tcell.NewRGBColor(0, 0, 0),
	EditorPairBg:        tcell.NewRGBColor(219, 224, 204), // VS2010 brace matching #DBE0CC
	EditorPairText:      tcell.NewRGBColor(0, 0, 0),
	EditorOperator:      tcell.NewRGBColor(128, 128, 128), // SSMS operators and punctuation #808080
	EditorBuiltin:       tcell.NewRGBColor(0, 128, 128),   // SSMS DBCC command names #008080
	EditorSystemObject:  tcell.NewRGBColor(0, 128, 0),     // SSMS system objects (sys.*) #008000
	EditorStoredProc:    tcell.NewRGBColor(128, 0, 0),     // SSMS system stored procedures #800000

	DialogBg:            tcell.NewRGBColor(240, 240, 240), // Windows ButtonFace
	DialogBorder:        tcell.NewRGBColor(142, 155, 188), // ToolWindowBorder #8E9BBC
	DialogTitle:         tcell.NewRGBColor(0, 0, 0),
	DialogTitleBg:       tcell.NewRGBColor(240, 240, 240),
	DialogOverlay:       tcell.ColorDefault, // Windows does not dim behind a dialog
	DialogText:          tcell.NewRGBColor(0, 0, 0),
	DialogTextDim:       tcell.NewRGBColor(109, 109, 109), // Windows GrayText #6D6D6D, measured
	DialogTextHighlight: tcell.NewRGBColor(0, 0, 0),       // group titles are black
	DialogLine:          tcell.NewRGBColor(220, 220, 220), // Options dialog group rule #DCDCDC, measured
	DialogAccent:        tcell.NewRGBColor(0, 102, 204),
	DialogError:         tcell.NewRGBColor(192, 0, 0),
	DialogWarning:       tcell.NewRGBColor(156, 87, 0),
	DialogSectionText:   tcell.NewRGBColor(0, 0, 0), // DialogText
	AlertDialogBg:       tcell.NewRGBColor(240, 240, 240),
	AlertDialogText:     tcell.NewRGBColor(0, 0, 0),
	// The Dialog* colours they fell back to.
	AlertDialogTitleText: tcell.NewRGBColor(0, 0, 0),
	TextDialogBg:         tcell.NewRGBColor(240, 240, 240),
	TextDialogText:       tcell.NewRGBColor(0, 0, 0),
	TextDialogHeading:    tcell.NewRGBColor(0, 102, 204),
	TextDialogBorder:     tcell.NewRGBColor(142, 155, 188),
	TextDialogTitleBg:    tcell.NewRGBColor(240, 240, 240),
	TextDialogTitleText:  tcell.NewRGBColor(0, 0, 0),

	// Each Container* equals its twin.
	ContainerDialogBg:                     tcell.NewRGBColor(240, 240, 240),
	ContainerDialogTitle:                  tcell.NewRGBColor(0, 0, 0),
	ContainerDialogTitleBg:                tcell.NewRGBColor(240, 240, 240),
	ContainerInputInactiveBg:              tcell.NewRGBColor(255, 255, 255),
	ContainerDropDownFieldBg:              tcell.NewRGBColor(255, 255, 255),
	ContainerDropDownListBg:               tcell.NewRGBColor(255, 255, 255),
	ContainerDropDownListText:             tcell.NewRGBColor(0, 0, 0),
	ContainerDialogListBg:                 tcell.NewRGBColor(255, 255, 255),
	ContainerDialogListInactiveSelectedBg: tcell.NewRGBColor(208, 230, 246),
	ContainerTabBarBg:                     tcell.NewRGBColor(240, 240, 240),

	ButtonBg:         tcell.NewRGBColor(232, 232, 232), // OK/Cancel face #E8E8E8, measured
	ButtonFg:         tcell.NewRGBColor(0, 0, 0),
	ButtonActive:     tcell.NewRGBColor(190, 230, 253), // stand-in: Windows marks focus by a #3399FF border only
	ButtonHover:      tcell.NewRGBColor(229, 241, 251),
	ButtonActiveText: tcell.NewRGBColor(0, 0, 0),

	InputBg:           tcell.NewRGBColor(255, 255, 255),
	InputFg:           tcell.NewRGBColor(0, 0, 0),
	InputBorder:       tcell.NewRGBColor(165, 172, 182), // text box border #A5ACB6, measured
	InputFocused:      tcell.NewRGBColor(51, 153, 255),
	InputInactiveBg:   tcell.NewRGBColor(255, 255, 255),
	InputInactiveText: tcell.NewRGBColor(0, 0, 0),

	TooltipBg:     tcell.NewRGBColor(241, 242, 247), // Windows 7 tooltip #FFFFFF->#E4E5F0, middle
	TooltipFg:     tcell.NewRGBColor(0, 0, 0),
	TooltipBorder: tcell.NewRGBColor(118, 118, 118),

	Success:   tcell.NewRGBColor(0, 128, 0),
	Error:     tcell.NewRGBColor(192, 0, 0),
	Warning:   tcell.NewRGBColor(156, 87, 0),
	Info:      tcell.NewRGBColor(0, 102, 204),
	AlertBg:   tcell.NewRGBColor(192, 0, 0),
	AlertText: tcell.NewRGBColor(255, 255, 255),

	// Activity Monitor: black plot, #008200 grid, forest-green fill, from the
	// SSMS 2014 Activity Monitor (sqlshack overview, not in the screenshot
	// folder). Series colours also label legends on white, so each reads on
	// both grounds.
	ChartCyan:        tcell.NewRGBColor(0, 156, 156),
	ChartGreen:       tcell.NewRGBColor(34, 139, 34), // Activity Monitor fill #228B22
	ChartYellow:      tcell.NewRGBColor(200, 140, 0),
	ChartBlue:        tcell.NewRGBColor(60, 120, 240),
	ChartRed:         tcell.NewRGBColor(224, 48, 60),
	ChartPurple:      tcell.NewRGBColor(176, 76, 200),
	ChartNeutral:     tcell.NewRGBColor(128, 128, 128),
	ChartGrid:        tcell.NewRGBColor(0, 130, 0), // Activity Monitor grid #008200
	ChartAxis:        tcell.NewRGBColor(0, 0, 0),
	ChartPlotBg:      tcell.NewRGBColor(0, 0, 0),
	ChartSectionBg:   tcell.NewRGBColor(188, 199, 216), // Activity Monitor section strip
	ChartSectionText: tcell.NewRGBColor(0, 0, 0),
	ChartHeading:     tcell.NewRGBColor(0, 0, 0),

	// Roles measured from SSMS 2012/2014 screenshots.
	PopupMenuBg:                    tcell.NewRGBColor(221, 227, 233), // SSMS menu gradient #E7EBEE->#D1D9E3: its midpoint #DDE3E9, measured
	PopupMenuBorder:                tcell.NewRGBColor(155, 167, 183), // CommandBarMenuBorder #9BA7B7
	PopupMenuSeparator:             tcell.NewRGBColor(190, 195, 203), // CommandBarMenuSeparator #BEC3CB
	PopupMenuSelectedBg:            tcell.NewRGBColor(255, 236, 181), // menu hover #FFECB5, measured (Tools menu, editor context menu)
	PopupMenuDisabledText:          tcell.NewRGBColor(128, 128, 128), // menu disabled text #808080, measured
	ContextMenuBg:                  tcell.NewRGBColor(240, 240, 240), // Object Explorer's flat WinForms menu #F0F0F0, measured
	ContextMenuText:                tcell.NewRGBColor(0, 0, 0),
	ContextMenuShortcutText:        tcell.NewRGBColor(0, 0, 0),       // no shortcuts in OE menus; a WinForms shortcut takes the label colour
	ContextMenuBorder:              tcell.NewRGBColor(229, 195, 101), // gold frame #E5C365, measured (E5C067-E7C363)
	ContextMenuSeparator:           tcell.NewRGBColor(142, 143, 152), // rule #8E8F98, measured row averages
	ContextMenuSelectedBg:          tcell.NewRGBColor(255, 237, 181), // hover #FFEDB5, measured
	ContextMenuSelectedText:        tcell.NewRGBColor(0, 0, 0),
	ContextMenuDisabledText:        tcell.NewRGBColor(109, 109, 109), // GrayText #6D6D6D (Start/Resume, measured darkest 5E6868)
	BackgroundText:                 tcell.NewRGBColor(255, 255, 255),
	ContentBg:                      tcell.NewRGBColor(255, 255, 255), // content panes are white tool windows
	ContentText:                    tcell.NewRGBColor(0, 0, 0),
	TabWellBg:                      tcell.NewRGBColor(41, 57, 85),    // EnvironmentBackground #293955
	TabWellText:                    tcell.NewRGBColor(255, 255, 255), // FileTabText
	TabWellGlyph:                   tcell.NewRGBColor(255, 255, 255),
	TabLastActiveBg:                tcell.NewRGBColor(215, 220, 228), // FileTabLastActiveGradientMiddle1 #D7DCE4
	TabLastActiveText:              tcell.NewRGBColor(0, 0, 0),
	TabBarBg:                       tcell.NewRGBColor(240, 240, 240), // results tab strip #F0F0F0, measured
	TabBarText:                     tcell.NewRGBColor(0, 0, 0),
	TabBarActiveBg:                 tcell.NewRGBColor(255, 255, 255), // selected results tab, measured
	TabBarActiveText:               tcell.NewRGBColor(0, 0, 0),
	InnerSplitterBg:                tcell.NewRGBColor(240, 240, 240), // editor/results splitter #F0F0F0, measured
	InnerSplitterText:              tcell.NewRGBColor(216, 216, 216), // a light rule only, measured tab border #D8D8D8
	InnerSplitterPlain:             true,
	TreeGlyphText:                  tcell.NewRGBColor(145, 145, 145), // Object Explorer expander, measured on SSMS 2014/Windows 10 (#909090-#949597)
	ButtonDisabledText:             tcell.NewRGBColor(162, 164, 165), // Windows 7 disabled button text #A2A4A5
	DialogButtonDisabledText:       tcell.NewRGBColor(162, 164, 165), // as ButtonDisabledText: one disabled button in every dialog
	CellTooltipBorder:              tcell.NewRGBColor(118, 118, 118), // the Windows 7 tooltip frame, as TooltipBorder
	GridHeaderBorder:               tcell.NewRGBColor(229, 229, 229), // results header bars #E5E5E5, measured (cells #F0F0F0)
	GridRowNumberText:              tcell.NewRGBColor(0, 0, 0),
	GridRowNumberBg:                tcell.NewRGBColor(255, 255, 255), // row numbers black on white, measured
	GridSelectionKeepsText:         true,                             // SSMS keeps selected text white
	ScrollTrackBg:                  tcell.NewRGBColor(240, 240, 240), // native Windows track #F0F0F0
	EditorSystemFunction:           tcell.NewRGBColor(255, 0, 255),   // SSMS system functions #FF00FF
	EditorLineNumBg:                tcell.NewRGBColor(240, 240, 240), // indicator margin #F0F0F0
	EditorInactiveSelectionBg:      tcell.NewRGBColor(220, 220, 220), // unfocused selection #DCDCDC
	EditorInactiveSelectionText:    tcell.NewRGBColor(0, 0, 0),
	DialogListBg:                   tcell.NewRGBColor(255, 255, 255), // Options page list, measured
	DialogListBorder:               tcell.NewRGBColor(130, 135, 144), // list frame #828790, measured
	DialogListInactiveSelectedBg:   tcell.NewRGBColor(208, 230, 246), // Windows 7 Explorer-style #D0E6F6
	DialogListInactiveSelectedText: tcell.NewRGBColor(0, 0, 0),
	DialogListSelectedBg:           tcell.NewRGBColor(51, 153, 255), // Windows 7 Highlight #3399FF
	DialogListSelectedText:         tcell.NewRGBColor(255, 255, 255),
	ControlMarkBg:                  tcell.NewRGBColor(255, 255, 255), // white box, measured
	MenuBarOpenTitleOnPopup:        true,                             // the open title joins its dropdown
	ControlFocusLabel:              tcell.NewRGBColor(0, 0, 0),       // Windows keeps a focused option's label black
	DropDownFieldBg:                tcell.NewRGBColor(255, 255, 255), // the combo is white like the text boxes
	DropDownListBg:                 tcell.NewRGBColor(255, 255, 255), // native Windows 7 combo list (dialogs); not measured
	DropDownListText:               tcell.NewRGBColor(0, 0, 0),
	DropDownListSelectedBg:         tcell.NewRGBColor(51, 153, 255), // Highlight #3399FF
	DropDownListSelectedText:       tcell.NewRGBColor(255, 255, 255),
	FrameBg:                        tcell.NewRGBColor(41, 57, 85),   // EnvironmentBackground #293955 between windows
	ControlFocusMark:               tcell.NewRGBColor(51, 153, 255), // focus #3399FF, as text boxes and combos
	TabGroupAsTabBar:               true,
	HideOutputLineNumbers:          true,                             // SSMS Messages is plain text
	DropDownListBorder:             tcell.NewRGBColor(130, 135, 144), // list frame #828790
	InfoBarBg:                      tcell.NewRGBColor(255, 255, 225), // Details path bar #FFFFE1
	InfoBarText:                    tcell.NewRGBColor(0, 0, 0),
	TabWellFillsRow:                true,
	TreeSelectionLabelOnly:         true,                             // SSMS highlights the label, not the indent
	ShowGridItemIcons:              true,                             // Object Explorer Details shows object icons
	GridHeaderRule:                 tcell.NewRGBColor(240, 240, 240), // the rule under the headings, as the gridlines #F0F0F0
	GridSelectionKeepsGridlines:    true,
	KPIValueBg:                     tcell.NewRGBColor(240, 240, 240),
	KPIValueText:                   tcell.NewRGBColor(0, 0, 0),
	ControlBracket:                 tcell.NewRGBColor(165, 172, 182), // as the text box border #A5ACB6
	InputCaretBg:                   tcell.NewRGBColor(0, 0, 0),
	InputCaretText:                 tcell.NewRGBColor(255, 255, 255),
	PropertyRowFocusBg:             tcell.NewRGBColor(208, 230, 246), // as DialogListInactiveSelectedBg #D0E6F6
	PropertyRowFocusText:           tcell.NewRGBColor(0, 0, 0),
	PropertyPaneBg:                 tcell.NewRGBColor(240, 240, 240),
	PropertyLabelText:              tcell.NewRGBColor(109, 109, 109),
	PropertyValueText:              tcell.NewRGBColor(0, 0, 0),
	CompletionBg:                   tcell.NewRGBColor(255, 255, 255), // SSMS 2012 IntelliSense list, measured
	CompletionText:                 tcell.NewRGBColor(0, 0, 0),
	CompletionSelectedBg:           tcell.NewRGBColor(255, 236, 181), // its selection #FFECB5 (the gradient's solid fill), measured
	CompletionSelectedText:         tcell.NewRGBColor(0, 0, 0),
	PopupMenuSeparatorInset:        true,
}

// active is the current palette. Package-level state with no lock: SetPalette
// and Active belong to the UI goroutine.
var active = Default

// SetPalette replaces the active palette. Call it on the UI goroutine, before
// the first Draw or between frames (a theme switch); every Style* function and
// every Active reader sees it from the next Draw on.
func SetPalette(p Palette) { active = p }

// Active returns the live palette, not a copy: read it, never write through it.
// A write would restyle every control behind SetPalette's back; change the
// palette with SetPalette. A pointer because ~130 call sites read it per frame
// and a Palette is large. UI goroutine only.
func Active() *Palette { return &active }

// WithContainerDialog runs fn, a container dialog's Draw, with each Container*
// role in place of its twin. UI goroutine only, as SetPalette.
func WithContainerDialog(fn func()) {
	saved := active
	defer func() { active = saved }()
	for _, t := range containerTwins(&active) {
		*t.role = *t.container
	}
	fn()
}

// containerTwins pairs each of p's Container* roles with the role it stands in
// for.
func containerTwins(p *Palette) []struct{ role, container *tcell.Color } {
	return []struct{ role, container *tcell.Color }{
		{&p.DialogBg, &p.ContainerDialogBg},
		{&p.DialogTitle, &p.ContainerDialogTitle},
		{&p.DialogTitleBg, &p.ContainerDialogTitleBg},
		{&p.InputInactiveBg, &p.ContainerInputInactiveBg},
		{&p.DropDownFieldBg, &p.ContainerDropDownFieldBg},
		{&p.DropDownListBg, &p.ContainerDropDownListBg},
		{&p.DropDownListText, &p.ContainerDropDownListText},
		{&p.DialogListBg, &p.ContainerDialogListBg},
		{&p.DialogListInactiveSelectedBg, &p.ContainerDialogListInactiveSelectedBg},
		{&p.TabBarBg, &p.ContainerTabBarBg},
	}
}
