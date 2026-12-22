package dialogs

import (
	"fmt"

	"github.com/gdamore/tcell/v3"

	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/loop"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/widgets"
)

// TaskProgressView is what one host's progress view of a loop.Task differs in
// from another's: the rows above the bar, whether a label sits over it, and
// the wording of the message under it.
type TaskProgressView struct {
	Header        []string // "Database : x", …, one row each from inner.Y+1
	ProgressLabel bool     // a Strings.TaskProgress row, and a blank one, above the bar

	// Message words the task's state for the last rows, and says whether it is
	// an error (drawn in the dialog's error style). Nil means TaskMessage. A
	// host's own usually names the operation ("Backup completed
	// successfully.") and adds what only it knows about a failure.
	Message func(t *loop.Task) (msg string, isErr bool)
}

const (
	progressDismiss widgets.ButtonID = "progress-dismiss"
	progressCancel  widgets.ButtonID = "progress-cancel"
)

// TaskProgress is the percentage body and action row for an existing modal.
// It observes a caller-owned task on the UI goroutine and never starts it.
type TaskProgress struct {
	task              *loop.Task
	view              TaskProgressView
	cancelLabel       string
	modal             *ModalDialog
	buttons, previous *widgets.ButtonGroup
	dismiss           func()
	restore           func()
}

// NewTaskProgress configures a view. A view without a task cannot be attached.
func NewTaskProgress(task *loop.Task, view TaskProgressView, cancelLabel string) *TaskProgress {
	return &TaskProgress{task: task, view: view, cancelLabel: cancelLabel}
}

// TaskProgress returns the modal's attached task view, if any.
func (d *ModalDialog) TaskProgress() *TaskProgress { return d.taskProgress }

// Attach borrows the modal footer until Detach, retiring any old attachment
// and held field capture. It returns false without changing either side if the view,
// task, modal, or dismiss action is missing. Dismiss must close the host
// without cancelling the task; Cancel requests cancellation without closing.
// Restore, if set, resumes the host's regular body after its footer returns.
func (p *TaskProgress) Attach(modal *ModalDialog, dismiss, restore func()) bool {
	if p == nil || p.task == nil || modal == nil || dismiss == nil {
		return false
	}
	p.Detach()
	if previous := modal.taskProgress; previous != nil {
		previous.Detach()
	}
	if modal.FieldGesture != nil {
		modal.FieldGesture.Cancel()
	}
	group := widgets.NewButtonGroup(nil)
	p.modal, p.buttons, p.previous = modal, group, modal.ButtonGroup()
	p.restore = restore
	p.dismiss = func() {
		if p.buttons == group && p.active() {
			dismiss()
		}
	}
	group.SetOptions(ModalButtonOptions(progressDismiss, p.dismiss, nil))
	p.setActions()
	modal.SetButtonGroup(group)
	modal.taskProgress = p
	return true
}

// Detach retires the progress buttons and restores the modal's regular footer.
func (p *TaskProgress) Detach() {
	d, previous, restore := p.modal, p.previous, p.restore
	p.modal, p.buttons, p.previous, p.dismiss, p.restore = nil, nil, nil, nil, nil
	if d != nil && d.taskProgress == p {
		d.taskProgress = nil
		d.SetButtonGroup(previous)
		if restore != nil {
			restore()
		}
	}
}

func (p *TaskProgress) active() bool {
	return p.modal != nil && p.modal.Visible() && p.modal.taskProgress == p
}

func (p *TaskProgress) setActions() {
	label := Strings.TaskHide
	if p.task.Done {
		label = Strings.Close
	}
	actions := []widgets.ButtonAction{{ID: progressDismiss, Label: label, Run: p.dismiss}}
	if !p.task.Done {
		group := p.buttons
		actions = append(actions, widgets.ButtonAction{
			ID: progressCancel, Label: p.cancelLabel, Run: func() {
				if p.buttons != group || !p.active() {
					return
				}
				if p.task.Done {
					p.dismiss()
				} else {
					p.task.Cancel()
				}
			},
		})
	}
	p.buttons.SetActions(actions)
}

func (p *TaskProgress) syncActions() {
	if p.task.Done && p.buttons.Len() != 1 {
		p.setActions()
	}
}

func (p *TaskProgress) Draw(s tcell.Screen) {
	if !p.active() {
		return
	}
	d, group, view := p.modal, p.buttons, p.view
	// Host code runs before painting: a Message that dismisses leaves no frame.
	message := view.Message
	if message == nil {
		message = TaskMessage
	}
	msg, isErr := message(p.task)
	if p.buttons != group || !p.active() {
		return
	}
	view.Message = func(*loop.Task) (string, bool) { return msg, isErr }
	d.DrawBase(s)
	inner := d.InnerRect()
	inner.H = max(0, d.ButtonRowY()-1-inner.Y)
	if inner.W > 0 && inner.H > 0 {
		clip := core.NewClipScreen(s)
		clip.SetClip(inner)
		DrawTaskProgress(clip, inner, inner.Bottom(), p.task, view)
	}
	d.DrawSeparator(s)
	p.syncActions()
	d.DrawButtonGroup(s)
}

func (p *TaskProgress) HandleKey(ev *tcell.EventKey) bool {
	if !p.active() {
		return false
	}
	p.syncActions()
	return p.buttons.HandleKey(ev)
}

func (p *TaskProgress) HandleMouse(ev *tcell.EventMouse) bool {
	if !p.active() {
		return false
	}
	if !p.modal.ConsumeOutsideClick(ev) {
		p.syncActions()
		p.modal.HandleButtonGroupMouse(ev)
	}
	return true
}

// TaskMessage is TaskProgressView's default wording: Strings.TaskCancelled,
// TaskFailed with the error, or TaskCompleted once t is done, else t.Message,
// or TaskStarting before the first report. Only a cancel or a failure is an
// error.
func TaskMessage(t *loop.Task) (msg string, isErr bool) {
	switch {
	case t.Done && t.Cancelled:
		return Strings.TaskCancelled, true
	case t.Done && t.Err != nil:
		return fmt.Sprintf(Strings.TaskFailed, t.Err), true
	case t.Done:
		return Strings.TaskCompleted, false
	case t.Message == "":
		return Strings.TaskStarting, false
	}
	return t.Message, false
}

// DrawTaskProgress draws a progress view of t into inner, stopping above row
// bottom (a dialog's button separator): v's header rows, then, once there is a
// task, a widgets.DrawProgressBar (full once t succeeded), the elapsed and
// remaining times (core.FormatClock, from t.Times), and v's message wrapped
// over every row left. With t nil it draws only the header.
//
// The message gets every remaining row because a failed task's error is
// usually the server's or the OS's own text, far longer than one line, and the
// only thing on the screen the user still needs: drawn on one clipped line, a
// SQL Server restore failure stopped right before the part that said what went
// wrong.
func DrawTaskProgress(s tcell.Screen, inner core.Rect, bottom int, t *loop.Task, v TaskProgressView) {
	labelStyle := theme.StyleDialog()
	lx := inner.X + 1
	w := inner.W - 2

	for i, h := range v.Header {
		core.DrawTextClipped(s, lx, inner.Y+1+i, w, labelStyle, h)
	}
	if t == nil {
		return
	}
	y := inner.Y + len(v.Header) + 2
	if v.ProgressLabel {
		core.DrawTextClipped(s, lx, y, w, labelStyle, Strings.TaskProgress)
		y += 2
	}
	pct := t.Progress
	if t.Done && t.Err == nil {
		pct = 100
	}
	widgets.DrawProgressBar(s, lx, y, w, pct, labelStyle)

	elapsed, remaining, haveRemaining := t.Times()
	core.DrawTextClipped(s, lx, y+2, w, labelStyle, Strings.TaskElapsed+" "+core.FormatClock(elapsed))
	rem := Strings.TaskNoEstimate
	if haveRemaining {
		rem = core.FormatClock(remaining)
	}
	core.DrawTextClipped(s, lx, y+3, w, labelStyle, Strings.TaskRemaining+" "+rem)

	message := v.Message
	if message == nil {
		message = TaskMessage
	}
	msg, isErr := message(t)
	msgStyle := labelStyle
	if isErr {
		msgStyle = theme.StyleDialogError()
	}
	msgY := y + 5
	for i, ln := range core.WrapTextLimit(msg, w, bottom-msgY) {
		core.DrawTextClipped(s, lx, msgY+i, w, msgStyle, ln)
	}
}
