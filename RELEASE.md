# Release notes

The current release, in brief. Detail and history are in
[CHANGELOG.md](CHANGELOG.md).

## v0.2.1

### New

- `TreeView.SetConnectedBranches` and `TreeModel.RebuildWithConnectedBranches`: opt-in connected tree branches.
- `core.AppendTreePrefix`, `TreePrefixLayout`, `PrefixColumns`, `ClippedTextWidth`, `PrefixTextLine`: shared tree-prefix formatter and geometry.
- `DataGrid` optional parent row: `OnParentClick`, `CanNavigateParent`, `CursorCell`, `SetCursorCell`, `ParentRowAt`, `ResetParentClickPair`.
- `CellPrefixSource` and `CellEmphasisSource`: display-only cell prefixes and emphasis, forwarded by `PermutedSource`.
- `theme.MCRetro` palette, plus `Palette` roles `GridText`, `GridEmphasisText`, `GridInactiveSelectionBg`, `GridVerticalSeparatorRune`, `GridShowParentRow`, `GridFolderPrefix`, `EditorCurrentLineBg`, `MenuBarOpenText`, `PopupMenuText`, `PopupMenuShortcutText`, `ChartSectionText`.
- Charts: `AgeUnit` on history charts, `Pin.Caption`, `Pin.DrawFitted`.
- `ToolRow`: `KeepVisible`, `MinWidth`, `DrawWithStyle`.

### Fixes

- Charts treat NaN and ±Inf as no sample instead of corrupting stacks and scales.
- `ToolRow` overflow priority, minimum widths and hidden-cell menu anchoring.
- `DataGrid` selection set before first layout is now scrolled into view.
- Wide caret clusters fully visible in `InputField` and the editor.

### Changes

- Time axes label the full span at the left edge and the sample time at the origin.
- `DataGrid` and `PropertiesDialog` column separators follow the live palette.
- Menu text colours come from the new palette roles; unset roles keep the old look.
