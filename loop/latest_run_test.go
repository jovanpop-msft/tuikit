package loop

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestRunLatestSupersedesAQueuedResultWithoutReleasingItsReplacement(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var latest Latest
		posts := make(chan func(), 4)
		r := &Runner{Post: func(fn func()) { posts <- fn }}
		contexts := make(chan context.Context, 2)
		gate := make(chan struct{})
		defer func() {
			if gate != nil {
				close(gate)
			}
		}()
		applied, accepted := 0, 0
		opts := LatestRunOptions{Accept: func() bool { accepted++; return true }}
		work := func(ctx context.Context) (int, error) {
			contexts <- ctx
			return 1, nil
		}
		RunLatest(r, &latest, context.Background(), "A", opts, work, func(v int, _ error) { applied = v })
		first := <-contexts
		synctest.Wait()
		if len(posts) != 1 || latest.Idle() {
			t.Fatal("completion did not wait for the UI queue")
		}
		RunLatest(r, &latest, context.Background(), "B", opts, func(ctx context.Context) (int, error) {
			contexts <- ctx
			<-gate
			return 2, nil
		}, func(v int, _ error) { applied = v })
		second := <-contexts
		if first.Err() != context.Canceled {
			t.Fatal("superseding did not cancel A")
		}
		(<-posts)()
		if applied != 0 || accepted != 0 || latest.Idle() || second.Err() != nil {
			t.Fatal("stale completion applied, tested eligibility or released B")
		}
		close(gate)
		synctest.Wait()
		gate = nil
		(<-posts)()
		if applied != 2 || accepted != 1 || !latest.Idle() || second.Err() != context.Canceled {
			t.Fatal("current result did not apply once and release its context")
		}
	})
}

func TestRunLatestSuccessErrorAndDeclinedResultReleaseBeforeAcceptance(t *testing.T) {
	for _, accept := range []bool{false, true} {
		for _, fail := range []bool{false, true} {
			synctest.Test(t, func(t *testing.T) {
				var latest Latest
				posts := make(chan func(), 1)
				contexts := make(chan context.Context, 1)
				r := &Runner{Post: func(fn func()) { posts <- fn }}
				wantErr := errors.New("read failed")
				calls := 0
				RunLatest(r, &latest, context.Background(), "read", LatestRunOptions{
					Accept: func() bool {
						if !latest.Idle() {
							t.Fatal("Accept ran before release")
						}
						return accept
					},
					Repair: func() { t.Fatal("normal completion ran panic repair") },
				}, func(ctx context.Context) (int, error) {
					contexts <- ctx
					if fail {
						return 7, wantErr
					}
					return 7, nil
				}, func(value int, err error) {
					calls++
					if value != 7 || fail != errors.Is(err, wantErr) {
						t.Fatalf("apply received %d, %v", value, err)
					}
				})
				ctx := <-contexts
				(<-posts)()
				if calls != map[bool]int{false: 0, true: 1}[accept] || !latest.Idle() || ctx.Err() != context.Canceled {
					t.Fatal("completion lost its acceptance or context-release contract")
				}
			})
		}
	}
}

func TestRunLatestPanicRepairIsCurrentAcceptedAndBeforeReport(t *testing.T) {
	for _, mode := range []string{"current", "superseded", "declined", "no repair"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var latest Latest
				posts := make(chan func(), 4)
				var events []string
				r := &Runner{
					Post: func(fn func()) { posts <- fn },
					Report: func(what string, _ any, _ []byte) {
						posts <- func() { events = append(events, what) }
					},
				}
				contexts := make(chan context.Context, 1)
				opts := LatestRunOptions{
					Accept: func() bool { return mode != "declined" },
					Repair: func() {
						if !latest.Idle() {
							t.Fatal("repair ran before release")
						}
						events = append(events, "repair")
					},
				}
				if mode == "no repair" {
					opts.Repair = nil
				}
				RunLatest(r, &latest, context.Background(), "report", opts, func(ctx context.Context) (int, error) {
					contexts <- ctx
					panic("read panic")
				}, func(int, error) { t.Fatal("panic applied an ordinary result") })
				ctx := <-contexts
				synctest.Wait()
				var replacement context.Context
				if mode == "superseded" {
					replacement, _ = latest.Begin(context.Background())
					defer latest.Abandon()
				}
				(<-posts)()
				(<-posts)()
				want := []string{"report"}
				if mode == "current" {
					want = []string{"repair", "report"}
				}
				if !slices.Equal(events, want) || ctx.Err() != context.Canceled {
					t.Fatalf("panic events = %v, want %v; context = %v", events, want, ctx.Err())
				}
				if mode == "superseded" {
					if latest.Idle() || replacement.Err() != nil {
						t.Fatal("stale panic released the replacement")
					}
				} else if !latest.Idle() {
					t.Fatal("current panic retained its context")
				}
			})
		})
	}
}

func TestRunLatestCancelAllowsQueuedResultAndAbandonRejectsIt(t *testing.T) {
	for _, abandon := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			var latest Latest
			posts := make(chan func(), 1)
			r := &Runner{Post: func(fn func()) { posts <- fn }}
			applied := false
			RunLatest(r, &latest, context.Background(), "read", LatestRunOptions{},
				func(context.Context) (int, error) { return 1, nil },
				func(int, error) { applied = true })
			synctest.Wait()
			if abandon {
				latest.Abandon()
			} else {
				latest.Cancel()
			}
			(<-posts)()
			if applied == abandon || !latest.Idle() {
				t.Fatal("Cancel/Abandon queued-result contract changed")
			}
		})
	}
}

func TestRunLatestReceivesParentCancellationAndTimeout(t *testing.T) {
	for _, timeout := range []time.Duration{0, time.Hour} {
		synctest.Test(t, func(t *testing.T) {
			parent, cancel := context.WithCancel(context.Background())
			defer cancel()
			var latest Latest
			posts := make(chan func(), 1)
			r := &Runner{Post: func(fn func()) { posts <- fn }}
			var received error
			RunLatest(r, &latest, parent, "read", LatestRunOptions{Timeout: timeout},
				func(ctx context.Context) (int, error) {
					<-ctx.Done()
					return 0, ctx.Err()
				}, func(_ int, err error) { received = err })
			if timeout == 0 {
				cancel()
			}
			(<-posts)()
			want := error(context.Canceled)
			if timeout > 0 {
				want = context.DeadlineExceeded
			}
			if !errors.Is(received, want) || !latest.Idle() {
				t.Fatalf("cancellation = %v, want %v; idle = %v", received, want, latest.Idle())
			}
		})
	}
}

func TestRunLatestRejectsMissingArgumentsBeforeBeginning(t *testing.T) {
	for _, missing := range []string{"runner", "Post", "latest", "parent", "work", "apply"} {
		t.Run(missing, func(t *testing.T) {
			var latest Latest
			ctx, token := latest.Begin(context.Background())
			defer latest.Abandon()
			l := &latest
			var parent context.Context = context.Background()
			r := &Runner{Post: func(func()) { t.Error("invalid call posted a callback") }}
			work := func(context.Context) (int, error) { t.Error("invalid call launched work"); return 0, nil }
			apply := func(int, error) {}
			switch missing {
			case "runner":
				r = nil
			case "Post":
				r.Post = nil
			case "latest":
				l = nil
			case "parent":
				parent = nil
			case "work":
				work = nil
			case "apply":
				apply = nil
			}
			func() {
				defer func() {
					if recover() == nil {
						t.Error("invalid call did not panic synchronously")
					}
				}()
				RunLatest(r, l, parent, "invalid", LatestRunOptions{}, work, apply)
			}()
			if ctx.Err() != nil || !latest.Current(token) || latest.Idle() {
				t.Fatal("invalid call changed the existing run")
			}
		})
	}
}
