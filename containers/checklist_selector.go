package containers

import (
	"errors"
	"slices"

	"github.com/radix29/tuikit/controls"
)

// ChecklistMode selects host-controlled toggles or an explicit draft/commit.
type ChecklistMode uint8

const (
	ChecklistLive ChecklistMode = iota
	ChecklistStaged
)

// ToggleResult leaves acceptance and refusal policy with the controlled host.
type ToggleResult struct {
	Accepted bool
	Reason   string
}

// ChecklistConfig binds values to the existing checklist menu. Callbacks run on
// the UI goroutine; Values, Label, Group, Checked and the commit presentation
// callbacks only read state. Values is reread on refresh and before a toggle.
type ChecklistConfig[T comparable] struct {
	Values func() []T
	Label  func(T) string
	// Group inserts a divider when adjacent values have different groups.
	Group func(T) string
	Mode  ChecklistMode

	Checked  func(T) bool
	Toggle   func(T) ToggleResult
	OnRefuse func(T, string)

	Seed          func() []T
	Commit        func([]T)
	CommitLabel   func([]T) string
	CommitEnabled func([]T) bool
	CommitReason  func([]T) string

	// Extra supplies ordinary menu actions, including explicit KeepOpen bulk
	// actions using SetDraft/ClearDraft. Empty replaces the whole menu when no
	// values are offered and no staged draft remains. Neither callback seeds or
	// commits a draft.
	Extra func() []controls.MenuItem
	Empty func() []controls.MenuItem
}

// ChecklistSelector composes CheckItems and ContextMenu, not another renderer
// or input router. Live mode has no selected state; Staged owns an ordered,
// unique draft, retaining seeded values no longer offered by Values. Dismissing
// a menu does not commit; showing it again reseeds from accepted host state.
// The host supplies the existing menu and its already-resolved anchor.
type ChecklistSelector[T comparable] struct {
	config ChecklistConfig[T]
	draft  []T
	epoch  uint64
}

// SetConfig replaces the binding silently and retires its captured actions.
// Use it when the source/context changes, not on Draw or each refresh.
func (c *ChecklistSelector[T]) SetConfig(config ChecklistConfig[T]) {
	c.epoch++
	c.config = config
	c.draft = nil
}

// Draft returns a copy of the staged request, including unlisted values.
func (c *ChecklistSelector[T]) Draft() []T { return slices.Clone(c.draft) }

// SetDraft silently replaces a staged request, preserving first-occurrence
// order. Values absent from the offered set are deliberately retained.
func (c *ChecklistSelector[T]) SetDraft(values []T) {
	if c.config.Mode != ChecklistStaged {
		return
	}
	c.draft = nil
	for _, value := range values {
		if !slices.Contains(c.draft, value) {
			c.draft = append(c.draft, value)
		}
	}
}

// ClearDraft silently clears the entire staged request, including missing refs.
func (c *ChecklistSelector[T]) ClearDraft() { c.SetDraft(nil) }

// Show validates the offered identities before replacing menu, seeds once and
// installs keep-open refresh after Show. Duplicate identities or missing labels
// are errors; repeated labels and zero-valued identities are valid.
func (c *ChecklistSelector[T]) Show(menu *controls.ContextMenu, x, y int) error {
	values, err := c.values()
	if err != nil {
		return err
	}
	if c.config.Mode != ChecklistLive && c.config.Mode != ChecklistStaged {
		return errors.New("checklist: invalid mode")
	}
	c.epoch++
	epoch := c.epoch
	c.draft = nil
	if c.config.Mode == ChecklistStaged && c.config.Seed != nil {
		c.SetDraft(c.config.Seed())
	}
	menu.Show(x, y, c.items(values, epoch))
	menu.SetRefresh(func() []controls.MenuItem {
		if c.epoch != epoch {
			menu.Hide()
			return nil
		}
		values, err := c.values()
		if err != nil {
			menu.Hide()
			return nil
		}
		return c.items(values, epoch)
	})
	return nil
}

func (c *ChecklistSelector[T]) values() ([]T, error) {
	var values []T
	if c.config.Values != nil {
		values = c.config.Values()
	}
	if len(values) > 0 && c.config.Label == nil {
		return nil, errors.New("checklist: missing label")
	}
	seen := make(map[T]struct{}, len(values))
	for _, value := range values {
		if _, exists := seen[value]; exists {
			return nil, errors.New("checklist: duplicate value")
		}
		seen[value] = struct{}{}
	}
	return values, nil
}

func (c *ChecklistSelector[T]) toggle(value T, epoch uint64) {
	if c.epoch != epoch {
		return
	}
	values, err := c.values()
	if err != nil || !slices.Contains(values, value) {
		return
	}
	if c.config.Mode == ChecklistStaged {
		if i := slices.Index(c.draft, value); i >= 0 {
			c.draft = slices.Delete(c.draft, i, i+1)
		} else {
			c.draft = append(c.draft, value)
		}
		return
	}
	config := c.config
	if config.Toggle != nil {
		result := config.Toggle(value)
		if !result.Accepted && c.epoch == epoch && config.OnRefuse != nil {
			config.OnRefuse(value, result.Reason)
		}
	}
}

func (c *ChecklistSelector[T]) items(values []T, epoch uint64) []controls.MenuItem {
	config := c.config
	if len(values) == 0 && len(c.draft) == 0 && config.Empty != nil {
		return c.guard(config.Empty(), epoch)
	}
	checked := func(value T) bool {
		if config.Mode == ChecklistStaged {
			return slices.Contains(c.draft, value)
		}
		return config.Checked != nil && config.Checked(value)
	}
	toggle := func(value T) { c.toggle(value, epoch) }
	var items []controls.MenuItem
	for first := 0; first < len(values); {
		last := len(values)
		if config.Group != nil {
			group := config.Group(values[first])
			for last = first + 1; last < len(values) && config.Group(values[last]) == group; last++ {
			}
		}
		if first > 0 {
			items = append(items, controls.MenuItem{Divider: true})
		}
		items = append(items, controls.CheckItems(values[first:last], checked, config.Label, toggle)...)
		first = last
	}
	if config.Extra != nil {
		items = append(items, c.guard(config.Extra(), epoch)...)
	}
	if config.Mode == ChecklistStaged && config.Commit != nil {
		label := "Apply"
		if config.CommitLabel != nil {
			label = config.CommitLabel(c.Draft())
		}
		note := ""
		if config.CommitReason != nil {
			note = config.CommitReason(c.Draft())
		}
		enabled := func() bool {
			return c.epoch == epoch && (config.CommitEnabled == nil || config.CommitEnabled(c.Draft()))
		}
		items = append(items, controls.MenuItem{
			Label: label, Note: note, Enabled: enabled,
			Action: func() {
				if enabled() {
					draft := c.Draft()
					c.epoch++ // Retire this showing before calling the host.
					config.Commit(draft)
				}
			},
		})
	}
	return items
}

// Extra actions share the showing's lifetime, including their submenus.
func (c *ChecklistSelector[T]) guard(items []controls.MenuItem, epoch uint64) []controls.MenuItem {
	items = slices.Clone(items)
	for i := range items {
		action, enabled := items[i].Action, items[i].Enabled
		items[i].Enabled = func() bool { return c.epoch == epoch && (enabled == nil || enabled()) }
		if action != nil {
			items[i].Action = func() {
				if c.epoch == epoch && (enabled == nil || enabled()) {
					action()
				}
			}
		}
		items[i].Sub = c.guard(items[i].Sub, epoch)
	}
	return items
}
