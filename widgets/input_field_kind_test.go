package widgets

import (
	"testing"

	"github.com/gdamore/tcell/v3"
)

func typeInto(f *InputField, text string) {
	for _, r := range text {
		f.HandleKey(tcell.NewEventKey(tcell.KeyRune, string(r), tcell.ModNone))
	}
}

// Each kind keeps only what it allows from the same keystrokes, and every
// keystroke is consumed: a refused letter must not reach a host shortcut.
func TestInputFieldKindFiltersTyping(t *testing.T) {
	for _, tc := range []struct {
		kind InputKind
		want string
	}{
		{InputText, "-1a2.3.4 "},
		{InputDigits, "1234"},
		{InputInteger, "-1234"},
		{InputDecimal, "-12.34"},
	} {
		f := NewInputField("", 20, false)
		f.SetInputKind(tc.kind)
		f.Focus(true)
		for _, r := range "-1a2.3.4 " {
			if !f.HandleKey(tcell.NewEventKey(tcell.KeyRune, string(r), tcell.ModNone)) {
				t.Errorf("kind %d: key %q not consumed", tc.kind, r)
			}
		}
		if got := f.Value(); got != tc.want {
			t.Errorf("kind %d: value = %q, want %q", tc.kind, got, tc.want)
		}
	}
}

// '-' is allowed only at the start, so typing it after digits is refused but
// Home then '-' is accepted.
func TestInputFieldIntegerMinusOnlyLeading(t *testing.T) {
	f := NewInputField("", 10, false)
	f.SetInputKind(InputInteger)
	f.Focus(true)
	typeInto(f, "12-")
	f.HandleKey(tcell.NewEventKey(tcell.KeyHome, "", tcell.ModNone))
	typeInto(f, "-")
	if got := f.Value(); got != "-12" {
		t.Errorf("value = %q, want %q", got, "-12")
	}
}

// A refused key leaves the selection it would have replaced in place, and does
// not fire OnChange.
func TestInputFieldKindRefusedKeyKeepsSelection(t *testing.T) {
	f := NewInputField("", 10, false)
	f.SetInputKind(InputDigits)
	f.Focus(true)
	f.SetValue("42")
	fired := false
	f.OnChange = func(string) { fired = true }
	f.SelectAll()
	typeInto(f, "x")
	if f.Value() != "42" || !f.HasSelection() || fired {
		t.Errorf("value %q, selection %v, OnChange %v; want 42, true, false", f.Value(), f.HasSelection(), fired)
	}
	typeInto(f, "7")
	if f.Value() != "7" || !fired {
		t.Errorf("value %q, OnChange %v; want 7, true", f.Value(), fired)
	}
}

// Paste is all-or-nothing: surrounding blanks are trimmed, but a value with a
// separator in it is refused whole rather than entered as a different number.
func TestInputFieldKindPaste(t *testing.T) {
	f := NewInputField("", 20, false)
	f.SetInputKind(InputDecimal)
	f.Focus(true)
	f.Paste("  12.5\t\n")
	if got := f.Value(); got != "12.5" {
		t.Fatalf("value = %q, want %q", got, "12.5")
	}
	f.Paste("1,024")
	if got := f.Value(); got != "12.5" {
		t.Errorf("value = %q after refused paste, want %q", got, "12.5")
	}
	f.Paste(".7") // a second '.'
	if got := f.Value(); got != "12.5" {
		t.Errorf("value = %q after second dot, want %q", got, "12.5")
	}
	f.SelectAll()
	f.Paste("-3.25")
	if got := f.Value(); got != "-3.25" {
		t.Errorf("value = %q, want pasted -3.25 replacing the selection", got)
	}
}

// SetValue is the host's and is not filtered.
func TestInputFieldKindSetValueUnfiltered(t *testing.T) {
	f := NewInputField("", 10, false)
	f.SetInputKind(InputDigits)
	f.SetValue("n/a")
	if got := f.Value(); got != "n/a" {
		t.Errorf("value = %q, want %q", got, "n/a")
	}
}

// A numeric kind right-aligns the field; InputText leaves alignment alone, and
// SetRightAligned(false) afterwards opts out.
func TestInputFieldNumericKindRightAligns(t *testing.T) {
	for _, k := range []InputKind{InputDigits, InputInteger, InputDecimal} {
		f := NewInputField("", 10, false)
		f.SetInputKind(k)
		if !f.RightAligned() {
			t.Errorf("kind %d: RightAligned() = false, want true", k)
		}
		f.SetRightAligned(false)
		if f.RightAligned() {
			t.Errorf("kind %d: SetRightAligned(false) did not opt out", k)
		}
	}
	f := NewInputField("", 10, false)
	f.SetInputKind(InputText)
	if f.RightAligned() {
		t.Error("InputText right-aligned the field")
	}
	f.SetRightAligned(true)
	f.SetInputKind(InputText)
	if !f.RightAligned() {
		t.Error("InputText cleared an explicit right alignment")
	}
}
