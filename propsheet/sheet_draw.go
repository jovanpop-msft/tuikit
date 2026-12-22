package propsheet

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/dialogs"
	"github.com/radix29/tuikit/theme"
)

// ---------------------------------------------------------------------------
// Draw
// ---------------------------------------------------------------------------

func (p *PropertySheet) Draw(s tcell.Screen) {
	if !p.Visible() {
		return
	}
	p.recomputeSize()
	p.DrawBase(s)
	inner := p.InnerRect()

	headerSt := theme.StyleDialog()
	core.DrawText(s, inner.X, inner.Y, headerSt, p.headerLeft)
	core.DrawTextRight(s, inner.X, inner.Y, inner.W, headerSt, p.headerRight)
	sep := theme.StyleDialogLine()
	core.DrawHLine(s, inner.X, inner.Y+1, inner.W, sep)

	bodyY := inner.Y + 2
	bodyBottom := p.ButtonRowY() - 2 // one row reserved for the hint/message line
	bodyH := max(0, bodyBottom-bodyY)

	p.pageList.SetBounds(inner.X, bodyY, pageListWidth, bodyH)
	p.pageList.Draw(s)
	core.DrawVLine(s, inner.X+pageListWidth, bodyY, bodyH, theme.StyleDialogListBorder())

	contentX := inner.X + pageListWidth + 2
	contentW := max(0, inner.Right()-contentX)
	p.drawContent(s, contentX, bodyY, contentW, bodyH)

	msgY := bodyBottom
	if p.message != "" {
		st := headerSt
		if p.messageIsErr {
			st = theme.StyleDialogError()
		}
		core.DrawTextClipped(s, inner.X, msgY, inner.W, st, p.message)
	} else {
		hintSt := theme.StyleDialogDim()
		core.DrawTextClipped(s, inner.X, msgY, inner.W, hintSt, p.hints)
	}

	p.DrawSeparator(s)
	activeIdx := -1
	if p.zone == zoneButtons {
		activeIdx = p.btnFocus
	}
	labels := p.buttonLabels()
	// Every button greys while applying except Cancel/Close, and that one only while
	// pressing it would stop the run (canCancelApply): activateButton refuses the
	// rest, and a live-looking button that does nothing on Enter reads as a hang.
	var disabled []bool
	if p.applying {
		disabled = make([]bool, len(labels))
		for i, b := range p.buttons() {
			disabled[i] = !(p.canCancelApply() && b.dismisses())
		}
	}
	p.DrawButtonsGated(s, labels, activeIdx, disabled)
	// After the buttons, never before: on a clamped rect DrawButtonsGated clears the
	// whole button row, wiping the spinner.
	p.drawApplying(s, labels)

	if f := p.PageForm(p.current); f != nil {
		if p.PageState(p.current) != PageReady || bodyH <= 0 {
			f.staticTip.row = nil
		}
		if p.zone == zoneForm {
			f.DrawOverlay(s)
		} else {
			f.drawStaticTooltip(s)
		}
	}
}

// drawApplying paints the spinner and label at the left end of the button row,
// opposite the buttons (where Connect puts its own), clipped short of the first
// button on a dialog clamped too narrow for both.
func (p *PropertySheet) drawApplying(s tcell.Screen, labels []string) {
	if !p.applying {
		return
	}
	x := p.InnerRect().X + 1
	y := p.ButtonRowY()
	avail := p.ButtonRowStartX(labels) - 1 - x
	sw := ApplyingSpinner.Width()
	if avail < sw {
		return
	}
	st := theme.StyleDialog()
	ApplyingSpinner.DrawSince(s, x, y, st, p.applyStarted)
	core.DrawTextClipped(s, x+sw+1, y, avail-sw-1, st, p.applyingLabel)
}

func (p *PropertySheet) drawContent(s tcell.Screen, x, y, w, h int) {
	if p.current < 0 || p.current >= len(p.pages) || h <= 0 {
		return
	}
	slot := &p.pages[p.current]
	contentY := dialogs.DrawSectionHeading(s, x, y, w, slot.title)
	contentH := max(0, h-2)
	dimSt := theme.StyleDialogDim()

	switch slot.state {
	case PageNotLoaded, PageLoading:
		core.DrawText(s, x, contentY, dimSt, Strings.Loading)
	case PageError:
		errSt := theme.StyleDialogError()
		msg := Strings.Error
		if slot.err != nil {
			msg = Strings.Error + ": " + slot.err.Error()
		}
		core.DrawTextClipped(s, x, contentY, w, errSt, msg)
		core.DrawText(s, x, contentY+2, dimSt, Strings.Retry)
	case PageReady:
		if slot.form != nil {
			// The content runs to the frame's right side (Draw's contentW).
			slot.form.SetFrameRight(true)
			slot.form.SetBounds(x, contentY, w, contentH)
			slot.form.Draw(s)
		}
	}
}
