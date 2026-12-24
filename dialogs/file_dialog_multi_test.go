package dialogs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/tuikittest"
)

// newMultiFileDialog shows a multi-select Open on ".." docs/ src/ main.go
// README.md zeta.sql, placed as newPlacedFileDialog does, and returns where
// the chosen paths land.
func newMultiFileDialog(t *testing.T) (*FileDialog, string, *[]string) {
	t.Helper()
	_, dir := newTestFileDialog(t)
	if err := os.WriteFile(filepath.Join(dir, "zeta.sql"), []byte("SELECT 1"), 0644); err != nil {
		t.Fatal(err)
	}
	var got []string
	d := withScreen(NewFileDialog(), tuikittest.NewScreen(120, 40))
	d.ShowOpenMulti("Open", dir+string(filepath.Separator), func(paths []string) { got = paths })
	inner := d.InnerRect()
	d.pathField.SetBounds(inner.X+1, inner.Y)
	d.nameField.SetBounds(inner.X+1, inner.Y+fileListRows+5)
	var names []string
	for _, e := range d.entries {
		names = append(names, e.Name)
	}
	if want := []string{"..", "docs", "src", "main.go", "README.md", "zeta.sql"}; !slices.Equal(names, want) {
		t.Fatalf("listing %q, want %q: test premise is wrong", names, want)
	}
	return d, dir, &got
}

func clickRow(d *FileDialog, i int, mods tcell.ModMask) {
	lr := d.listRect()
	d.HandleMouse(tcell.NewEventMouse(lr.X+1, lr.Y+i-d.scroll, tcell.Button1, mods))
	d.HandleMouse(tcell.NewEventMouse(lr.X+1, lr.Y+i-d.scroll, tcell.ButtonNone, mods))
}

func joinAll(dir string, names ...string) []string {
	var out []string
	for _, n := range names {
		out = append(out, filepath.Join(dir, n))
	}
	return out
}

// Ctrl+click adds files to the clicked one and takes them out again, the
// name field lists them quoted, and Enter opens them all in listing order;
// directories are never marked.
func TestFileDialogMultiCtrlClickOpensSeveralFiles(t *testing.T) {
	d, dir, got := newMultiFileDialog(t)
	clickRow(d, 5, tcell.ModNone)
	clickRow(d, 3, tcell.ModCtrl)
	clickRow(d, 1, tcell.ModCtrl) // a directory: ignored
	if v := d.nameField.Value(); v != `"main.go" "zeta.sql"` {
		t.Fatalf("name field %q after two Ctrl+clicked files", v)
	}
	clickRow(d, 4, tcell.ModCtrl)
	clickRow(d, 5, tcell.ModCtrl)
	if !d.highlighted(3) || !d.highlighted(4) || d.highlighted(5) || d.highlighted(1) {
		t.Fatalf("marked %v after unpicking zeta.sql", d.markedFiles())
	}
	d.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if want := joinAll(dir, "main.go", "README.md"); !slices.Equal(*got, want) {
		t.Fatalf("chose %q, want %q", *got, want)
	}
	if d.Visible() {
		t.Fatal("the dialog stayed open")
	}
}

// Shift+click marks the files from the last plain click to this row, and a
// plain click goes back to one file, which then opens alone.
func TestFileDialogMultiShiftClickMarksARange(t *testing.T) {
	d, dir, got := newMultiFileDialog(t)
	clickRow(d, 2, tcell.ModNone)
	clickRow(d, 5, tcell.ModShift)
	if m := d.markedFiles(); !slices.Equal(m, []int{3, 4, 5}) {
		t.Fatalf("Shift+click marked %v, want the three files", m)
	}
	clickRow(d, 4, tcell.ModNone)
	if d.markedFiles() != nil || d.nameField.Value() != "README.md" {
		t.Fatalf("a plain click left marks %v, name %q", d.markedFiles(), d.nameField.Value())
	}
	d.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if want := joinAll(dir, "README.md"); !slices.Equal(*got, want) {
		t.Fatalf("chose %q, want %q", *got, want)
	}
}

// From the keyboard: Shift+Down extends, Space toggles, Ctrl+A marks every
// file and a plain arrow drops the marks.
func TestFileDialogMultiKeyboardMarks(t *testing.T) {
	d, _, _ := newMultiFileDialog(t)
	key := func(k tcell.Key, s string, m tcell.ModMask) { d.HandleKey(tcell.NewEventKey(k, s, m)) }
	d.sel, d.anchor = 3, 3
	key(tcell.KeyDown, "", tcell.ModShift)
	key(tcell.KeyDown, "", tcell.ModShift)
	if m := d.markedFiles(); !slices.Equal(m, []int{3, 4, 5}) {
		t.Fatalf("Shift+Down twice marked %v", m)
	}
	key(tcell.KeyRune, " ", tcell.ModNone)
	if m := d.markedFiles(); !slices.Equal(m, []int{3, 4}) {
		t.Fatalf("Space marked %v, want zeta.sql unpicked", m)
	}
	key(tcell.KeyUp, "", tcell.ModNone)
	if d.markedFiles() != nil || d.sel != 4 {
		t.Fatalf("a plain Up left marks %v, cursor %d", d.markedFiles(), d.sel)
	}
	for _, ev := range []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyRune, "a", tcell.ModCtrl),
		tcell.NewEventKey(tcell.KeyCtrlA, "", tcell.ModNone),
	} {
		// Not Home: once the cursor is on row 0 it no longer moves, and a key
		// that does not move keeps the marks the previous round made.
		d.clearMarks(d.sel)
		d.HandleKey(ev)
		if m := d.markedFiles(); !slices.Equal(m, []int{3, 4, 5}) {
			t.Fatalf("Ctrl+A marked %v", m)
		}
	}
}

// A quoted list typed into the name field opens each file; one typed name
// opens that file alone, and a typed directory still navigates.
func TestFileDialogMultiTypedNames(t *testing.T) {
	d, dir, got := newMultiFileDialog(t)
	d.setFocus(ffName)
	d.nameField.SetValue(`"zeta.sql"  "main.go"`)
	d.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if want := joinAll(dir, "zeta.sql", "main.go"); !slices.Equal(*got, want) {
		t.Fatalf("typed list chose %q, want %q", *got, want)
	}
	d.ShowOpenMulti("Open", dir+string(filepath.Separator), func(paths []string) { *got = paths })
	d.setFocus(ffName)
	d.nameField.SetValue(`"src"`)
	d.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if d.dir != filepath.Join(dir, "src") || !d.Visible() {
		t.Fatalf("a typed directory went to %q, visible %v", d.dir, d.Visible())
	}
}

// An ordinary Open is untouched: Ctrl+click selects like a click and Ctrl+A
// marks nothing.
func TestFileDialogSingleOpenIgnoresMultiGestures(t *testing.T) {
	d, dir, _ := newMultiFileDialog(t)
	d.ShowOpen("Open", dir+string(filepath.Separator), func(string) {})
	clickRow(d, 3, tcell.ModNone)
	clickRow(d, 4, tcell.ModCtrl)
	d.HandleKey(tcell.NewEventKey(tcell.KeyRune, "a", tcell.ModCtrl))
	if d.marked != nil || d.sel != 4 {
		t.Fatalf("single Open marked %v, cursor %d", d.markedFiles(), d.sel)
	}
}

// Enter in the list opens the marked files, never the cursor's row: a
// Ctrl+click that unpicks a file leaves the cursor on it, and with every
// file unpicked Enter opens nothing and the name field is empty.
func TestFileDialogMultiEnterOpensTheMarkedFilesOnly(t *testing.T) {
	d, dir, got := newMultiFileDialog(t)
	enter := func() { d.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone)) }
	clickRow(d, 3, tcell.ModNone)
	clickRow(d, 4, tcell.ModCtrl)
	clickRow(d, 4, tcell.ModCtrl) // unpick README.md; the cursor stays on it
	if d.sel != 4 || d.nameField.Value() != "main.go" {
		t.Fatalf("cursor %d, name %q", d.sel, d.nameField.Value())
	}
	clickRow(d, 3, tcell.ModCtrl) // and main.go: nothing is marked
	if d.highlighted(3) || d.nameField.Value() != "" {
		t.Fatalf("an emptied selection still shows row 3 %v, name %q", d.highlighted(3), d.nameField.Value())
	}
	enter()
	if *got != nil || !d.Visible() {
		t.Fatalf("Enter with nothing marked chose %q", *got)
	}
	clickRow(d, 5, tcell.ModCtrl)
	clickRow(d, 4, tcell.ModCtrl)
	clickRow(d, 4, tcell.ModCtrl)
	enter()
	if want := joinAll(dir, "zeta.sql"); !slices.Equal(*got, want) {
		t.Fatalf("chose %q, want only the marked %q", *got, want)
	}
}

// Ctrl+A in a folder with one file opens that file on Enter, though the
// cursor is still on "..".
func TestFileDialogMultiSelectAllOneFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "only.sql"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	var got []string
	d := withScreen(NewFileDialog(), tuikittest.NewScreen(120, 40))
	d.ShowOpenMulti("Open", dir+string(filepath.Separator), func(paths []string) { got = paths })
	d.HandleKey(tcell.NewEventKey(tcell.KeyRune, "a", tcell.ModCtrl))
	if d.entries[d.sel].Name != ".." {
		t.Fatalf("cursor on %q: test premise is wrong", d.entries[d.sel].Name)
	}
	d.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if want := joinAll(dir, "only.sql"); !slices.Equal(got, want) {
		t.Fatalf("chose %q (dialog in %q), want %q", got, d.dir, want)
	}
}

// Tab in the name field completes the last, still open name of a quoted
// list, closing its quote once one file matches; a shared prefix completes
// without closing it, and a directory gets its separator.
func TestFileDialogMultiTabCompletesTheLastQuotedName(t *testing.T) {
	d, _, _ := newMultiFileDialog(t)
	if err := os.WriteFile(filepath.Join(d.dir, "zeta2.sql"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	d.loadDir(d.dir)
	tab := func(text string) string {
		d.setFocus(ffName)
		d.nameField.SetValue(text)
		d.HandleKey(tcell.NewEventKey(tcell.KeyTab, "", tcell.ModNone))
		return d.nameField.Value()
	}
	if got := tab(`"main.go" "REA`); got != `"main.go" "README.md"` {
		t.Fatalf("one match: %q", got)
	}
	if got := tab(`"main.go" "ze`); got != `"main.go" "zeta` || d.focus != ffName {
		t.Fatalf("shared prefix: %q, focus %d", got, d.focus)
	}
	if got := tab(`"main.go" "sr`); got != `"main.go" "src`+string(filepath.Separator) {
		t.Fatalf("directory: %q", got)
	}
	if got := tab(`"main.go" "README.md"`); got != `"main.go" "README.md"` || d.focus == ffName {
		t.Fatalf("a closed list: %q, focus %d (want Tab to move on)", got, d.focus)
	}
	if got := tab(`"main.go" "zeta.sql`); got != `"main.go" "zeta.sql"` || d.focus != ffName {
		t.Fatalf("a name typed in full: %q, focus %d (want its quote closed)", got, d.focus)
	}
}

// The Open button confirms the marked files as listed, a name that starts
// with a space included.
func TestFileDialogMultiOpenButtonKeepsSpacedNames(t *testing.T) {
	d, dir, got := newMultiFileDialog(t)
	if err := os.WriteFile(filepath.Join(dir, " lead.sql"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	d.loadDir(d.dir)
	if d.entries[3].Name != " lead.sql" {
		t.Fatalf("entries[3] = %q: test premise is wrong", d.entries[3].Name)
	}
	clickRow(d, 3, tcell.ModNone)
	clickRow(d, 6, tcell.ModCtrl)
	d.btnFocus = 0
	d.activateButton()
	if want := joinAll(dir, " lead.sql", "zeta.sql"); !slices.Equal(*got, want) {
		t.Fatalf("chose %q, want %q", *got, want)
	}
}

// A typed list whose last closing quote is missing still opens each name.
func TestFileDialogMultiUnclosedLastQuote(t *testing.T) {
	d, dir, got := newMultiFileDialog(t)
	d.setFocus(ffName)
	d.nameField.SetValue(`"main.go" "zeta.sql`)
	d.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if want := joinAll(dir, "main.go", "zeta.sql"); !slices.Equal(*got, want) {
		t.Fatalf("chose %q, want %q", *got, want)
	}
}

// On a host where a name may hold a quote, the Open button and Enter in the
// name field open the marked files as listed while the field still shows
// just them: the quoted text would split x"y.sql. An edited field is still
// read as typed.
func TestFileDialogMultiQuoteInANameSurvivesTheOpenButton(t *testing.T) {
	for _, via := range []string{"button", "name field"} {
		fs := &fakePosixFS{entries: []FileEntry{{Name: "a.sql"}, {Name: `x"y.sql`}}}
		var got []string
		d := withScreen(NewFileDialog(), tuikittest.NewScreen(120, 40))
		d.ShowOpenMultiOn(fs, "Open", "/", func(paths []string) { got = paths })
		clickRow(d, 0, tcell.ModNone)
		clickRow(d, 1, tcell.ModCtrl)
		if via == "button" {
			d.btnFocus = 0
			d.activateButton()
		} else {
			d.setFocus(ffName)
			d.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
		}
		if want := []string{"/a.sql", `/x"y.sql`}; !slices.Equal(got, want) {
			t.Fatalf("%s chose %q, want %q", via, got, want)
		}
	}
	fs := &fakePosixFS{entries: []FileEntry{{Name: "a.sql"}, {Name: "b.sql"}}}
	var got []string
	d := withScreen(NewFileDialog(), tuikittest.NewScreen(120, 40))
	d.ShowOpenMultiOn(fs, "Open", "/", func(paths []string) { got = paths })
	clickRow(d, 0, tcell.ModNone)
	clickRow(d, 1, tcell.ModCtrl)
	d.setFocus(ffName)
	d.nameField.SetValue(`"b.sql"`)
	d.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if want := []string{"/b.sql"}; !slices.Equal(got, want) {
		t.Fatalf("an edited field chose %q, want %q", got, want)
	}
}

// A typed list returns its files only: a directory or ".." in it is left
// out, and a list of nothing but directories opens the first one.
func TestFileDialogMultiTypedListSkipsDirectories(t *testing.T) {
	d, dir, got := newMultiFileDialog(t)
	enter := func(text string) {
		d.setFocus(ffName)
		d.nameField.SetValue(text)
		d.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	}
	enter(`"src" ".." "main.go"`)
	if want := joinAll(dir, "main.go"); !slices.Equal(*got, want) {
		t.Fatalf("chose %q, want only the file %q", *got, want)
	}
	d.ShowOpenMulti("Open", dir+string(filepath.Separator), func(paths []string) { *got = paths })
	*got = nil
	enter(`"src" "docs"`)
	if *got != nil || d.dir != filepath.Join(dir, "src") || !d.Visible() {
		t.Fatalf("a list of directories chose %q, dir %q", *got, d.dir)
	}
}

// A name typed in full in a subdirectory gets its closing quote from Tab.
func TestFileDialogMultiTabClosesASubdirectoryName(t *testing.T) {
	d, dir, _ := newMultiFileDialog(t)
	if err := os.WriteFile(filepath.Join(dir, "src", "x.sql"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	name := "src" + string(filepath.Separator) + "x.sql"
	d.setFocus(ffName)
	d.nameField.SetValue(`"main.go" "` + name)
	d.HandleKey(tcell.NewEventKey(tcell.KeyTab, "", tcell.ModNone))
	if got := d.nameField.Value(); got != `"main.go" "`+name+`"` || d.focus != ffName {
		t.Fatalf("Tab left %q, focus %d", got, d.focus)
	}
}

// Where the filesystem ignores case, one file typed twice in different case
// is chosen once.
func TestFileDialogMultiCaseVariantsAreOneFile(t *testing.T) {
	d, dir, got := newMultiFileDialog(t)
	if !d.FileSystem().FoldsCase() {
		t.Skip("the local filesystem tells case apart")
	}
	d.setFocus(ffName)
	d.nameField.SetValue(`"main.go" "MAIN.GO"`)
	d.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if want := joinAll(dir, "main.go"); !slices.Equal(*got, want) {
		t.Fatalf("chose %q, want %q", *got, want)
	}
}

// Tab does not close the quote on a name that itself holds one, and a list
// that does not parse keeps the dialog open instead of choosing its whole
// text as one path.
func TestFileDialogMultiUnparsableListStaysOpen(t *testing.T) {
	fs := &fakePosixFS{entries: []FileEntry{{Name: "a.sql"}, {Name: `x"y.sql`}}}
	var got []string
	d := withScreen(NewFileDialog(), tuikittest.NewScreen(120, 40))
	d.ShowOpenMultiOn(fs, "Open", "/", func(paths []string) { got = paths })
	d.setFocus(ffName)
	d.nameField.SetValue(`"a.sql" "x`)
	d.HandleKey(tcell.NewEventKey(tcell.KeyTab, "", tcell.ModNone))
	if v := d.nameField.Value(); v != `"a.sql" "x"y.sql` {
		t.Fatalf("Tab gave %q", v)
	}
	for _, text := range []string{`"a.sql" "x"y.sql"`, `"a.sql" b.sql`} {
		d.nameField.SetValue(text)
		d.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
		if got != nil || !d.Visible() {
			t.Fatalf("%s chose %q", text, got)
		}
	}
}

// A double-click opens the row's own file even when its name starts with a
// quote, which the name field's text would read as a quoted list.
func TestFileDialogMultiDoubleClickOpensAQuotedLookingName(t *testing.T) {
	for _, name := range []string{`"q".sql`, `"q"`} {
		fs := &fakePosixFS{entries: []FileEntry{{Name: "a.sql"}, {Name: name}}}
		var got []string
		d := withScreen(NewFileDialog(), tuikittest.NewScreen(120, 40))
		d.ShowOpenMultiOn(fs, "Open", "/", func(paths []string) { got = paths })
		idx := slices.IndexFunc(d.entries, func(e FileEntry) bool { return e.Name == name })
		clickRow(d, idx, tcell.ModNone)
		clickRow(d, idx, tcell.ModNone)
		if want := []string{"/" + name}; !slices.Equal(got, want) {
			t.Fatalf("%s: chose %q, want %q", name, got, want)
		}
	}
}

// On a case-folding host a folder typed in other case is known from the
// listing, so a failing Exists probe cannot make it a file, and is not asked.
func TestFileDialogMultiFoldedFolderNeedsNoProbe(t *testing.T) {
	fs := newFakeWindowsFS()
	fs.existsErr = errors.New("timeout")
	var got []string
	d := withScreen(NewFileDialog(), tuikittest.NewScreen(120, 40))
	d.ShowOpenMultiOn(fs, "Open", `C:\Backup\`, func(paths []string) { got = paths })
	before := fs.existsCalls
	d.setFocus(ffName)
	d.nameField.SetValue(`"OLD" "backup_test_full.bak"`)
	d.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if want := []string{`C:\Backup\backup_test_full.bak`}; !slices.Equal(got, want) {
		t.Fatalf("chose %q, want %q", got, want)
	}
	if fs.existsCalls != before {
		t.Fatalf("%d Exists probes for names the listing has", fs.existsCalls-before)
	}
}

// Tab closing a full name in another folder lists that folder once.
func TestFileDialogMultiTabListsAnotherFolderOnce(t *testing.T) {
	fs := newFakeWindowsFS()
	d := withScreen(NewFileDialog(), tuikittest.NewScreen(120, 40))
	d.ShowOpenMultiOn(fs, "Open", `C:\Backup\`, func([]string) {})
	d.setFocus(ffName)
	d.nameField.SetValue(`"backup_test_full.bak" "C:\pagefile.sys`)
	before := fs.listCalls
	d.HandleKey(tcell.NewEventKey(tcell.KeyTab, "", tcell.ModNone))
	if v := d.nameField.Value(); v != `"backup_test_full.bak" "C:\pagefile.sys"` {
		t.Fatalf("Tab gave %q", v)
	}
	if n := fs.listCalls - before; n != 1 {
		t.Fatalf("Tab listed %d times, want 1", n)
	}
}

// Enter in the path field on a file typed in other case puts the cursor on
// that file where the filesystem folds case, so a Ctrl+click then adds it.
func TestFileDialogPathFieldSelectsAFoldedFile(t *testing.T) {
	fs := newFakeWindowsFS()
	d := withScreen(NewFileDialog(), tuikittest.NewScreen(120, 40))
	d.ShowOpenMultiOn(fs, "Open", `C:\Backup\`, func([]string) {})
	d.setFocus(ffPath)
	d.pathField.SetValue(`C:\Backup\HEALTHCLINIC_FULL.BAK`)
	d.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if got := d.entries[d.sel].Name; got != "HealthClinic_full.bak" {
		t.Fatalf("cursor on %q", got)
	}
}

// A list key that does not move the cursor keeps the marks, and the name
// field keeps naming them, so Enter and the Open button open the same files.
func TestFileDialogMultiKeyThatDoesNotMoveKeepsTheMarks(t *testing.T) {
	keys := map[string]*tcell.EventKey{
		"Right":            tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone),
		"Down on the last": tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone),
		"typeahead miss":   tcell.NewEventKey(tcell.KeyRune, "q", tcell.ModNone),
		"Ctrl+O":           tcell.NewEventKey(tcell.KeyRune, "o", tcell.ModCtrl),
	}
	for name, ev := range keys {
		d, dir, got := newMultiFileDialog(t)
		clickRow(d, 3, tcell.ModNone)
		clickRow(d, 5, tcell.ModShift)
		d.HandleKey(ev)
		if m := d.markedFiles(); !slices.Equal(m, []int{3, 4, 5}) {
			t.Fatalf("%s dropped the marks: %v", name, m)
		}
		d.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
		if want := joinAll(dir, "main.go", "README.md", "zeta.sql"); !slices.Equal(*got, want) {
			t.Fatalf("%s then Enter chose %q", name, *got)
		}
	}
	// Nor does such a key touch a name the user typed, marks or none.
	for _, marks := range []bool{true, false} {
		d, _, _ := newMultiFileDialog(t)
		clickRow(d, 5, tcell.ModNone)
		if marks {
			clickRow(d, 3, tcell.ModCtrl)
			clickRow(d, 5, tcell.ModCtrl) // cursor back on zeta.sql, the last row
		}
		d.nameField.SetValue(`"main.go" "zeta.sql" "README.md"`)
		for _, ev := range []*tcell.EventKey{
			tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone),
			tcell.NewEventKey(tcell.KeyEnd, "", tcell.ModNone),
			tcell.NewEventKey(tcell.KeyRune, "q", tcell.ModNone),
		} {
			d.HandleKey(ev)
			if v := d.nameField.Value(); v != `"main.go" "zeta.sql" "README.md"` {
				t.Fatalf("marks %v: %s overwrote the typed name with %q", marks, ev.Name(), v)
			}
		}
	}
	// A key that moves drops them, and the field follows the cursor.
	d, _, _ := newMultiFileDialog(t)
	clickRow(d, 3, tcell.ModNone)
	clickRow(d, 5, tcell.ModShift)
	d.HandleKey(tcell.NewEventKey(tcell.KeyUp, "", tcell.ModNone))
	if d.marked != nil || d.nameField.Value() != "README.md" {
		t.Fatalf("Up left marks %v, name %q", d.markedFiles(), d.nameField.Value())
	}
}

// A range or Ctrl+A over folders only marks nothing: the cursor's row stays
// selected and Enter opens that folder.
func TestFileDialogMultiFolderOnlyRangeKeepsTheCursor(t *testing.T) {
	d, dir, _ := newMultiFileDialog(t)
	d.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModShift)) // ".." -> docs
	if d.marked != nil || !d.highlighted(1) {
		t.Fatalf("a folder-only range left marks %v, row 1 highlighted %v", d.marked, d.highlighted(1))
	}
	d.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if d.dir != filepath.Join(dir, "docs") {
		t.Fatalf("Enter went to %q", d.dir)
	}
	d.HandleKey(tcell.NewEventKey(tcell.KeyRune, "a", tcell.ModCtrl)) // docs is empty
	if d.marked != nil {
		t.Fatalf("Ctrl+A with no files left marks %v", d.marked)
	}
}

// A drive root in a typed list is a directory by the same rule as a single
// typed name, with no Exists probe a remote host may fail to answer.
func TestFileDialogMultiTypedListTreatsARootAsADirectory(t *testing.T) {
	fs := newFakeWindowsFS()
	fs.existsErr = errors.New("timeout")
	var got []string
	d := withScreen(NewFileDialog(), tuikittest.NewScreen(120, 40))
	d.ShowOpenMultiOn(fs, "Open", `C:\Backup\`, func(paths []string) { got = paths })
	d.setFocus(ffName)
	d.nameField.SetValue(`"C:" "backup_test_full.bak"`)
	d.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if want := []string{`C:\Backup\backup_test_full.bak`}; !slices.Equal(got, want) {
		t.Fatalf("chose %q, want %q", got, want)
	}
}

// The cursor's file draws as picked before any mark, so the first Ctrl+click
// or Space on it unpicks it, as on any other picked row; Enter then opens
// nothing and the dialog stays.
func TestFileDialogMultiFirstToggleOnTheCursorFileUnpicksIt(t *testing.T) {
	for _, viaKey := range []bool{false, true} {
		d, _, got := newMultiFileDialog(t)
		clickRow(d, 3, tcell.ModNone)
		if viaKey {
			d.HandleKey(tcell.NewEventKey(tcell.KeyRune, " ", tcell.ModNone))
		} else {
			clickRow(d, 3, tcell.ModCtrl)
		}
		if d.highlighted(3) || d.nameField.Value() != "" {
			t.Fatalf("viaKey=%v: row 3 highlighted=%v, name %q after toggling it", viaKey, d.highlighted(3), d.nameField.Value())
		}
		d.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
		if *got != nil || !d.Visible() {
			t.Fatalf("viaKey=%v: Enter chose %q, visible=%v", viaKey, *got, d.Visible())
		}
	}
}

// From the keyboard alone: Ctrl with a cursor key moves without dropping the
// marks, so Space adds a file apart from them, and Shift with End, Home or
// PgUp grows or shrinks the range from the anchor instead of dropping it.
func TestFileDialogMultiKeyboardPicksFilesApartAndGrowsRanges(t *testing.T) {
	d, dir, got := newMultiFileDialog(t)
	key := func(k tcell.Key, m tcell.ModMask) { d.HandleKey(tcell.NewEventKey(k, "", m)) }
	d.setFocus(ffList)
	d.sel, d.anchor = 3, 3
	key(tcell.KeyDown, tcell.ModCtrl)
	key(tcell.KeyDown, tcell.ModCtrl)
	if m := d.markedFiles(); d.sel != 5 || !slices.Equal(m, []int{3}) {
		t.Fatalf("Ctrl+Down twice: cursor %d, marked %v, want 5 and main.go kept", d.sel, m)
	}
	d.HandleKey(tcell.NewEventKey(tcell.KeyRune, " ", tcell.ModNone))
	if v := d.nameField.Value(); v != `"main.go" "zeta.sql"` {
		t.Fatalf("name field %q after Space on zeta.sql", v)
	}
	d.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if want := joinAll(dir, "main.go", "zeta.sql"); !slices.Equal(*got, want) {
		t.Fatalf("chose %q, want %q", *got, want)
	}

	d, _, _ = newMultiFileDialog(t)
	d.setFocus(ffList)
	d.sel, d.anchor = 3, 3
	for _, step := range []struct {
		name string
		k    tcell.Key
		want []int
	}{{"End", tcell.KeyEnd, []int{3, 4, 5}}, {"Home", tcell.KeyHome, []int{3}}, {"PgDn", tcell.KeyPgDn, []int{3, 4, 5}}, {"PgUp", tcell.KeyPgUp, []int{3}}} {
		key(step.k, tcell.ModShift)
		if m := d.markedFiles(); !slices.Equal(m, step.want) {
			t.Fatalf("Shift+%s marked %v, want %v", step.name, m, step.want)
		}
	}

	// With nothing marked and the cursor on a folder, Ctrl+Down is a plain move.
	d, _, _ = newMultiFileDialog(t)
	d.setFocus(ffList)
	d.sel, d.anchor = 1, 1
	key(tcell.KeyDown, tcell.ModCtrl)
	if d.sel != 2 || d.marked != nil {
		t.Fatalf("Ctrl+Down from a folder: cursor %d, marked %v", d.sel, d.marked)
	}
}

// Opening every file of a huge folder is linear: each marked row once, not
// a scan of the listing per row (50,000 files took tens of seconds).
func TestFileDialogMultiOpensAHugeMarkedSetQuickly(t *testing.T) {
	var got []string
	d := withScreen(NewFileDialog(), tuikittest.NewScreen(120, 40))
	d.ShowOpenMultiOn(newFakeWindowsFS(), "Open", `C:\Backup\`, func(paths []string) { got = paths })
	d.entries = make([]FileEntry, 50000)
	for i := range d.entries {
		d.entries[i] = FileEntry{Name: fmt.Sprintf("q%05d.sql", i)}
	}
	d.markAll()
	start := time.Now()
	d.chooseMarked()
	if took := time.Since(start); took > 2*time.Second {
		t.Fatalf("choosing 50,000 marked files took %v", took)
	}
	if len(got) != 50000 || got[49999] != `C:\Backup\q49999.sql` {
		t.Fatalf("chose %d files, last %q", len(got), got[len(got)-1])
	}
}
