package propsheet

import (
	"errors"
	"testing"

	"github.com/gdamore/tcell/v3"
)

func TestStatusActionUsesHostBusyState(t *testing.T) {
	status := Static("Last action", "Ready")
	busy, runs := false, 0
	action := NewStatusAction(StatusActionSpec{
		Label: "Update", Status: status, BusyText: "Updating...",
		Busy: func() bool { return busy },
		Run: func() bool {
			if status.Value() != "Updating..." {
				t.Fatalf("run saw status %q", status.Value())
			}
			busy = true
			runs++
			return true
		},
	})
	action.Button.Focus(true)
	press := func() {
		t.Helper()
		if !action.Button.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone)) {
			t.Fatal("focused button refused Enter")
		}
	}
	press()
	status.SetValue("Progress")
	press()
	if runs != 1 || status.Value() != "Progress" {
		t.Fatalf("busy press: runs=%d status=%q", runs, status.Value())
	}
	busy = false
	action.Complete("Updated", nil)
	if status.Value() != "Updated" {
		t.Fatalf("completion status=%q", status.Value())
	}
	press()
	if runs != 2 || status.Value() != "Updating..." {
		t.Fatalf("retry: runs=%d status=%q", runs, status.Value())
	}
}

func TestStatusActionCompletion(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		format func(error) string
		want   string
	}{
		{"success", nil, nil, "Done"},
		{"error", errors.New("refused"), nil, "Error: refused"},
		{"custom error", errors.New("refused"), func(err error) string { return "Failed: " + err.Error() }, "Failed: refused"},
		{"success ignores formatter", nil, func(error) string { return "unexpected formatting" }, "Done"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status := Static("Last action", "Ready")
			var action *StatusAction
			action = NewStatusAction(StatusActionSpec{
				Status: status, BusyText: "Working", FormatError: tc.format,
				Run: func() bool {
					action.Complete("Done", tc.err)
					return true
				},
			})
			action.Button.OnClick()
			if status.Value() != tc.want {
				t.Fatalf("synchronous completion=%q, want %q", status.Value(), tc.want)
			}
		})
	}
}

func TestStatusActionDeclinedAndMissingRun(t *testing.T) {
	for _, tc := range []struct {
		name string
		run  bool
		want string
		runs int
	}{
		{"declined", true, "", 1},
		{"missing", false, "Ready", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status := Static("Last action", "Ready")
			runs := 0
			spec := StatusActionSpec{
				Status: status, BusyText: "Working",
				Run: func() bool {
					runs++
					return false
				},
			}
			if !tc.run {
				spec.Run = nil
			}
			action := NewStatusAction(spec)
			action.Button.OnClick()
			if status.Value() != tc.want || runs != tc.runs {
				t.Fatalf("runs=%d status=%q, want %d and %q", runs, status.Value(), tc.runs, tc.want)
			}
		})
	}
}

func TestStatusActionWithoutStatus(t *testing.T) {
	runs, formats := 0, 0
	action := NewStatusAction(StatusActionSpec{
		Run: func() bool { runs++; return true },
		FormatError: func(error) string {
			formats++
			return "error"
		},
	})
	action.Button.OnClick()
	action.Complete("Done", errors.New("refused"))
	if runs != 1 || formats != 0 {
		t.Fatalf("runs=%d formats=%d, want 1 and 0", runs, formats)
	}
}
