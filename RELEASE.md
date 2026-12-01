# Release notes

The current release, in brief. Detail and history are in
[CHANGELOG.md](CHANGELOG.md).

## v0.2.0

### New

- `TreeNode.IconText`: grapheme-cluster icons (emoji with variation selectors).
- `TreeNode.Emphasis`: mark the current row, bold and distinct even when selected.
- Tree-only theme colours and styles: `StyleTreeSelected`, `StyleTreeCurrent`, `StyleTreeCurrentSelected`.
- `DataGrid.SetSourcePreservingViewKeyed`, `SetSourceKeepingSelectionKeyed`: carry column state by caller-supplied keys.
- `TreeView.NodeIDAt`, `core.Viewport` `Visible`/`MaxX`/`MaxY`.

### Fixes

- Scrollbar drags start only on a fresh press; a row drag onto the bar no longer grabs it.
- Button, checkbox, radio box and toolbar ignore clicks dragged onto them.
- `ValueViewer` no longer closes when a selection drag crosses Close.
- Block editing with wide glyphs no longer leaves a cursor past the row end (panic).
- `LogFeed` keeps correct row totals after evictions; recording is amortized O(1).
- `Viewport` scrollbar maths and visibility with bars drawn inside the rect.
- `PanelManager` combo scrollbar ignores presses that began elsewhere.
- Tree selection text readable in Light and MC themes.

### Changes

- `DataGrid` column state follows header text, not column index, across column changes.
- `TreeView` mouse handling moved to `treeview_mouse.go`, routed by zone.
- `Palette` gains `TreeSelectedBg`, `TreeSelectedText`, `TreeCurrentText`, `TreeCurrentSelectedBg`, `TreeCurrentSelectedText`; unset fields fall back to the old roles.
