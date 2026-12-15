# Release notes

The current release, in brief. Detail and history are in
[CHANGELOG.md](CHANGELOG.md).

## v0.2.2

### New

- Opt-in continuous workspace frame: `PanelManager.SetFramed`, `Splitter.SetJoinedFrames`, `LayeredPanel`, and `SetFrameEdges`/`SetFrameRight`/`SetFrameBottom` on `DataGrid`, `Editor`, `ListBox`, `Form` and `EditorRow`.
- `DataGrid` passive cell tooltips (`SetCellTooltips`, `CellTooltipSource`), `CellForegroundSource`, leading/trailing separators, `ShowText`.
- `TreeView`: `SetContentLeftPadding`, `SetRootContentLeftPadding`, `SetInsetScrollbar`, `SetHideInactiveSelection`.
- `ToolRow`: uniform layout, `Numbered`, `MaxVisible`, `KeepFirst`, `OverflowAbove`, multiple `Shorts`, `RunPosition`, `DrawStatus`.
- `InputField`/`TextRow`: `SetRightAligned` and `InputKind` input restriction.
- `MenuItem.AltKey`, `StackedBar.Format`, `Editor.SelectionStartCol`.
- Palette roles for status-bar buttons, grid item text and header junction, with matching styles.
- `core.DrawScrollbarTrack`, `DrawScrollbarHTrack`, `OffsetTextDrawnAt`, `GridHeaderJunctionRune`.

### Fixes

- Y-axis labels align and small-scale ticks stay distinct.
- Popup border corruption and retained-viewer dropdown input.
- Narrow widget scrolling and framed workspace boundaries.
- Double-click on clipped wide glyphs in `TreeView`; inert tree-padding clicks.
- `core.Pad` closes a trailing Prepend character.

### Changes

- Line endings normalised through gokit `textenc`; gokit is now v0.0.2.
- `ToolRow` overflow shortcuts and slot layout reworked.
- `golang.org/x` dependencies bumped.
- README slimmed; design principles moved to ARCHITECTURE.md.
