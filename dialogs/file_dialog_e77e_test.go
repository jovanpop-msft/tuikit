package dialogs

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
)

func pressEnter(d *FileDialog) {
	d.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
}

// A bare drive "C:" typed in the Path field is that drive, not a folder named
// "C:" under the current one.
func TestRemoteBareDriveInPathFieldNavigatesToDriveRoot(t *testing.T) {
	fs := newFakeWindowsFS()
	d := NewFileDialog()
	d.ShowOpenOn(fs, "Select Backup File", `C:\Backup\`, nil)

	d.setFocus(ffPath)
	d.pathField.SetValue("C:")
	pressEnter(d)

	if d.dir != `C:\` {
		t.Errorf(`dir = %q, want C:\ (listErr=%q)`, d.dir, d.listErr)
	}
}

// A bare drive typed as the Save name navigates to the drive root, as a typed
// directory name does, instead of choosing `C:\Backup\C:`.
func TestRemoteBareDriveInNameFieldNavigatesToDriveRoot(t *testing.T) {
	fs := newFakeWindowsFS()
	d := NewFileDialog()
	var chosen string
	d.ShowSaveOn(fs, "Backup Destination", `C:\Backup\`, func(p string) { chosen = p })

	d.setFocus(ffName)
	d.nameField.SetValue("C:")
	pressEnter(d)

	if chosen != "" {
		t.Errorf(`chose %q, want navigation to C:\`, chosen)
	}
	if d.dir != `C:\` {
		t.Errorf(`dir = %q, want C:\ (listErr=%q)`, d.dir, d.listErr)
	}
	if v := d.nameField.Value(); v != "" {
		t.Errorf("name field = %q, want cleared after entering a directory", v)
	}
}

func TestWindowsPathRulesIsAbsAcceptsBareDrive(t *testing.T) {
	w := WindowsPathRules{}
	if !w.IsAbs("C:") {
		t.Error(`IsAbs("C:") = false, want true`)
	}
	if w.IsAbs("C:foo") {
		t.Error(`IsAbs("C:foo") = true, want false: drive-relative is not absolute`)
	}
}

func skipUnlessWindows(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Skip("Windows drive and rooted-path semantics")
	}
}

// localTree returns a temp folder with a "sub" subfolder, the folder's volume
// ("C:") and the folder without it (`\Users\...\Temp\...`).
func localTree(t *testing.T) (dir, vol, rooted string) {
	t.Helper()
	dir = LocalFileSystem{}.Clean(t.TempDir())
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0755); err != nil {
		t.Fatal(err)
	}
	vol = filepath.VolumeName(dir)
	return dir, vol, dir[len(vol):]
}

func TestLocalBareDriveInPathFieldNavigatesToDriveRoot(t *testing.T) {
	skipUnlessWindows(t)
	dir, vol, _ := localTree(t)
	d := NewFileDialog()
	d.ShowOpen("Open", filepath.Join(dir, "sub")+`\`, nil)

	d.setFocus(ffPath)
	d.pathField.SetValue(vol)
	pressEnter(d)

	if want := vol + `\`; d.dir != want {
		t.Errorf("dir = %q, want %q (listErr=%q)", d.dir, want, d.listErr)
	}
}

func TestLocalBareDriveInNameFieldNavigatesToDriveRoot(t *testing.T) {
	skipUnlessWindows(t)
	dir, vol, _ := localTree(t)
	d := NewFileDialog()
	var chosen string
	d.ShowSave("Save", filepath.Join(dir, "sub")+`\`, func(p string) { chosen = p })

	d.setFocus(ffName)
	d.nameField.SetValue(vol)
	pressEnter(d)

	if chosen != "" {
		t.Errorf("chose %q, want navigation to %s\\", chosen, vol)
	}
	if want := vol + `\`; d.dir != want {
		t.Errorf("dir = %q, want %q (listErr=%q)", d.dir, want, d.listErr)
	}
}

// A rooted path ("\Temp") is on the current folder's drive, not under the
// current folder.
func TestLocalRootedPathInPathFieldIsOnCurrentDrive(t *testing.T) {
	skipUnlessWindows(t)
	dir, _, rooted := localTree(t)
	d := NewFileDialog()
	d.ShowOpen("Open", filepath.Join(dir, "sub")+`\`, nil)

	d.setFocus(ffPath)
	d.pathField.SetValue(rooted)
	pressEnter(d)

	if d.dir != dir {
		t.Errorf("dir = %q, want %q (listErr=%q)", d.dir, dir, d.listErr)
	}
}

func TestLocalRootedPathInSaveNameChoosesPathOnCurrentDrive(t *testing.T) {
	skipUnlessWindows(t)
	dir, _, rooted := localTree(t)
	d := NewFileDialog()
	var chosen string
	d.ShowSave("Save", filepath.Join(dir, "sub")+`\`, func(p string) { chosen = p })

	d.setFocus(ffName)
	d.nameField.SetValue(rooted + `\out.sql`)
	pressEnter(d)

	if want := filepath.Join(dir, "out.sql"); chosen != want {
		t.Errorf("chose %q, want %q", chosen, want)
	}
}

// Tab after a drive-relative "C:Win" completes from that drive's root: the
// result is absolute (`C:\Windows\`), not "C:Windows\", which Enter would then
// resolve against the current folder.
func TestLocalTabCompletesBareDrivePrefixToAbsolutePath(t *testing.T) {
	skipUnlessWindows(t)
	dir, vol, _ := localTree(t)
	root := vol + `\`
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Skipf("cannot list %s: %v", root, err)
	}
	var matches []string
	for _, e := range entries {
		if e.IsDir() && len(e.Name()) >= 3 && strings.EqualFold(e.Name()[:3], "win") {
			matches = append(matches, e.Name())
		}
	}
	if len(matches) == 0 {
		t.Skipf("no Win* folder under %s", root)
	}
	for _, typed := range []string{vol + "Win", strings.ToLower(vol) + "win"} {
		d := NewFileDialog()
		d.ShowOpen("Open", filepath.Join(dir, "sub")+`\`, nil)
		d.setFocus(ffPath)
		d.pathField.SetValue(typed)
		d.HandleKey(tcell.NewEventKey(tcell.KeyTab, "", tcell.ModNone))

		got := d.pathField.Value()
		if !filepath.IsAbs(got) || !strings.HasPrefix(strings.ToLower(got), strings.ToLower(root)) {
			t.Errorf("%q + Tab = %q, want an absolute path under %s", typed, got, root)
			continue
		}
		if len(matches) > 1 {
			continue
		}
		match := matches[0]
		if !strings.EqualFold(got, root+match+`\`) {
			t.Errorf("%q + Tab = %q, want %q", typed, got, root+match+`\`)
			continue
		}
		pressEnter(d)
		if d.listErr != "" || !strings.EqualFold(d.dir, root+match) {
			t.Errorf("%q: Enter on %q: dir = %q, want %q (listErr=%q)", typed, got, d.dir, root+match, d.listErr)
		}
	}
}

// A remote host that cannot answer Exists still navigates to the drive root
// for a bare drive typed as the Save name: a root is never a file.
func TestRemoteBareDriveInNameFieldNavigatesWithoutExists(t *testing.T) {
	fs := newFakeWindowsFS()
	fs.existsErr = errors.New("unreachable")
	d := NewFileDialog()
	var chosen string
	d.ShowSaveOn(fs, "Backup Destination", `C:\Backup\`, func(p string) { chosen = p })

	d.setFocus(ffName)
	d.nameField.SetValue("C:")
	pressEnter(d)

	if chosen != "" {
		t.Errorf(`chose %q, want navigation to C:\`, chosen)
	}
	if d.dir != `C:\` {
		t.Errorf(`dir = %q, want C:\ (listErr=%q)`, d.dir, d.listErr)
	}
}

func TestWindowsPathRulesIsAbsRejectsNonLetterDrive(t *testing.T) {
	if (WindowsPathRules{}).IsAbs("1:") {
		t.Error(`IsAbs("1:") = true, want false: not a drive letter`)
	}
}

// A UNC name is not a rooted path on dir's drive.
func TestLocalJoinUNCIsNotOnCurrentDrive(t *testing.T) {
	skipUnlessWindows(t)
	if got := (LocalFileSystem{}).Join(`C:\x`, `\\srv\share`); got == `C:\srv\share` {
		t.Errorf(`Join(C:\x, \\srv\share) = %q, want not on drive C:`, got)
	}
}
