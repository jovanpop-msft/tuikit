package dialogs

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

func TestDrawSectionRuleClipsTheCaptionInsideItsRule(t *testing.T) {
	for _, width := range []int{0, 1, 2, 6, 24} {
		s := tuikittest.NewScreen(30, 3)
		s.Fill('~', tcell.StyleDefault)
		DrawSectionRule(s, 2, 1, width, "Custom Properties")
		if s.RuneAt(1, 1) != '~' || s.RuneAt(2+width, 1) != '~' || s.RuneAt(2, 0) != '~' {
			t.Fatalf("caption escaped width %d:\n%s", width, s.Snapshot())
		}
		if width > 0 && s.StyleAt(2, 1) != theme.StyleDialogLine() {
			t.Fatal("rule did not use the live dialog style")
		}
	}
	for _, tc := range []struct {
		title, want string
		width       int
	}{
		{"Custom Properties", " Custom Properties ", 24},
		{"Custom Properties", " Cu…", 6},
		{"界界", " 界…", 6},
	} {
		s := tuikittest.NewScreen(30, 3)
		s.Fill('~', tcell.StyleDefault)
		DrawSectionRule(s, 2, 1, tc.width, tc.title)
		if got := s.Text(3, 1, tc.width-2); !strings.HasPrefix(got, tc.want) {
			t.Fatalf("width %d title %q: caption = %q, want prefix %q", tc.width, tc.title, got, tc.want)
		}
		if s.StyleAt(4, 1) != theme.StyleDialogHighlight() ||
			s.RuneAt(2+tc.width-1, 1) != '─' || s.RuneAt(2+tc.width, 1) != '~' {
			t.Fatalf("caption lost its highlight or rule boundary:\n%s", s.Snapshot())
		}
	}
}

func TestDrawSectionHeadingDrawsABoldTitleOverARule(t *testing.T) {
	s := tuikittest.NewScreen(20, 4)

	next := DrawSectionHeading(s, 2, 1, 10, "Files")

	if next != 3 {
		t.Errorf("next = %d, want 3 (the row under the rule)", next)
	}
	want := "\n  Files\n  ──────────\n"
	if got := s.Snapshot(); got != want {
		t.Errorf("snapshot =\n%q\nwant\n%q", got, want)
	}
	if st := s.StyleAt(2, 1); st != theme.StyleDialogSection().Bold(true) {
		t.Errorf("title style = %v, want StyleDialogSection().Bold(true)", st)
	}
	if st := s.StyleAt(2, 2); st != theme.StyleDialogLine() {
		t.Errorf("rule style = %v, want StyleDialogLine()", st)
	}
}

func TestDrawSectionHeadingClipsTheTitleToTheWidth(t *testing.T) {
	s := tuikittest.NewScreen(20, 3)

	DrawSectionHeading(s, 0, 0, 5, "Files in the backup")

	if got := s.Row(0); got[:6] != "Files " {
		t.Errorf("row 0 = %q, want the title clipped to 5 columns", got)
	}
}
