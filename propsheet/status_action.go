package propsheet

import "github.com/radix29/tuikit/widgets"

// StatusActionSpec binds button feedback to a host-owned operation.
type StatusActionSpec struct {
	Label    string
	BusyText string
	Status   *StaticRow
	Busy     func() bool
	// Run returns whether work was accepted. A false return clears the busy
	// text and must not also complete the action.
	Run         func() bool
	FormatError func(error) string
}

// StatusAction presents an operation using an ordinary Button and StaticRow.
// The host owns execution, its busy latch and completion lifetime.
type StatusAction struct {
	Button      *widgets.Button
	status      *StaticRow
	formatError func(error) string
}

// NewStatusAction creates a binding whose callbacks run on the UI goroutine.
// A nil Run leaves the button inert; a nil Status omits feedback.
func NewStatusAction(spec StatusActionSpec) *StatusAction {
	action := &StatusAction{status: spec.Status, formatError: spec.FormatError}
	action.Button = widgets.NewButton(spec.Label, func() {
		if spec.Run == nil || spec.Busy != nil && spec.Busy() {
			return
		}
		action.Complete(spec.BusyText, nil)
		if !spec.Run() {
			action.Complete("", nil)
		}
	})
	return action
}

// Complete displays a result on the UI goroutine after the host accepts it.
// Errors default to "Error: " followed by the error's text.
func (a *StatusAction) Complete(text string, err error) {
	if a.status == nil {
		return
	}
	if err != nil {
		text = "Error: " + err.Error()
		if a.formatError != nil {
			text = a.formatError(err)
		}
	}
	a.status.SetValue(text)
}
