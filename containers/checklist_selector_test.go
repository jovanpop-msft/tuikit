package containers

import (
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/controls"
)

func checklistActivate(t *testing.T, menu *controls.ContextMenu, label string) {
	t.Helper()
	for i, item := range menu.Items() {
		if item.Label != label {
			continue
		}
		menu.SetHover(i)
		menu.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
		return
	}
	t.Fatalf("menu lacks %q: %v", label, menu.Items())
}

func checklistShow[T comparable](t *testing.T, c *ChecklistSelector[T], menu *controls.ContextMenu) {
	t.Helper()
	if err := c.Show(menu, 3, 4); err != nil {
		t.Fatal(err)
	}
}

func TestChecklistStagedRefreshCancelAndImmutableCommit(t *testing.T) {
	accepted := []int{0, 9} // 9 is temporarily absent from the offered set.
	seeds, commits := 0, 0
	var committed []int
	var selector ChecklistSelector[int]
	var menu controls.ContextMenu
	selector.SetConfig(ChecklistConfig[int]{
		Values: func() []int { return []int{0, 1} },
		Label:  func(int) string { return "same label" },
		Mode:   ChecklistStaged,
		Seed: func() []int {
			seeds++
			return accepted
		},
		Commit: func(values []int) {
			commits++
			committed = slices.Clone(values)
			values[0] = 100 // A host must not acquire the controller's backing array.
		},
		CommitLabel:   func([]int) string { return "Read" },
		CommitEnabled: func(values []int) bool { return len(values) > 0 },
		Extra: func() []controls.MenuItem {
			return []controls.MenuItem{{Label: "Clear", KeepOpen: true, Action: selector.ClearDraft}}
		},
	})
	checklistShow(t, &selector, &menu)
	checklistActivate(t, &menu, controls.CheckOff+"same label")
	if !slices.Equal(selector.Draft(), []int{0, 9, 1}) || seeds != 1 || commits != 0 || !menu.OverlayActive() {
		t.Fatalf("refresh reseeded/committed: draft=%v seeds=%d commits=%d", selector.Draft(), seeds, commits)
	}
	if menu.Items()[1].Label != controls.CheckOn+"same label" {
		t.Fatal("keep-open refresh did not update the duplicate-label identity")
	}
	menu.HandleKey(tcell.NewEventKey(tcell.KeyEscape, "", tcell.ModNone))
	if commits != 0 || !slices.Equal(accepted, []int{0, 9}) {
		t.Fatal("Escape changed accepted values")
	}
	checklistShow(t, &selector, &menu)
	if !slices.Equal(selector.Draft(), accepted) || seeds != 2 {
		t.Fatalf("reopen did not reseed accepted state: %v", selector.Draft())
	}
	draft := selector.Draft()
	draft[0] = 200
	checklistActivate(t, &menu, "Read")
	if commits != 1 || !slices.Equal(committed, []int{0, 9}) || selector.Draft()[0] != 0 || menu.OverlayActive() {
		t.Fatalf("immutable closing commit: commits=%d requested=%v draft=%v", commits, committed, selector.Draft())
	}
}

func TestChecklistStagedBulkMissingRefsAndLiveCommitGate(t *testing.T) {
	var selector ChecklistSelector[int]
	var menu controls.ContextMenu
	offered := []int{1, 2}
	commits := 0
	allow := true
	selector.SetConfig(ChecklistConfig[int]{
		Values: func() []int { return offered },
		Label:  func(int) string { return "value" },
		Mode:   ChecklistStaged,
		Seed:   func() []int { return []int{9, 9} },
		Commit: func([]int) { commits++ },
		CommitLabel: func([]int) string {
			return "Read"
		},
		CommitEnabled: func(values []int) bool { return allow && len(values) > 0 },
		Extra: func() []controls.MenuItem {
			return []controls.MenuItem{
				{Label: "All", KeepOpen: true, Action: func() { selector.SetDraft(offered) }},
				{Label: "Clear", KeepOpen: true, Action: selector.ClearDraft},
			}
		},
	})
	checklistShow(t, &selector, &menu)
	if !slices.Equal(selector.Draft(), []int{9}) {
		t.Fatal("missing refs were dropped or duplicated")
	}
	checklistActivate(t, &menu, "Clear")
	read := menu.Items()[len(menu.Items())-1]
	read.Action()
	if read.Enabled() || commits != 0 || len(selector.Draft()) != 0 {
		t.Fatal("empty draft committed or retained missing refs")
	}
	checklistActivate(t, &menu, "All")
	offered[0] = 3
	if !slices.Equal(selector.Draft(), []int{1, 2}) {
		t.Fatal("SetDraft borrowed the host's slice")
	}
	read = menu.Items()[len(menu.Items())-1]
	allow = false
	read.Action()
	if read.Enabled() || commits != 0 {
		t.Fatal("captured commit bypassed a changed host gate")
	}
}

func TestChecklistLiveReorderedIdentityRefusalAndRefresh(t *testing.T) {
	values := []int{0, 1}
	selected := []int{0}
	writes, refusals := 0, 0
	var selector ChecklistSelector[int]
	var menu controls.ContextMenu
	selector.SetConfig(ChecklistConfig[int]{
		Values:  func() []int { return values },
		Label:   func(int) string { return "value" },
		Checked: func(value int) bool { return slices.Contains(selected, value) },
		Toggle: func(value int) ToggleResult {
			if i := slices.Index(selected, value); i >= 0 {
				if len(selected) == 1 {
					return ToggleResult{Reason: "keep one"}
				}
				selected = slices.Delete(selected, i, i+1)
			} else {
				selected = append(selected, value)
			}
			writes++
			return ToggleResult{Accepted: true}
		},
		OnRefuse: func(value int, reason string) {
			if value != 0 || reason != "keep one" {
				t.Fatalf("refusal identity/reason = %d/%q", value, reason)
			}
			refusals++
		},
	})
	checklistShow(t, &selector, &menu)
	checklistActivate(t, &menu, controls.CheckOn+"value")
	if writes != 0 || refusals != 1 || menu.Items()[0].Label != controls.CheckOn+"value" {
		t.Fatal("refusal changed controlled state or persistence")
	}
	action := menu.Items()[1].Action
	values = []int{1, 0}
	action()
	if !slices.Equal(selected, []int{0, 1}) || writes != 1 || len(selector.Draft()) != 0 {
		t.Fatalf("reordered values rebound by index or created live draft: %v", selected)
	}
	values = []int{0}
	action()
	if writes != 1 {
		t.Fatal("removed identity still toggled")
	}
}

func TestChecklistRebindAndReopenRetireCapturedActions(t *testing.T) {
	var selector ChecklistSelector[int]
	var menu controls.ContextMenu
	writes := 0
	config := ChecklistConfig[int]{
		Values: func() []int { return []int{0} },
		Label:  func(int) string { return "value" },
		Toggle: func(int) ToggleResult { writes++; return ToggleResult{Accepted: true} },
		Extra: func() []controls.MenuItem {
			return []controls.MenuItem{{Label: "Extra", Action: func() { writes++ }}}
		},
	}
	selector.SetConfig(config)
	checklistShow(t, &selector, &menu)
	toggle, extra := menu.Items()[0].Action, menu.Items()[1].Action
	selector.SetConfig(config)
	toggle()
	extra()
	checklistShow(t, &selector, &menu)
	toggle, extra = menu.Items()[0].Action, menu.Items()[1].Action
	checklistShow(t, &selector, &menu)
	toggle()
	extra()
	if writes != 0 {
		t.Fatal("retired showing mutated the replacement")
	}
	checklistActivate(t, &menu, controls.CheckOff+"value")
	if writes != 1 {
		t.Fatal("first current action was rejected")
	}
}

func TestChecklistRejectsDuplicateValuesBeforeReplacingMenu(t *testing.T) {
	var selector ChecklistSelector[int]
	var menu controls.ContextMenu
	menu.Show(0, 0, []controls.MenuItem{{Label: "original"}})
	selector.SetConfig(ChecklistConfig[int]{
		Values: func() []int { return []int{0, 0} },
		Label:  func(int) string { return "value" },
	})
	if err := selector.Show(&menu, 0, 0); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("duplicate identity error = %v", err)
	}
	if len(menu.Items()) != 1 || menu.Items()[0].Label != "original" {
		t.Fatal("invalid source replaced the existing menu")
	}
}

func TestChecklistGroupsAndEmptySourceRetainMissingDraft(t *testing.T) {
	type ref struct{ group, number int }
	values := []ref{{0, 0}, {0, 1}, {1, 0}}
	seed := []ref{{2, 9}}
	var committed []ref
	var selector ChecklistSelector[ref]
	var menu controls.ContextMenu
	selector.SetConfig(ChecklistConfig[ref]{
		Values: func() []ref { return values },
		Label:  func(ref) string { return "file" },
		Group: func(value ref) string {
			if value.group == 0 {
				return "first"
			}
			return "second"
		},
		Mode:        ChecklistStaged,
		Seed:        func() []ref { return seed },
		Commit:      func(draft []ref) { committed = draft },
		CommitLabel: func([]ref) string { return "Read" },
		Empty:       func() []controls.MenuItem { return []controls.MenuItem{{Label: "Refresh"}} },
	})
	checklistShow(t, &selector, &menu)
	if len(menu.Items()) != 5 || !menu.Items()[2].Divider {
		t.Fatal("group boundary and commit did not share the real menu")
	}
	values = nil
	checklistActivate(t, &menu, controls.CheckOff+"file")
	if len(menu.Items()) != 1 || menu.Items()[0].Label != "Read" {
		t.Fatal("an empty offered set hid the retained missing draft")
	}
	checklistActivate(t, &menu, "Read")
	if !slices.Equal(committed, seed) {
		t.Fatalf("commit repaired/dropped missing identities: %v", committed)
	}
	seed = nil
	checklistShow(t, &selector, &menu)
	if len(menu.Items()) != 1 || menu.Items()[0].Label != "Refresh" {
		t.Fatal("empty accepted/offered state did not use the fallback")
	}
}
