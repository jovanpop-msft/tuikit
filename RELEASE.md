# Release notes

The current release, in brief. Detail, history and migration notes are in
[CHANGELOG.md](CHANGELOG.md).

## v0.3.1

### New

- Editor: pair highlighting, underlines, visible invisibles, line copy/cut.
- `InputField`: undo/redo, drag and double-click selection.
- `FileDialog`: multi-file open, folder picker and native desktop pickers.
- Confirm options, and task progress in dialogs and forms.
- `HeaderBar` badge, live tool-cell IDs, custom grid sorting, bold tree nodes.
- Tab drop-down previews, active-side and inner splitters.
- Chart panel hit-testing and report tool text.
- `Classic` and `Norton` palettes with many optional palette roles.

### Fixes

- Editor completion, undo selection, search/replace and block editing.
- `DataGrid` column widths, scrolling, selection and clicks.
- Long property sheet messages wrap; nested forms scroll.
- Dialog messages and checkboxes on small screens.
- Clipped drop-down lists, number fields and chart legends.
- `ToolRow` stale presses and a More menu panic.

### Changes

- `RadioBox` arrows move a cursor; Space, Enter or click chooses.
- Editor keeps tabs; `SetTabExpansion` expands them in code.
- Editor Home, Tab, PgUp/PgDn and gutter clicks behave like SSMS.
- Regex replacements expand groups and escapes.
- `InputField` claims Ctrl+Z/Y once it has history.
- Unkeyed `theme.Palette` literals no longer compile.
- Requires gokit `v0.0.4`.
