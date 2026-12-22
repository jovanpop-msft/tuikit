# Release notes

The current release, in brief. Detail, history and migration notes are in
[CHANGELOG.md](CHANGELOG.md).

## v0.3.0

### New

- `containers` package: report regions, grid/detail view, multi-child panes, info pane, choice and checklist selectors, chart sections.
- `TabGroup`, `GridTabs`, `HeaderBar`, `HierarchyProjection`, `GridGroupBinding`.
- `DataGrid` native sorting, keyed refresh and per-cell hints.
- App-wide menu shortcuts and a toolbar on the menu row.
- `ToolRow` keyboard focus, compact layout, right text, cell IDs and gates.
- `FormDialog`, multi-field and column rows, `FilterGrid`, `StatusAction`.
- `ButtonGroup`, typed dropdown/radio bindings, `StateRegion`, passive tables.
- `ChartCanvas` and chart panels.
- Editor block selection by triple-click or gutter.
- `loop.EventLoop`, `loop.RunLatest`, `core.FocusGroup`, `layout.TitleFrame`.
- Toolbar-input and tool-cell theme roles.

### Fixes

- Held mouse input no longer reaches replaced popups, menus, panels or forms.
- Property sheets release input held by discarded forms.
- `FileDialog` drive and rooted paths on Windows.
- `PanelManager` combo panic after resize; `Splitter` zero-size rects.
- Shift+Tab traversal in dialogs and sheets.
- Unfocused `TabGroup` no longer switches tabs from the keyboard.
- Disabled submenus, clipped menu shortcuts and invisible text selection.

### Changes

- F10 opens the menu bar.
- A framed `PanelManager` passes workspace focus to its active panel.
- Menus dismiss only on a fresh outside press.
- `PropertySheet.Refresh` is refused while applying.
- Read-only editors no longer undo or redo.
- Requires gokit `v0.0.3`.
