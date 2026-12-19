package loop

import (
	"context"
	"time"
)

// LatestRunOptions adds host eligibility and panic repair to a latest-only read.
// Accept and Repair run on the UI goroutine after Latest releases the context.
// A nil Accept accepts the current result; a nil Repair only releases its run.
type LatestRunOptions struct {
	Timeout time.Duration
	Accept  func() bool
	Repair  func()
}

// RunLatest composes Latest, Runner and Post for one result, including errors.
// Call it on the UI goroutine; work runs in the background and must not touch UI.
// Runner.Post must queue callbacks back to that UI goroutine. Superseded results
// and repairs are discarded; Cancel still permits a queued result, unlike Abandon.
// The returned token is available for host bookkeeping, not another Done guard.
//
// Nil runner, runner.Post, latest, parent, work or apply is a programmer error:
// RunLatest panics before beginning a run or launching work.
func RunLatest[T any](runner *Runner, latest *Latest, parent context.Context, what string,
	opts LatestRunOptions, work func(context.Context) (T, error), apply func(T, error)) int {
	if runner == nil || runner.Post == nil || latest == nil || parent == nil || work == nil || apply == nil {
		panic("loop.RunLatest: runner, Post, latest, parent, work and apply must be nonnil")
	}
	var ctx context.Context
	var token int
	if opts.Timeout > 0 {
		ctx, token = latest.BeginTimeout(parent, opts.Timeout)
	} else {
		ctx, token = latest.Begin(parent)
	}
	accept := func() bool {
		return latest.Done(token) && (opts.Accept == nil || opts.Accept())
	}
	runner.GoRepair(what, func() {
		if accept() && opts.Repair != nil {
			opts.Repair()
		}
	}, func() {
		value, err := work(ctx)
		runner.Post(func() {
			if accept() {
				apply(value, err)
			}
		})
	})
	return token
}
