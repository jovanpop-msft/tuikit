package theme

import "github.com/gdamore/tcell/v3"

// Functions, not vars, so they always reflect the live palette.

// On is the style with background bg and foreground fg: the one-off pair no
// named helper below covers, e.g. On(p.EditorBg, p.EditorKeyword).
func On(bg, fg tcell.Color) tcell.Style {
	return tcell.StyleDefault.Background(bg).Foreground(fg)
}

func StyleDefault() tcell.Style {
	return On(active.Background, active.Text)
}
func StylePanel() tcell.Style {
	return On(active.PanelBg, active.Text)
}
func StyleBorder() tcell.Style {
	return On(active.PanelBg, active.Border)
}
func StyleActiveBorder() tcell.Style {
	return On(active.PanelBg, active.BorderActive)
}
func StyleMenuBar() tcell.Style {
	return On(active.MenuBar, active.MenuText)
}

func StyleMenuBarOpen() tcell.Style {
	if active.MenuBarOpenText == tcell.ColorDefault {
		return StyleMenuBar()
	}
	return On(active.MenuBar, active.MenuBarOpenText)
}

func StylePopupMenu() tcell.Style {
	if active.PopupMenuText == tcell.ColorDefault {
		return StyleMenuBar()
	}
	return On(active.MenuBar, active.PopupMenuText)
}

func StylePopupMenuShortcut() tcell.Style {
	if active.PopupMenuShortcutText == tcell.ColorDefault {
		return StyleMenuDim()
	}
	return On(active.MenuBar, active.PopupMenuShortcutText)
}

// StyleMenuDim is secondary text on a MenuBar ground: shortcut hints, a tab's
// close mark, scroll arrows.
func StyleMenuDim() tcell.Style {
	return On(active.MenuBar, active.MenuTextDim)
}

// StyleMenuLine is a popup menu's frame and separators.
func StyleMenuLine() tcell.Style {
	return On(active.MenuBar, active.MenuLine)
}

// StyleActiveBlock is selected text on a solid BorderActive block: the text
// caret, the active tab, a splitter bar being dragged.
func StyleActiveBlock() tcell.Style {
	return On(active.BorderActive, active.SelectedText)
}

// StyleScrollThumb is a scrollbar thumb: a solid BorderActive cell whatever
// glyph it draws.
func StyleScrollThumb() tcell.Style {
	return On(active.BorderActive, active.BorderActive)
}

// StyleTitleActive is the focused panel's title bar and the active tab of a
// tab bar: StyleActiveBlock, bold.
func StyleTitleActive() tcell.Style {
	return StyleActiveBlock().Bold(true)
}

// StyleTitleInactive is an unfocused panel's title bar: the MenuBar ground.
func StyleTitleInactive() tcell.Style {
	return StyleMenuBar()
}

func StyleDisabled() tcell.Style {
	return On(active.MenuBar, active.TextDisabled)
}
func StyleStatusBar() tcell.Style {
	return On(active.StatusBar, active.StatusBarText)
}
func StyleStatusBarButton() tcell.Style {
	bg, fg := active.StatusBarButtonBg, active.StatusBarButtonText
	if bg == tcell.ColorDefault {
		bg = active.StatusBar
	}
	if fg == tcell.ColorDefault {
		fg = active.StatusBarText
	}
	return On(bg, fg)
}
func StyleSelected() tcell.Style {
	return On(active.TreeSelected, active.SelectedText)
}

// StyleTreeSelected is an ordinary selected tree row, independent of other
// controls' selection colours.
func StyleTreeSelected() tcell.Style {
	bg, fg := active.TreeSelectedBg, active.TreeSelectedText
	if bg == tcell.ColorDefault {
		bg = active.TreeSelected
	}
	if fg == tcell.ColorDefault {
		fg = active.SelectedText
	}
	return On(bg, fg)
}

// StyleTreeCurrent is a tree row marked current (TreeNode.Emphasis) when not
// selected.
func StyleTreeCurrent() tcell.Style {
	return On(active.PanelBg, active.TreeCurrentText).Bold(true)
}

// StyleTreeCurrentSelected keeps a current tree row distinct when selected,
// using the palette's readable foreground on its selection ground.
func StyleTreeCurrentSelected() tcell.Style {
	return On(active.TreeCurrentSelectedBg, active.TreeCurrentSelectedText).Bold(true)
}

// StyleMenuSelected is the highlighted row of a list on a MenuBar ground (menu,
// dropdown list, panel switcher). Not StyleSelected: Midnight Commander's
// selection is the same cyan as its menus, so the row would vanish.
func StyleMenuSelected() tcell.Style {
	return On(active.MenuSelected, active.MenuSelectedText)
}

// StyleMenuBarEmphasis is an emphasised word on a MenuBar ground, such as the
// dashboard header's instance name. Bold, because in the mc themes the only
// readable colour on the cyan bar is MenuText's own black.
func StyleMenuBarEmphasis() tcell.Style {
	return On(active.MenuBar, active.MenuTextHighlight).Bold(true)
}

// StyleAlert is a status line that must not read as routine: the results
// status line when Max fetch rows cut a result short.
func StyleAlert() tcell.Style {
	return On(active.AlertBg, active.AlertText).Bold(true)
}
func StyleSearchMatch() tcell.Style {
	return On(active.EditorMatch, active.EditorMatchText)
}
func StyleDialog() tcell.Style {
	return On(active.DialogBg, active.DialogText)
}

// StyleDialogDim is secondary dialog text: hints, notes, unfocused values.
func StyleDialogDim() tcell.Style {
	return On(active.DialogBg, active.DialogTextDim)
}

// StyleDialogLine is a dialog's separator rules and its scrollbar track.
func StyleDialogLine() tcell.Style {
	return On(active.DialogBg, active.DialogLine)
}

// StyleDialogAccent is an accented dialog word: a checked mark, a selected
// radio, a section or key label.
func StyleDialogAccent() tcell.Style {
	return On(active.DialogBg, active.DialogAccent)
}

// StyleDialogError is an error or validation message inside a dialog.
func StyleDialogError() tcell.Style {
	return On(active.DialogBg, active.DialogError)
}

// StyleDialogWarning is a dialog message that cautions rather than fails: a
// search with no match, a filter that can't apply yet.
func StyleDialogWarning() tcell.Style {
	return On(active.DialogBg, active.DialogWarning)
}

// StyleDialogHighlight is emphasised dialog text: a section title, the current
// entry of a list on a dialog ground.
func StyleDialogHighlight() tcell.Style {
	return On(active.DialogBg, active.DialogTextHighlight)
}
func StyleButton() tcell.Style {
	return On(active.ButtonBg, active.ButtonFg)
}
func StyleButtonActive() tcell.Style {
	return On(active.ButtonActive, active.ButtonActiveText)
}
func StyleInput() tcell.Style {
	return On(active.InputBg, active.InputFg)
}

// StyleToolCellSelected is a selected ToolRow cell: the active tab's look on a
// ToolCellsAsTabs palette, else MenuSelected in bold. A bar a selected cell
// opened (a Find row) takes the same ground, so the two read as one.
func StyleToolCellSelected() tcell.Style {
	if active.ToolCellsAsTabs {
		return StyleTitleActive()
	}
	return StyleMenuSelected().Bold(true)
}

// StyleToolbarInput is a text field's box on a toolbar row: ToolbarInputBg/Fg,
// or the ordinary input colours when the palette leaves them unset.
func StyleToolbarInput() tcell.Style {
	bg, fg := active.ToolbarInputBg, active.ToolbarInputFg
	if bg == tcell.ColorDefault {
		bg = active.InputBg
	}
	if fg == tcell.ColorDefault {
		fg = active.InputFg
	}
	return On(bg, fg)
}

// StyleInputSelected keeps text selection visible when inputs share the
// generic selection background, without changing tree or grid selections.
func StyleInputSelected() tcell.Style {
	if active.TreeSelected == active.InputBg {
		return On(active.InputFg, active.InputBg)
	}
	return StyleSelected()
}

// StyleControlDisabled is a switched-off dialog control (text field, check box,
// radio group). It drops the background entirely, not just dims text, so live
// controls are obvious at a glance.
func StyleControlDisabled() tcell.Style {
	return On(active.DialogBg, active.DialogTextDim)
}

// StyleButtonDisabled keeps the button's ground — with no border, dropping it
// would leave nothing visible — and dims only the label.
func StyleButtonDisabled() tcell.Style {
	return On(active.ButtonBg, active.TextDim)
}
func StyleGridHeader() tcell.Style {
	return On(active.GridHeader, active.GridHeaderText).Bold(true)
}
func StyleGridRow() tcell.Style {
	return On(active.PanelBg, gridText())
}
func StyleGridRowAlt() tcell.Style {
	return On(active.GridRowAlt, gridText())
}
func StyleGridItem() tcell.Style {
	fg := active.GridItemText
	if fg == tcell.ColorDefault {
		fg = gridText()
	}
	return StyleGridRow().Foreground(fg)
}
func gridText() tcell.Color {
	if active.GridText == tcell.ColorDefault {
		return active.Text
	}
	return active.GridText
}
func StyleGridEmphasis() tcell.Style {
	fg := active.GridEmphasisText
	if fg == tcell.ColorDefault {
		fg = gridText()
	}
	return On(active.PanelBg, fg)
}
func StyleGridSelected() tcell.Style {
	return On(active.GridSelected, active.SelectedText)
}

func StyleGridInactiveSelected() tcell.Style {
	bg := active.GridInactiveSelectionBg
	if bg == tcell.ColorDefault {
		bg = active.GridRowAlt
	}
	return On(bg, active.TextHighlight)
}

func StyleEditorCurrentLine() tcell.Style {
	bg := active.EditorCurrentLineBg
	if bg == tcell.ColorDefault {
		bg = active.GridRowAlt
	}
	return On(bg, active.Text)
}

// StyleGridStatus is a results grid's status line, SSMS's yellow execution
// status bar; the toolbar's tooltip wears it too.
func StyleGridStatus() tcell.Style {
	return On(active.GridStatusBg, active.GridStatusText)
}

// StyleChartPlot is a chart's plot-area background; stacked columns' partial
// top cells blend against it.
func StyleChartPlot() tcell.Style {
	return On(active.ChartPlotBg, active.ChartAxis)
}

// StyleChartGrid is the muted `·` dot grid and `┆` time divisions.
func StyleChartGrid() tcell.Style {
	return On(active.ChartPlotBg, active.ChartGrid)
}

// StyleChartAxis is the Y-axis value and time labels.
func StyleChartAxis() tcell.Style {
	return On(active.PanelBg, active.ChartAxis)
}

// StyleTooltip is a popup readout's body, shared by toolbar buttons.
func StyleTooltip() tcell.Style {
	return On(active.TooltipBg, active.TooltipFg)
}

// StyleTooltipBorder is a tooltip's frame.
func StyleTooltipBorder() tcell.Style {
	return On(active.TooltipBg, active.TooltipBorder)
}

// StyleChartSection is a dashboard section's title strip.
func StyleChartSection() tcell.Style {
	return On(active.ChartSectionBg, active.ChartHeading)
}

// StyleChartSectionText is neutral text on a dashboard section strip.
func StyleChartSectionText() tcell.Style {
	return On(active.ChartSectionBg, active.ChartSectionText)
}

// StyleChartTitle is a chart panel's heading, e.g. "SQL SERVER WAITS".
func StyleChartTitle() tcell.Style {
	return On(active.PanelBg, active.ChartHeading)
}
