package dialogs

import (
	"github.com/gdamore/tcell/v3"

	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

// DrawSectionHeading draws a section heading inside a dialog: title in
// StyleDialogSection, bold unless the palette sets TitlesPlain, on row y, clipped
// to w, and a dialog-line rule w wide on row y+1. It returns y+2, the first
// row free for the section's content.
//
// Every "title over a rule" heading goes through here, so a dialog's own
// headings can't drift from propsheet's Section rows and page titles (they
// once did: Restore's were drawn not bold). A heading set into the rule on one
// row is a different shape and is not this.
func DrawSectionHeading(s tcell.Screen, x, y, w int, title string) int {
	core.DrawTextClipped(s, x, y, w, theme.StyleTitleWeight(theme.StyleDialogSection()), title)
	core.DrawHLine(s, x, y+1, w, theme.StyleDialogLine())
	return y + 2
}

// DrawSectionRule sets a highlighted caption into a single-row dialog rule.
func DrawSectionRule(s tcell.Screen, x, y, w int, title string) {
	if w <= 0 {
		return
	}
	core.DrawHLine(s, x, y, w, theme.StyleDialogLine())
	core.DrawTextClipped(s, x+1, y, max(0, w-2), theme.StyleDialogHighlight(),
		core.Truncate(" "+title+" ", max(0, w-2)))
}
