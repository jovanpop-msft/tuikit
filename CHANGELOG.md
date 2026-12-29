# Changelog

All notable changes to tuikit are documented here, newest first, from
`v0.1.0` onward. `RELEASE.md` carries the current release only, as a short
summary of the entry below it.

## v0.3.1

A release driven by goSSMS's editor and its SSMS-style themes: a much fuller
text editor, undo in input fields, multi-file and native file pickers, two new
palettes with many optional palette roles, and a long list of fixes. No
exported API is removed, but some behaviour changes (see *Migrating*).

### Migrating

- **`RadioBox` arrows move a cursor, not the choice.** Space, Enter (off the
  current choice) or a click chooses, so stepping through a form no longer
  changes a group it passes. A host that relied on `OnChange` firing from the
  arrows gets it on Space or Enter now.
- **Editor tabs stay in the text.** `SetText`, `Paste`, Replace and completion
  no longer turn tabs into spaces, which changed values inside string
  literals. A host that edits code calls `SetTabExpansion` to expand the tabs
  outside its data spans.
- **Editor keys.** Home goes to the first non-blank character, then column 0.
  Tab indents to the next indent stop. PgUp/PgDn move the view and the caret
  together. A key with no binding leaves the selection alone; Escape drops it.
  Enter trims the blanks it would strand and copies the line's leading
  whitespace as it is.
- **Editor gutter.** A press selects its line and a double-click the block
  (`OnBlockClick`); before, a single press picked the block.
- **Find/Replace.** In a regular-expression search the replacement expands
  `$1`, `${name}`, `$$` and `\n`, `\r`, `\t`, `\\`. "In selection only"
  with no selection, or one lost to an edit, replaces nothing.
- **`InputField` undo.** A field with history now claims Ctrl+Z, Ctrl+Y and
  Ctrl+Shift+Z, so a `PropertySheet` reverts the page only from a field with
  none. Paste drops the byte order mark and zero-width spaces.
- **Palettes.** `theme.Palette` has many new fields, all optional. Keyed
  literals and copies of a built-in are unaffected; unkeyed literals no longer
  compile. `DialogWarning` is darker in Light, MC and MCRetro.
- The gokit requirement is now `v0.0.4`, and `slicex` is used besides
  `textenc`.

### New

- **Editor.** Token-pair highlighting (`SetPairFinder`), underlines
  (`SetUnderliner`), visible invisible characters (`SetMarkInvisibles`),
  custom word rules (`SetWordRune`), line copy and cut with no selection
  (`CopyLine`, `CutLine`, `core.ClipboardLineTarget`), `CanUndo`/`CanRedo`,
  `BreakUndoRun`, `LineCount`, `CursorColumn`, `SelectionText`, `FindSelected`,
  `HasSearchScope`, `SearchWrapped`. A double-click drag extends by whole
  words.
- **InputField.** Undo and redo (`Undo`, `Redo`, `CanUndo`, `CanRedo`),
  Shift+click and drag selection, double-click word selection.
- **Dialogs.** `FileDialog.ShowOpenMulti`, `ShowFolder` and the native
  `ShowNativeOpen`/`OpenMulti`/`Save`/`Folder` pickers with a `NoNative`
  opt-out and `PickNativeFolder`; `ShowConfirmScriptDefaultNo`,
  `ShowTypedConfirmScriptOption`; `TaskProgress` hosted in a `ModalDialog`.
- **Property sheets.** `FormDialog` wrapped status rows and task progress
  (`StatusRows`, `ShowTaskProgress`), `Label`, `NotAdded`, `Form.SetPane`,
  `ToggleGridRow.SetRowReadOnly`, `PropertySheet.SetScriptChanges`.
- **Controls.** `ContextMenu.Showing`, `MarkContext` and `SetPass`;
  `HeaderBar.Badge` and `ActionAfterLeft`; `ToolCell.LiveID`;
  `GridData.Compare`; `DataGrid.ShowParentRow`; `TreeNode.Bold`.
- **Containers.** `ChartSections.PanelAt`, `ChartPanelMinWidth`,
  `GridDetailView.ReserveField`, `ReportNode.ToolsText`.
- **Layout and core.** A hover preview and `ListTitle` rows in
  `PanelManager`'s tab drop-down; `Splitter.SetActiveSide` and `SetInner`;
  `core.BoxArms`/`BoxArmsOf`/`BoxRune`, `WordBoundsBy`.
- **Theme.** `Classic` (SSMS 2012/2014) and `Norton` (Norton Commander 5)
  palettes, and optional roles for dialogs, menus, context menus, tabs, tree,
  grid, editor, completion, splitters and property panes, each with a `Style*`
  helper. An unset role falls back to what was drawn before.
- **tuikittest.** `Screen.EventQ`.

### Fixes

- **Editor:** completion popup follows edits, selection and search; undo
  restores the selection it was made with; search and replace scroll the match
  into view and keep their scope; Replace All on a long line is no longer
  quadratic; block editing, indenting, comment toggling and wide-cluster
  caret positions.
- **DataGrid:** columns widen for rows scrolled into view; a refresh keeps the
  column scroll; a needless column scroll is dropped; no horizontal scrollbar
  for a filled last column that fits; a declined key (Tab) keeps the
  selection; a double-click beside the columns does nothing; right-click after
  a Ctrl+click unmark acts on the clicked row.
- **PropertySheet and forms:** long and load-error messages wrap to four rows;
  a form scrolls from inside its column rows; F5 keeps keyboard focus on the
  page; `ListEditor` refuses to save text typed but not added.
- **Dialogs:** messages wrap to the box a narrow screen leaves; a
  confirmation's checkbox stays visible under a long message; a listed file
  with outer spaces or a leading quote opens.
- **DropDown:** an open list is drawn whole when the dialog clips it, and
  presses on its frame stay off the widgets under it.
- **Numbers and legends:** a widened number field shows every digit; a chart
  legend falls back to short labels before it loses an entry.
- **ToolRow:** a press runs the command drawn under it; opening More after the
  row lost cells no longer panics.

### Changes

- Menus, tabs, lists, splitters, titles and other surfaces draw through the new
  palette roles.
- `TabGroup`'s selected tab follows `TabGroupAsTabBar` where a palette sets it.
- Internal cleanup shares the choice rows' gate and duplicated dialog, editor
  and highlighter code, and moves junction runes from `layout` to `core`.

## v0.3.0

A large composition release driven by goSSMS moving its own screen plumbing
into the library: a new `containers` package, child-hosting tabs, an event
loop, native grid sorting and many new form, menu and toolbar capabilities.
No exported API is removed, but some behaviour changes (see *Migrating*).

### Migrating

- `MenuBar.HandleKey` now opens the bar on **F10** while closed (Shift+F10
  still falls through). A host that binds F10 itself must handle it first.
- A framed `PanelManager` now tells its `Activatable` panel whether the
  workspace has focus (`SetActive(false)` on blur) and draws the active tab
  inactive. Call `Focus(true)` on the manager when the workspace has focus.
- `MenuBar` and `ContextMenu` dismiss on a *fresh* press only: a held
  Button1 dragged outside is consumed and the menu stays open.
- `PropertySheet.Refresh` does nothing while applying; a `ConfirmDiscard`
  `proceed` expires when the showing, load or form changes; an accepted
  refresh drops the old form at once, even if the reload then fails.
- A read-only `Editor` no longer undoes or redoes.
- `dialogs.ButtonLayout` is now an alias of `widgets.ButtonLayout`; source
  compatible.
- The gokit requirement is now `v0.0.3`.

### New

- **`containers` package.** `ReportRegions` (borrowed sectional reports),
  `GridDetailView`, `Panes`, `InfoPane`, `ChoiceSelector`/`ChoicePicker`,
  `ChecklistSelector` and `ChartSections` with an optional side panel.
- **Tabs and grids.** `TabGroup` hosts persistent child pages with shared
  content; `GridTabs` builds read-only DataGrid pages; `HeaderBar`,
  `HierarchyProjection`, `GridGroupBinding`; `TabBar.SummaryView`.
- **DataGrid.** Native views and sorting (`SetView`, `SetSortedView`,
  `SetSortedViewPreservingView`, `ApplySort`, `SetSort`, `OnSortRequest`,
  `OnSortChanged`, `CanSort`), keyed refresh and `SourceRow`;
  `ClipboardCopyText`/`CanClipboardCopy`; `CellAltTextSource`;
  `DismissOverlay`, `FocusParent`, `OnSourceChanging`.
- **Menus.** App-wide shortcuts (`MenuItem.Global`,
  `MenuBar.DispatchShortcut`, `OnShortcutDisabled`, `core.Chord`/`ParseChord`);
  `MenuBar.SetToolbar` shares the menu row with a `Toolbar`;
  `MenuItem.NoteText`; `HandleMouseWithFresh`.
- **ToolRow.** Keyboard focus and activation, `LayoutCompact`,
  `LayoutWithText`/`DrawWithText`, `ToolCell.ID`/`Gate`/`AlignRight`/`Link`,
  `ShowMenu`, `RunID`, `DrawOnGround`.
- **Forms.** `FormDialog`, `FieldRow`, `FieldsRow`, `ColumnsRow`,
  `FilterGrid`, `StatusAction`, `BindGridSelection`, `BindGridMove`,
  `StaticBlock.BindGrid`; `Form.SetRows`, `Reset`, `FocusField`, `FocusRow`,
  `SetAutoLabelWidth` and previews of clipped static values; copyable
  `StaticRow`.
- **Widgets.** `ButtonGroup` (with modal footer binding), typed
  `BindDropDown`/`BindRadioBox`, `StateRegion`, `PassiveTable`, `FactList`,
  `DrawProgressBarStyled`, toolbar-hosted `InputField`.
- **Charts.** Cached `ChartCanvas`, titled `Panel` composition, `DrawHit`
  adapters, `PlotHit.SnapshotIndex`, `VBarChart.Legend`.
- **Editor.** `OnBlockClick` for triple-click and gutter block selection.
- **Core, layout, loop.** `FocusGroup`, `FocusEntrant`, `TreeNav`,
  `TabDirection`, `IsContextMenuKey`, `ReleaseMouse`, `Gesture.Cancel` and
  `ArmButton`, `LinePane.Omitted`, `FormatClockSeconds`,
  `layout.TitleFrame`, `loop.EventLoop`, `loop.RunLatest`;
  `TextDialog.SetLines`, `DrawSectionRule`.
- **Theme.** `ToolCellsAsTabs`, `ToolbarInputBg`/`Fg`, `RaisedStyle`,
  `StyleToolCellSelected`, `StyleToolbarInput`, `StyleInputSelected`.

### Fixes

- **Held input:** a press no longer acts on a popup, menu, panel, form or
  grid source that replaced its original target; unclaimed Form presses no
  longer swallow the next click.
- **PropertySheet:** replaced or discarded forms release input and capture.
- **FileDialog:** a bare drive (`C:`) and a rooted path (`\Temp`) resolve
  on the right drive.
- **PanelManager:** a click in the combo after a resize could select past the
  end and panic.
- **Splitter:** `FirstRect`/`SecondRect` stay in bounds at zero size.
- **Keyboard:** Shift+Tab reported as Tab with Shift moves backwards in
  dialogs and sheets; Ctrl/Alt+Tab is left to the host.
- **TabGroup:** an unfocused paged group no longer switches tabs on
  navigation keys; stray releases and hover-leave events.
- **DataGrid:** a grid under three rows ignores clicks on the header it did
  not draw.
- **Menus:** disabled cascades no longer open; a shortcut that does not fit
  is omitted instead of cut.
- **Text selection** stays visible where inputs share the selection colour.
- **ProgressDialog** releases the work context before reporting completion.

### Changes

- DataGrid opens its cell menu on Shift+F10 and the Menu key too, with the
  first item highlighted.
- `TreeView` and other flattened trees share `core.TreeNav`.
- `ButtonsRow` and modal button rows are built on `ButtonGroup`.
- `go-colorful` updated to 1.5.0.

## v0.2.2

A feature release driven by goSSMS's framed workspace: one continuous border
across panels and splitters, passive grid previews, depth-aware tree padding
and a uniform tool row. No breaking change; every new behaviour is opt-in.

### New

- **Continuous workspace frame.** `PanelManager.SetFramed` draws one border
  sharing the tab row; framed children lose two columns and one row.
  `Splitter.SetJoinedFrames` lets two framed panes share the bar as one
  border. `LayeredPanel` separates `Draw` content from `DrawOverlay` so the
  host can join frames first. `SetFrameEdges`, `SetFrameRight` and
  `SetFrameBottom` on `DataGrid`, `Editor`, `ListBox`, `Form` and `EditorRow`
  shade scrollbar tracks along the frame; `core.DrawScrollbarTrack` and
  `DrawScrollbarHTrack` serve other hosts.
- **DataGrid.** Passive clipped-cell previews (`SetCellTooltips`,
  `CellTooltipSource`, `ClearCellTooltip`, forwarded by `PermutedSource`);
  `CellForegroundSource` for per-cell item colour; `SetLeadingSeparator` and
  `SetTrailingSeparator`; `ShowText`; configurable header junction
  (`core.GridHeaderJunctionRune`).
- **TreeView.** `SetContentLeftPadding` and `SetRootContentLeftPadding`
  (depth-aware padding), `SetInsetScrollbar`, `SetHideInactiveSelection`;
  `core.OffsetTextDrawnAt` reports whether a text offset is drawn.
- **ToolRow.** `Uniform` slot layout, `Numbered`, `MaxVisible`, `KeepFirst`,
  `OverflowAbove`, several `Shorts` per cell, `RunPosition`, `DrawStatus` and
  `Uniformed`; contextual footer status bars with button styling.
- **Input.** `InputField.SetRightAligned` and `InputKind` restrict a field to
  text or numeric input; `TextRow` forwards both.
- **Misc.** `MenuItem.AltKey` binds Alt plus a rune while the menu is open;
  `StackedBar.Format` formats the total; `Editor.SelectionStartCol`.
- **Palette roles:** `StatusBarButtonBg`, `StatusBarButtonText`,
  `StatusBarSpacerPrefix`, `GridItemText`, `GridHeaderJunctionRune`,
  `ShowGridLeadingSeparator`, `ShowGridTrailingSeparator`, with
  `StyleStatusBarButton` and `StyleGridItem`. Unset roles follow the live
  footer and text colours.

### Fixes

- **Charts:** Y-axis labels align and small-scale ticks are distinguishable.
- **Popups and dropdowns:** border corruption, and input lost in a retained
  viewer's dropdown.
- **Layout:** framed workspace boundaries and narrow widget scrolling.
- **TreeView:** double-click on a clipped wide glyph; padding clicks are
  retained as inert gestures.
- **core.Pad** closes a trailing Prepend character instead of leaving a
  half-open cluster.

### Changes

- Line endings are normalised by gokit `textenc`; the gokit requirement is
  now `v0.0.2` and the `replace` is commented out for the release.
- `ToolRow` overflow shortcuts and slot widths follow the uniform layout.
- `golang.org/x` dependencies updated (`sys` 0.51, `term` 0.49, `text` 0.45).
- README slimmed; design principles moved to ARCHITECTURE.md.

## v0.2.1

A feature release driven by goSSMS's Midnight Commander-style presentation and
Fabric activity monitoring: connected tree branches, a DataGrid parent row,
display-only cell prefixes, a palette-driven MC Retro theme, and chart and
toolbar refinements. No breaking change: every new behaviour is opt-in or
falls back to the previous look.

### New

- **Connected tree branches.** `TreeView.SetConnectedBranches(true)` draws
  plain three-column branches beneath parent content; classic rendering stays
  the default. `TreeModel.RebuildWithConnectedBranches` publishes the mode and
  the replacement rows together, so horizontal scroll is never clamped against
  obsolete widths. Drawing, width measurement, mouse targets and menu anchors
  share one geometry.
- **core tree-prefix helpers.** `AppendTreePrefix`, `TreePrefixRow`,
  `TreePrefixLayout` (`PrefixColumns`, configurable `LevelWidth`),
  `TreeMarker`, `ClippedTextWidth` and `PrefixTextLine` (grapheme-safe,
  bounded joining of a prefix and text). Hosts with other row widths can use
  the formatter without adopting `TreeView`'s input policy.
- **DataGrid parent row.** When `Palette.GridShowParentRow` is set and the host
  wires `OnParentClick`, a `/..` (`UP--DIR`) row replaces the header
  separator. Double-click or Enter activates it; Up from the first row focuses
  it and Down returns. It is never copied, sorted or counted as data.
  `CanNavigateParent` gates the action, `ParentRowAt` and
  `ResetParentClickPair` serve the host, and `CursorCell`/`SetCursorCell`
  keep the remembered data position while the parent has focus. An empty
  source selects the parent automatically.
- **Cell decoration.** `CellPrefixSource` adds display-only prefixes that take
  part in column sizing but not in `Row`, copy, Show Value or numeric
  classification. `CellEmphasisSource` colours important cells independently
  of selection. `PermutedSource` forwards both with their rows.
- **theme.MCRetro** and new palette roles: `GridText`, `GridEmphasisText`,
  `GridInactiveSelectionBg`, `GridVerticalSeparatorRune`, `GridShowParentRow`,
  `GridFolderPrefix`, `EditorCurrentLineBg`, `MenuBarOpenText`,
  `PopupMenuText`, `PopupMenuShortcutText`, `ChartSectionText`, with styles
  `StyleGridEmphasis`, `StyleGridInactiveSelected`, `StyleEditorCurrentLine`,
  `StyleMenuBarOpen`, `StylePopupMenu`, `StylePopupMenuShortcut`,
  `StyleChartSectionText` and `GridVerticalSeparatorRune()`. Unset roles
  inherit the live `Text`, `GridRowAlt`, `MenuText` or `MenuTextDim`, so
  custom palettes keep their look.
- **Charts.** `AgeUnit` on `HistoryChart` and `StackedHistory` expresses ages
  in explicit units (seconds, minutes, hours, days). `Pin.Caption` renames the
  readout heading without changing the pin's identity; `Pin.DrawFitted`
  shortens captions and drops trailing rows to fit, with optional footer rows,
  and never clips values.
- **ToolRow.** `ToolCell.KeepVisible` hides ordinary cells first on overflow;
  `MinWidth` reserves columns; `DrawWithStyle` draws with a host bar style.

### Fixes

- **Charts:** NaN and ±Inf are no sample. A stack skips them, an automatic
  scale ignores them and readouts show `n/a`. Before, one bad value drew
  later series as 0 cells or made the scale infinite.
- **ToolRow:** overflow priority, minimum widths, and hidden-cell menus that
  now anchor under More.
- **DataGrid:** a `SetSelectedRow`/`SetSelectedCell` made before the first
  layout scrolls into view at the first `SetBounds` (a property sheet opened on
  row 240 of 400 showed the top).
- **InputField and editor:** a wide caret cluster is fully visible after
  horizontal scrolling.
- **DataGrid sort:** display prefixes and emphasis follow rows through the sort
  permutation; undisplayed tails of large cells are not copied when clipping.
- **Menus:** open-bar and popup labels honour the new palette roles.

### Changes

- Time axes label the full visible span at the left edge, the sample time
  under the rightmost column, and an age at each divider; the age format comes
  from the oldest column so every divider uses the same units.
- `DataGrid` and `PropertiesDialog` column separators read
  `Palette.GridVerticalSeparatorRune` live; unset or invalid keeps ASCII `|`.
- `Palette.GridText` sets ordinary grid text independently of panel text; unset
  inherits `Text`, so existing themes are unchanged.

## v0.2.0

A bug-fix and polish release driven by goSSMS's Object Explorer: grapheme
icons and readable selection colours in `TreeView`, column state that follows
header text in `DataGrid`, and a sweep of press-versus-drag gesture fixes.
No breaking change; one behaviour change for `DataGrid` hosts (below).

### Migrating

- `DataGrid.SetSourcePreservingView`, `SetDataPreservingView`,
  `SetSourceKeepingSelection` and `SetSourceReordered` carry column state by
  header text, not by index: dragged widths, alignments, the sort indicator,
  the cursor's column and a block's columns stay on the column they were on
  when one is inserted or removed ahead of it (the n-th occurrence of a
  repeated header pairs with the n-th). A renamed column starts at its
  defaults, and a column that is gone takes its state with it: the cursor
  moves to the nearest surviving column to its left, and a block spanning a
  removed or newly inserted column collapses. A host that guarded a changed
  column set with `SetSource` can drop the guard. Row state is unchanged.
- `theme.Palette` has five new tree fields (`TreeSelectedBg`,
  `TreeSelectedText`, `TreeCurrentText`, `TreeCurrentSelectedBg`,
  `TreeCurrentSelectedText`). A custom palette that leaves them unset keeps
  its old look: each falls back, field by field, to `TreeSelected` /
  `SelectedText` and the existing text roles.

### New

- **`TreeNode.IconText`** overrides `Icon` with a grapheme cluster (an emoji
  with a variation selector). Rows, scrolling and mouse hit bounds use the
  cluster's real width; loading placeholders keep it. Legacy rune icons keep
  the allocation-free `RuneWidth` path.
- **`TreeNode.Emphasis`** marks a row current: bold, and distinct from an
  ordinary selected row; it wins over `Dim`.
- **Tree styles:** `theme.StyleTreeSelected`, `StyleTreeCurrent`,
  `StyleTreeCurrentSelected` and the palette fields above: white on blue for a
  selected row, yellow on blue for a selected current row, in every built-in
  theme. `StyleSelected` is unchanged, so menus, lists, grids and editors look
  as before.
- **DataGrid:** `SetSourcePreservingViewKeyed` and
  `SetSourceKeepingSelectionKeyed` take a stable key per column instead of the
  header text, for hosts whose headers repeat or are renamed.
- **TreeView.NodeIDAt(x, y)** returns the node under a screen cell.
- **core.Viewport:** `Visible`, `MaxX`, `MaxY`.

### Fixes

- Scrollbars: a drag starts only on a fresh press on the bar. A row press
  dragged onto the bar column no longer grabs the thumb and jumps the offset
  (`HandleScrollbarDrag`/`DragH`, `Viewport.HandleScrollbars`, the dialogs'
  `TrackPress`, `PanelManager`'s combo bar).
- Button, checkbox and radio box ignore a click that began elsewhere and was
  dragged onto them; `Toolbar` claims every `Button1` so a press on a gap or
  divider dragged onto a button does not fire it.
- `ValueViewer`: a selection drag that crosses Close no longer closes the
  popup; only a fresh press on Close does. A gesture never survives into the
  next showing.
- Editor: a block Backspace/Delete removing a wide glyph that straddles the
  block's left edge left the cursor past the row's end, and Esc then a typed
  key panicked. The cursor is clamped, and the block keeps its column.
- `LogFeed`: row totals stay correct across evictions; lines are stored
  oldest first, so recording is amortized O(1).
- `Viewport`: scrollbar maths and visibility with bars drawn inside the rect.
- `TreeView` keeps emphasis colour on the selected row; selected text is
  readable in Light and the mc themes.
- `ListBox` and `DropDown` scrollbar drags follow the same fresh-press rule.

### Changes

- `DataGrid.SetSourcePreservingView`, `SetDataPreservingView`,
  `SetSourceKeepingSelection` and `SetSourceReordered` map column state by
  header text (see Migrating).
- `TreeView` mouse handling moved to `controls/treeview_mouse.go` and is
  routed by zone (title button, scrollbars, wheel, rows) on one gesture.
- `ARCHITECTURE.md` § Mouse gestures documents `ValueViewer` as a gesture
  router and the fresh-press rule for scrollbars.

## v0.1.0

The first release with a stable shape for the dialog stack. Dialogs no longer
take a screen at construction: `dialogs.Stack` hands every registered dialog
its screen, so a host builds dialogs lazily and registers them on demand.
The release also adds the `clipboard` and `loop` packages, a `TreeModel`, a
drag-and-drop carrier, chart pins and readouts, a dozen ready-made dialogs and
the property-sheet building blocks goSSMS had been keeping to itself.
**Breaking** (one change, below).

### Migrating

- Dialog constructors lose their `tcell.Screen` argument:
  `NewAlertDialog`, `NewConfirmDialog`, `NewFileDialog`, `NewProgressDialog`,
  `NewPromptDialog`, `NewPropertiesDialog`, `NewTypedConfirmDialog` and
  `propsheet.NewPropertySheet(title)`. Call `Stack.SetScreen(screen)` once;
  it passes the screen to every dialog registered, including those registered
  later.
- `ModalDialog.InitModal(title, w, h)` loses its screen too. A custom dialog
  embedding `ModalDialog` drops the argument; one that read the screen after
  construction gets it from `ModalDialog.SetScreen`/`Screen()` once the stack
  has set it (nil before then, for a dialog built without a stack).
- `Stack.Sync` now stacks newly opened dialogs by the order they were shown
  (`ModalDialog.ShowOrder`), not the order they were registered.

### New

- **`clipboard` package.** `Write`/`Read` through pbcopy, wl-copy, xclip or
  xsel, and the Win32 `CF_UNICODETEXT` path on Windows (the library's one
  GOOS-suffixed file). `Dispatcher` runs Copy/Paste off the UI goroutine:
  newest copy wins, a paste waits for an earlier copy, bracketed paste arrives
  as one edit, the OSC 52 reply is handled. `PasteBuffer`, `StripBOMs`,
  `TerminalLikely`.
- **`loop` package.** `Poster` (post from any goroutine, one coalesced wake
  per burst, `Drain`, `Close`), `Latest` (latest-only loads), `Runner`
  (`Go`/`GoRepair`/`GoOnce`/`FanOut`/`Tick`, panics reported not fatal) and
  `Tasks`/`Task` for non-modal background work.
- **Dialogs:** `MessageDialog`, `TextDialog`, `ListDialog`, `LogDialog`,
  `FindReplaceDialog`, `KeyDiagnosticsDialog`; `ProgressDialog.Run` owns a
  background job, its cancel and its report; `DrawTaskProgress`,
  `DrawSectionHeading`; `Lazy`, `Replace` and `Built` build dialogs on demand;
  `FieldRing`, `RingMouse` and the focus-ring helpers for flat-ring dialogs;
  `PropertiesDialog` gains cursor navigation, selection and clipboard.
- **Editor:** `PrependLines`, `LogFeed` (a read-only log's buffer),
  current-line highlight, `FindAtCursor`, `SetReplacement`,
  `SelectedLineRange`, search that works inside a selection and keeps its
  match across edits, hanging-indent wrap, `CompletionItem.Soft`
  (suggestion mode: Tab commits, Enter is a newline) and extended completion
  edits.
- **Controls:** `TreeModel`/`TreeItem`/`TreePlaceholder` (a lazily loaded
  tree with stable node IDs), `TreeView.SetCloseButton`, `TabBar` (a one-row
  strip with a right-aligned cell), `ToolRow` gate functions and overflow
  menu, `ChoiceItems`/`CheckItems`/`SortMenuItems`, toggle menu items and
  toolbar buttons, `ContextMenu.SetRefresh`, `DataGrid` column alignment and
  auto-align, Ctrl+click row marks that survive a sort, and
  `SetSourceReordered`/`PermutedSource` for a re-sort that keeps selection.
- **Core:** `Drag[P]` (a payload carried between regions, with a ghost),
  `OverlayGuard`, `OpenOverlay`, `RouteOverlay`, `Viewport` (scroll offset,
  bars, wheel, `ScrollKey`), `LinePane`, `WrapHanging`, `SplitColumns`,
  `NormalizeKey`/`IsCtrlEnter`, `MouseEventName`, `FormatBytes`,
  `FormatClock`/`ParseClock`, `ParseFormattedNumber`, `MatchesAny`,
  `TruncateLeft`.
- **Charts:** `Pin`, `PlotHit`, `DrawReadout`/`PlaceReadout`,
  `DrawAxisCallout`, `DrawSectionBar`, `BarLegendItems`.
- **Layout:** `Splitter` collapse (`SetCollapsed`), `NewStackSplitter`,
  `DrawTitleBar`/`TitleBarRightRect`.
- **Propsheet:** `FilterIndex`, `PendingEdits`, `PreservingSelectRow`,
  `StaticBlock`, `BindGridDetail`, `BindCellToggle`/`NewCellToggleGrid`,
  `GridHolder`, `Form.Grids`.
- **Widgets/theme:** `DrawProgressBar`, `Spinner.Interval`; title and dialog
  highlight/warning styles. `examples/spindemo` animates every spinner.

### Fixes

- Dialogs: disabled buttons no longer take clicks or focus; a file dialog
  handles Windows drive and UNC paths, symlinks and directory navigation.
- Editor: arrow keys collapse a selection; replace handles line breaks and
  keeps match state; completion text normalises EOLs and tabs and undoes in
  one step.
- Input field: pasting skips leading blank lines and no longer carries
  invisible control characters into the value.
- DataGrid, ListBox, TreeView: page keys move at least one row;
  `SetSourceReordered` reads a nil permutation as the identity and is faster
  on large marked sets.
- TreeView: a left key on a child selects its parent; `SetChildren` retires
  replaced nodes; the title and its buttons share one layout, so a narrow
  tree truncates the title, never a button.
- Dropdown: an empty list does not open.
- PanelManager: tab scrolling keeps the active tab visible; press gestures
  reach the right panel.
- Charts: `FormatValue` handles zero and small values; sub-second durations
  format correctly on the axis.
- Strings: grapheme boundaries, rune-column bounds and number parsing
  (rejects malformed grouping, accepts commas correctly).
- Clipboard: `Paste` waits for an earlier `Copy`; a stuck copy no longer
  blocks paste.

### Changes

- Dialog constructors and `InitModal` are screen-free (see Migrating).
- `Stack.Sync` orders dialogs by show order.
- `TreeView` title row: buttons always win the top border over the title.
- `README.md` and `ARCHITECTURE.md` document the `clipboard` and `loop`
  packages, the threading protocol and the new dialogs.
