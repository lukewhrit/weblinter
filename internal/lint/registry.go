package lint

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
)

var (
	registryMu sync.RWMutex
	registry   = map[string]Rule{}
)

// Register adds a rule to the global registry. Rule packages call it from
// init(). It panics on an invalid rule, since that is a programming error.
func Register(r Rule) {
	if err := validate(r); err != nil {
		panic("lint: " + err.Error())
	}

	registryMu.Lock()
	defer registryMu.Unlock()

	id := r.Meta().ID
	if _, dup := registry[id]; dup {
		panic(fmt.Sprintf("lint: rule %q registered twice", id))
	}
	registry[id] = r
}

func validate(r Rule) error {
	m := r.Meta()
	_, isPage := r.(PageRule)
	_, isSite := r.(SiteRule)
	switch {
	case isPage == isSite:
		return fmt.Errorf("rule %q must implement exactly one of PageRule or SiteRule", m.ID)
	case !strings.HasPrefix(m.ID, string(m.Category)+"/"):
		return fmt.Errorf("rule %q: ID must start with its category %q", m.ID, m.Category)
	case !slices.Contains(Categories, m.Category):
		return fmt.Errorf("rule %q: unknown category %q", m.ID, m.Category)
	case m.Description == "":
		return fmt.Errorf("rule %q: missing description", m.ID)
	case m.Requires == "":
		return fmt.Errorf("rule %q: Requires must be set", m.ID)
	}
	return nil
}

// Lookup returns the rule with the given ID.
func Lookup(id string) (Rule, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	r, ok := registry[id]
	return r, ok
}

// All returns every registered rule, sorted by ID.
func All() []Rule {
	registryMu.RLock()
	defer registryMu.RUnlock()

	rules := make([]Rule, 0, len(registry))
	for _, r := range registry {
		rules = append(rules, r)
	}
	sort.Slice(rules, func(i, j int) bool { return rules[i].Meta().ID < rules[j].Meta().ID })
	return rules
}
