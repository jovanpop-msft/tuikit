# tuikit

Widgets, dialogs, layout and charts for terminal applications on
[tcell](https://github.com/gdamore/tcell) v3: an editor, a data grid, a tree,
menus, toolbars, modal dialogs (file dialog included), a multi-page property
sheet and terminal charts. It knows no application domain and no language —
only how to draw and drive widgets on a `tcell.Screen`. It was extracted from
[goSSMS](https://github.com/radix29/gossms), its first user.

```sh
go get github.com/radix29/tuikit
```

```go
import (
    "github.com/radix29/tuikit/controls"
    "github.com/radix29/tuikit/dialogs"
    "github.com/radix29/tuikit/theme"
)
```

Go 1.27 or later. Dependencies: tcell v3, clipperhouse/displaywidth and
gokit's `textenc` (github.com/radix29/gokit, standard library only: the
line-ending fold the editor shares with a host's file decoder), nothing else
(`TestTuikitImportsOnlyItsDeclaredDependencies` enforces it).

`ARCHITECTURE.md` has the long-form *why*: the mouse-gesture protocol every
host follows, the dialog stack, and the rules each of which is a bug that
shipped in an application built on tuikit.

## Package map

File-level detail: `ARCHITECTURE.md` § File map.

| Package | Purpose |
|---|---|
| `theme` | Colour palette (Default, Light, MC, MCRetro) and derived `tcell.Style` helpers |
| `core` | `Rect`, drawing primitives, display-width string helpers, viewport/scroll, control interfaces, `Buffer`, gesture/drag/click helpers |
| `widgets` | `InputField`, `DropDown`, `CheckBox`, `Button`, `RadioBox`, `Spinner`, progress bar |
| `layout` | `Panel`, `PanelManager` (tabs), `Splitter`, title bar |
| `dialogs` | `ModalDialog`, `Stack`, Alert/Confirm/Prompt/Progress/List/Log/Text/FindReplace, `FileDialog` |
| `controls` | `MenuBar`, `ContextMenu`, `Toolbar`, `TabBar`, `TreeView`/`TreeModel`, `DataGrid`, `ListBox` |
| `controls/editor` | Text editor with search, undo, block selection, completion, XML/JSON highlighters |
| `charts` | Terminal charts (history, bar, stacked, KPI) from generic series |
| `clipboard` | System clipboard (native, Win32, OSC 52) and paste handling |
| `loop` | Async plumbing: `Poster`, `Latest`, `Runner`, `Tasks` |
| `propsheet` | Multi-page editable property-sheet dialog framework |
| `tuikittest` | Test kit for `_test` files only |
| `examples/` | Runnable programs (`spindemo`) |

## Dependency direction

One-way; nothing imports upward, nothing imports an application. Each package imports
`core` and `theme` (`core` only `theme`, `theme` only `tcell`), plus:

```
widgets          —
charts           —
controls/editor  —
controls         → controls/editor
layout           —
dialogs          → widgets, controls/editor, loop
propsheet        → dialogs, controls, controls/editor, widgets
clipboard        imports no tuikit package, not even core/theme (tcell only)
loop             imports no tuikit package, not even core/theme (tcell only)
examples/*       → whatever they demonstrate; nothing imports them
```

- **layout** is a leaf over `core`/`theme`: `PanelManager`'s tab bar takes its
  geometry from `core.TabStripSegments`, as every other tab bar built on
  tuikit does; nothing in tuikit imports `layout`.
- **controls/editor** is a leaf too: `controls` reaches it only through
  `ValueViewer` (DataGrid's "Show Value"), and `dialogs` only through
  `LogDialog`, each of which embeds an `Editor`.
- **propsheet** is the top, composing `dialogs.ModalDialog`,
  `controls.DataGrid`/`ListBox`, `editor.Editor` (EditorRow) and `widgets`.
- **clipboard** is outside the widget graph: no widget calls it. A widget
  hands text over through `core.ClipboardTarget`; the host moves it to and
  from the system clipboard with this package.
- **loop** is outside the widget graph too: no widget posts, wakes or starts a goroutine. It is
  host plumbing, here because § Threading dictates the protocol and every
  tcell v3 host otherwise rewrites its bug-dense part. Its one tuikit
  importer is `dialogs`, for `ProgressDialog.Run`, which takes the host's
  `Runner` and `Poster` as arguments, as `clipboard.Dispatcher` takes its `Go`
  and `Post`, and for `DrawTaskProgress`, which only reads a `Task`.
- **No language lives here.** A host's language plugs in through `Editor`'s
  hooks: a highlighter keeping its line states through `LineStateAt`,
  `SetIndentRule`, `SetWordStart`, `SetCompletionTrigger`, `SetLineComment`
  (goSSMS's T-SQL editor is built this way). The XML and JSON highlighters
  are here because they are language-neutral.

## Design principles

**No upward calls.** Controls talk outward only via callbacks (`OnExpand`,
`OnSelect`, `OnClick`, `OnConfirm`, …) that the host wires.

**Geometry via `core.Rect`.** Widgets store a `core.Rect` and expose
`SetBounds(x, y, w, h)`; containers (`PanelManager`, `Splitter`) compute child
rects and hand them down. Two shapes differ, both one row high: the
`widgets` leaf inputs (`Button`, `CheckBox`, `DropDown`, `InputField`,
`RadioBox`) take `SetBounds(x, y)`, their width fixed by their label or by
`SetWidth`; `MenuBar` and `Toolbar` take `SetBounds(x, y, w)`.

**Self-contained state**, read through getters (`Value()`, `Checked()`,
`Selected()`); a host never pushes into private fields.

**An animation is a function of elapsed time, not a timer.** `widgets.Spinner`
(catalogue: `SpinnerBraille`, `SpinnerCodex`, …; `widgets.Spinners`,
`SpinnerByName`) has no start time or goroutine: `Frame(elapsed)`/
`FrameSince(start)`, redrawn from the host's clock. All frames of a Spinner
share one display width, or a narrower frame leaves the previous one's tail
(`TestSpinnerFramesAreUniformWidth`). `go run ./examples/spindemo`
shows them all.

**One control contract, as small interfaces in `core`** (`control.go`):
`Focusable` (`Focus(bool)`/`Focused() bool`), `Enabler`
(`SetEnabled`/`Enabled`), `Bounded` (`Bounds() core.Rect`), `KeyHandler`,
`MouseHandler`, `Overlay` (below) — plus `ClipboardTarget`. A host (a focus
ring, `propsheet.Form`, an application dialog) type-asserts on these instead
of switching over widget types; each package's `control_test.go` pins which
control implements which. `Focus(bool)` is the one focus spelling:
`SetActive(bool)` means only `layout.Activatable`, and
`PanelManager.SetActiveIndex(i)` switches tabs. An input widget reports user
edits through an `OnChange` field (`InputField`, `CheckBox`, `RadioBox`,
`DropDown`), never fired by its setters, so a host need not compare values
after every key.

**Optional capability interfaces.** `layout.Panel` requires only `SetBounds`,
`Draw`, `HandleKey`, `HandleMouse`, `Title`. `layout.Activatable`
(`SetActive(bool)`) is called by `PanelManager` on every switch if
implemented; `layout.Disposable` (`Close()`) is called by the host before
`RemovePanel` for panels owning a read or connection. `layout.LayeredPanel`
(`DrawContent`/`DrawOverlay`) lets frame composition finish before floating
overlays; its ordinary `Draw` still renders both phases for standalone callers.

**Row data behind an interface.** `controls.DataGrid` takes a `RowSource` (`Len()`, `Row(i)`); `SetData` wraps it with a `SliceRowSource`. Optional source interfaces mark group/marked rows, SQL NULL cells, display prefixes and host-side sorting; the grid never sorts or reads NULL from text. See `ARCHITECTURE.md` § DataGrid sources.

`DataGrid.SetCellTooltips(true)` opts into hover previews for clipped data cells,
limited to 400 characters and six wrapped lines. Hints draw through `DrawOverlay`
without taking focus or input; full values remain available through Show Value.

An optional `CellTooltipSource` supplies explanatory hints even when a value
fits; an empty hint retains the clipped-text fallback. `DataGrid.ShowText`
opens the same read-only, copyable viewer for host-supplied text without
changing the selected cell or its data.
`CanShowCellTooltip` can suppress hints for individual cells without disabling
the grid's other hints.

**Display width, not bytes or runes.** `core.DisplayWidth(s)` (via
`clipperhouse/displaywidth`) is the one answer to "how many columns", handling
wide CJK and grapheme clusters; `core.DrawText`, `DrawTextClipped`,
`DrawTextRight`, `Truncate`, `TruncateLeft` (keeps the tail, for paths),
`PadRight` build on it. Anything positioned after a label uses
`core.DisplayWidth(label)`, never `len(label)`, or drawing and
hit-testing desync. Rune-indexed text (`Editor`, `InputField` cursors,
selections, wrap segments) converts via `core/runecol.go` only — `RunesWidth`,
`ColumnOfRune`, `RuneIndexAtColumn`/`ClusterAtColumn`, and `GraphemeAt`,
`NextGrapheme`, `PrevGrapheme` for drawing and cursor steps. They measure by
grapheme cluster, as tcell does: summing rune widths made `❤️` one column, a
flag four and a ZWJ family six, so the glyph overwrote the next cell. Draw a
cluster in one `Put`, move the cursor over it whole, and never
size text with `RuneWidth` alone — it is right only for a lone rune.

**Async state as data, not goroutines — `propsheet.PropertySheet`.** A
multi-page dialog (page list, a `Form` of `Row`s, OK/Cancel/Apply/Script
Changes) whose pages load lazily. It never spawns a goroutine: it calls
`OnLoadPage(page, seq)`; the host fetches and replies with
`SetPageForm(page, seq, form)`/`SetPageError(page, seq, err)`. `seq` is
sheet-wide, monotonic, never reset by `SetPages`; a stale `seq` is ignored
(`SetPageForm` returns false). **Both must be called on the UI goroutine** —
no locking. Rows share a small `Row` interface plus optional capabilities
(`Editable`, `Copyable`, `KeyHandler`, … — `propsheet/common.go`), so a new
row kind never touches `Form`. **A row that draws a control also implements
`ReadOnlyDrawer`**: under `Form.SetReadOnly`, a row still drawing `[value]` or
`[ ]` looks like a field refusing input. **A read-only form still lets its
`Browsable` rows (grids) take focus and clicks** — they go browse-only
(`DataGrid.SetBrowseOnly`: select, scroll, copy, never `OnActivateCell`), so
detail rows that follow a selection stay readable; the form is never `Dirty()`.

**Overlays are drawn last and get first refusal of input.** A widget whose open
state floats outside its rect — `DropDown`'s list, `DataGrid`'s menu/"Show
Value" popup (a `ValueViewer`), `Editor`'s completion popup, `MenuBar`'s
dropdown, a `ContextMenu` — implements `core.Overlay`: `DrawOverlay(s)`, which the host
calls after everything sharing that space, and `OverlayActive()`, which the
host checks first in its own `HandleKey`/`HandleMouse`, or input goes to
whatever sits underneath (`ARCHITECTURE.md` § Overlays). A hover hint (`Toolbar`, `TreeView`'s
title button) is an `Overlay` whose `OverlayActive` is always false: it draws
last but takes no input.

**Theming is global but swappable**: `theme.Active()` returns the live palette (read it, never write through it); `theme.SetPalette(p)` reskins everything. Palette roles (menu overrides, grid text/emphasis/separator/parent row, editor current line) are in `ARCHITECTURE.md` § Palette roles; `DataGrid` row sources (`RowKindSource`, `NullSource`, `CellPrefixSource`, `PermutedSource`) in § DataGrid sources.


**Package-level settings belong to the UI goroutine.** None has a lock; set
each before the first Draw (or, for a runtime change, between frames):

- `theme.SetPalette` — the palette every `Style*` and `Active()` reads.
- `editor.SetDefaultIndentWidth` — the width new Editors start with.
- `propsheet.ApplyingSpinner` — the button-row busy indicator.
- `controls.Strings`, `dialogs.Strings`, `propsheet.Strings` — the library's
  own UI text (button labels, default dialog titles, FileDialog's labels and
  columns, DataGrid's status and menu, ToolRow's "More", the sheet's hints,
  page states and `Int` validator). Controls dispatch on IDs or positions, never on this text,
  so a host may translate it. App-specific text is a field instead:
  `layout.PanelManager.EmptyText`, `dialogs.ProgressDialog.CancellingText`
  (seeded from `dialogs.Strings`), `PropertySheet.SetHints`.

## How an application uses it

The host defines its domain types, wires controls with callbacks that load its
data, embeds `dialogs.ModalDialog` in its own dialogs, and implements
`layout.Panel` for its panes. A tree is a `controls.TreeView` over a flat
`[]controls.TreeNode`; a host with a lazily loaded tree drives it through a
`controls.TreeModel`, its node type embedding `controls.TreeItem`. In goSSMS,
for example, the Object Explorer's `explorerNode` owns the SQL Server data and
the loaders, and the model owns the rest: IDs, the "Loading..." row, retiring a
replaced subtree and putting the selection back after every rebuild. All
walking, scrolling and expand/collapse lives once in `controls.TreeView`. The host owns
the event loop and the one UI goroutine (`ARCHITECTURE.md` § Threading).

`TreeView.SetContentLeftPadding` opts into a fixed inner gap, independent of
horizontal scrolling and branch style. The library default is zero.
`SetRootContentLeftPadding` optionally overrides the gap for depth-zero rows.

## Adding a new control

1. Pick the package: leaf input → `widgets`; layout primitive → `layout`;
   self-contained modal → `dialogs`; bigger stateful/scrolling → `controls`.
2. Depend only on `core` and `theme` unless building on another tuikit package.
   A new package, or a new edge between two, goes in § Dependency direction
   and in `tuikitLayers` (`core/imports_test.go`), which enforces it.
3. Interactive controls expose `SetBounds`, `Bounds`, `Draw(tcell.Screen)`,
   `HandleKey`, `HandleMouse`, `Focus`/`Focused` if they take focus, plus plain
   getters — the `core` control interfaces; add the new type to its package's
   `control_test.go`. A value the user edits gets an `OnChange` field fired by
   user edits only.
4. If it can be switched off: `SetEnabled(bool)`/`Enabled() bool` with
   `InputField`'s contract (shared by `Button`, `CheckBox`, `RadioBox`) —
   draws greyed (`theme.StyleControlDisabled`; `StyleButtonDisabled` for
   buttons) **and** refuses input, keeps its focus-ring slot, and its own
   setters still work (pinning a value the server requires is the usual reason
   to disable).
5. Never import an application package.

## Adding a new dialog in an application

```go
type MyDialog struct {
    dialogs.ModalDialog
    // your fields...
}

func NewMyDialog() *MyDialog {
    d := &MyDialog{}
    d.InitModal("My Dialog", 50, 12)   // no screen: the Stack gives it one
    return d
}

func (d *MyDialog) Draw(s tcell.Screen) {
    if !d.Visible() { return }
    d.DrawBase(s)              // overlay + box + title
    // ...draw your content inside d.InnerRect()...
    d.DrawSeparator(s)
    d.DrawButtons(s, []string{"OK", "Cancel"}, activeIdx)
}

func (d *MyDialog) HandleMouse(ev *tcell.EventMouse) bool {
    if !d.Visible() { return false }
    if d.ConsumeOutsideClick(ev) { return true }  // focus trap
    if i := d.ButtonClicked(ev, []string{"OK", "Cancel"}); i >= 0 {
        // handle button i
    }
    return true
}
```

Give a `dialogs.Stack` the screen once (`SetScreen`), register every dialog
once — up front, or when the host first builds it (`dialogs.Lazy(st, mk)`
builds and registers a type's one dialog on first use; `Built` asks without
building); registering hands it the screen it centres on — and let the Stack
host them: call
`Sync` before routing an event and before drawing, then `Draw`, `Relayout` (on
resize), `HandleKey`/`HandleMouse` (they report whether a dialog consumed the
event) and `ClipboardTarget`. **Clip contract:** a dialog clamped to a small
terminal confines its content only when drawn on a `core.ClipScreen` —
`Stack.Draw` supplies one; a host drawing dialogs itself must too.
`DrawBase` resets that screen's clip before narrowing it, so dialogs sharing
one never inherit each other's.

`dialogs.FileDialog` is the same pattern inside tuikit; it reaches disk only
via its `FileSystem` interface, so a host can point it at another machine
(goSSMS's Backup/Restore browse the database server's disks) while other
callers stay local. A dialog with a text field also follows
`ARCHITECTURE.md` § dialogs.FieldGesture.

## Versioning

`CHANGELOG.md` is the history and migration guide, newest first; `RELEASE.md` is
the current release in brief. Before v1.0 a minor release may break the API;
the changelog's *Migrating* section says how.

## Development

`go build ./... && go vet ./... && go test ./...`; `staticcheck ./...` stays
clean (`deadcode` lists exported API a library keeps, so it is not a cleanup
list here). goSSMS builds against a sibling checkout
(`replace github.com/radix29/tuikit => ../tuikit` in its `go.mod`), so a
change here is also driven in goSSMS's built binary before it is called done.
