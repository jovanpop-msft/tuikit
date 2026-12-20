package editor

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/tuikittest"
)

func TestEditorReadOnlyHistoryActionsKeepTextAndPendingHistory(t *testing.T) {
	for _, action := range []string{"undo", "redo"} {
		t.Run(action, func(t *testing.T) {
			e := newTestEditor("SELECT 1;")
			e.Paste("-- note\n")
			wantAfter := "SELECT 1;"
			run := e.Undo
			if action == "redo" {
				e.Undo()
				run = e.Redo
				wantAfter = "-- note\nSELECT 1;"
			}
			e.SelectRange(0, 0, 0, 3)
			e.SetReadOnly(true)
			before, version, selected := e.Text(), e.Document().Version(), e.SelectedText()
			run()
			if e.Text() != before || e.Document().Version() != version || e.SelectedText() != selected {
				t.Fatalf("read-only %s changed the document or selection: %q -> %q", action, before, e.Text())
			}
			e.SetReadOnly(false)
			run()
			if got := e.Text(); got != wantAfter {
				t.Fatalf("%s after unlocking = %q, want retained history %q", action, got, wantAfter)
			}
		})
	}
}

func TestEditorReadOnlyTransitionRetiresCommittableCompletion(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  tcell.Key
	}{{"enter", tcell.KeyEnter}, {"tab", tcell.KeyTab}} {
		t.Run(tc.name, func(t *testing.T) {
			e := newTestEditor("")
			e.SetCompletionProvider(testCompletionProvider("Customers"))
			typeString(e, "Cu")
			if !e.OverlayActive() {
				t.Fatal("fixture did not open a committable completion")
			}
			before, version := e.Text(), e.Document().Version()
			e.SetReadOnly(true)
			if e.OverlayActive() {
				t.Error("read-only transition left the old completion popup active")
			}
			e.HandleKey(tuikittest.Key(tc.key, tcell.ModNone))
			if e.Text() != before || e.Document().Version() != version {
				t.Fatalf("old completion edited read-only text: %q -> %q", before, e.Text())
			}
			e.SetReadOnly(false)
			typeString(e, "s")
			e.HandleKey(tuikittest.Key(tcell.KeyTab, tcell.ModNone))
			if e.Text() != "Customers" {
				t.Fatalf("fresh completion after unlocking = %q", e.Text())
			}
		})
	}
}
