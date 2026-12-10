package editor

import (
	"strings"
	"testing"

	"github.com/radix29/tuikit/tuikittest"
)

// An editor flush against a frame (or above a splitter bar) drew its
// scrollbar tracks as │ and ─ beside the border's own line, which read as two
// lines. SetFrameEdges shades the track on each side it names; the thumb and
// the other side are unchanged.
func TestEditorFrameEdgesShadeScrollbarTracks(t *testing.T) {
	const w, h = 20, 5
	lines := make([]string, 12)
	for i := range lines {
		lines[i] = "x"
	}
	lines[0] = strings.Repeat("wide ", 10) // wider than the editor: a horizontal bar too
	for _, tc := range []struct {
		right, bottom  bool
		vTrack, hTrack string
	}{
		{false, false, "│", "─"},
		{true, false, "░", "─"},
		{false, true, "│", "░"},
		{true, true, "░", "░"},
	} {
		e := NewEditor(nil)
		e.SetBounds(0, 0, w, h)
		e.SetText(strings.Join(lines, "\n"))
		e.SetFrameEdges(tc.right, tc.bottom)
		s := tuikittest.NewMockScreen(t, w, h)
		e.Draw(s)
		// Scrolled to the top-left, so each bar's thumb is at its start and its
		// far end is track: the vertical bar's last content row (the bottom row
		// is the horizontal bar), and the horizontal bar's last column.
		if got, _, _ := s.Get(w-1, h-2); got != tc.vTrack {
			t.Errorf("right=%v: vertical track = %q, want %q", tc.right, got, tc.vTrack)
		}
		if got, _, _ := s.Get(w-2, h-1); got != tc.hTrack {
			t.Errorf("bottom=%v: horizontal track = %q, want %q", tc.bottom, got, tc.hTrack)
		}
		if got, _, _ := s.Get(w-1, 0); got != "█" {
			t.Errorf("right=%v bottom=%v: vertical thumb = %q, want █", tc.right, tc.bottom, got)
		}
	}
}
