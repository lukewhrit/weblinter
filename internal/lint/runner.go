package lint

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"sort"
	"sync"

	"github.com/lukewhrit/weblinter/internal/site"
)

// RuleConfig is the resolved configuration for one rule.
type RuleConfig struct {
	Severity Severity
	Options  map[string]any
}

// Enabled pairs a rule with its configuration.
type Enabled struct {
	Rule   Rule
	Config RuleConfig
}

// Result is the outcome of linting a site.
type Result struct {
	Root        string       `json:"root"`
	PageCount   int          `json:"pageCount"`
	Diagnostics []Diagnostic `json:"diagnostics"`
	// RuleErrors holds rules that failed to run (as opposed to finding
	// problems), keyed by rule ID; only the first error per rule is kept.
	RuleErrors map[string]error `json:"-"`
	// NotImplemented lists enabled rules that are still templates, sorted.
	NotImplemented []string `json:"notImplemented,omitempty"`
}

// ErrorCount returns the number of error-severity diagnostics.
func (r Result) ErrorCount() int { return r.count(SeverityError) }

// WarningCount returns the number of warn-severity diagnostics.
func (r Result) WarningCount() int { return r.count(SeverityWarn) }

func (r Result) count(s Severity) int {
	n := 0
	for _, d := range r.Diagnostics {
		if d.Severity == s {
			n++
		}
	}
	return n
}

// Run resolves the rule IDs in cfg against the registry and runs the
// enabled ones. An unknown rule ID is an error and nothing runs.
func Run(ctx context.Context, s *site.Site, cfg map[string]RuleConfig) (Result, error) {
	var enabled []Enabled
	for id, rc := range cfg {
		if rc.Severity == SeverityOff {
			continue
		}
		rule, ok := Lookup(id)
		if !ok {
			return Result{}, fmt.Errorf("unknown rule %q (run `weblinter rules` to list them)", id)
		}
		enabled = append(enabled, Enabled{rule, rc})
	}
	return RunRules(ctx, s, enabled)
}

// RunRules runs the given rules against s: page rules once per page, site
// rules once. Work is spread over GOMAXPROCS goroutines.
func RunRules(ctx context.Context, s *site.Site, enabled []Enabled) (Result, error) {
	res := Result{Root: s.Root, PageCount: len(s.Pages), RuleErrors: map[string]error{}}

	var (
		mu             sync.Mutex
		notImplemented = map[string]bool{}
	)
	report := func(d Diagnostic) {
		mu.Lock()
		res.Diagnostics = append(res.Diagnostics, d)
		mu.Unlock()
	}
	fail := func(id string, err error) {
		mu.Lock()
		defer mu.Unlock()
		if errors.Is(err, ErrNotImplemented) {
			notImplemented[id] = true
			return
		}
		if _, seen := res.RuleErrors[id]; !seen {
			res.RuleErrors[id] = err
		}
	}
	newEnv := func(e Enabled) env {
		return env{
			Options:  e.Config.Options,
			ruleID:   e.Rule.Meta().ID,
			severity: e.Config.Severity,
			report:   report,
		}
	}

	var pageRules []Enabled
	var tasks []func()
	for _, e := range enabled {
		switch r := e.Rule.(type) {
		case PageRule:
			pageRules = append(pageRules, e)
		case SiteRule:
			tasks = append(tasks, func() {
				rc := &SiteContext{env: newEnv(e), Site: s}
				if err := r.CheckSite(ctx, rc); err != nil {
					fail(rc.ruleID, err)
				}
			})
		default:
			return res, fmt.Errorf("rule %q is neither a PageRule nor a SiteRule", e.Rule.Meta().ID)
		}
	}
	// One task per page; that page's rules run sequentially within it.
	if len(pageRules) > 0 {
		for _, pg := range s.Pages {
			tasks = append(tasks, func() {
				for _, e := range pageRules {
					if ctx.Err() != nil {
						return
					}
					rc := &PageContext{env: newEnv(e), Site: s, Page: pg}
					if err := e.Rule.(PageRule).Check(ctx, rc); err != nil {
						fail(rc.ruleID, err)
					}
				}
			})
		}
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.GOMAXPROCS(0))
	for _, task := range tasks {
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			task()
		}()
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return res, err
	}

	for id := range notImplemented {
		res.NotImplemented = append(res.NotImplemented, id)
	}
	sort.Strings(res.NotImplemented)

	// Deterministic output regardless of goroutine scheduling.
	slices.SortStableFunc(res.Diagnostics, func(a, b Diagnostic) int {
		return cmp.Or(
			cmp.Compare(a.File, b.File),
			cmp.Compare(a.Line, b.Line),
			cmp.Compare(a.RuleID, b.RuleID),
			cmp.Compare(a.Location, b.Location),
			cmp.Compare(a.Message, b.Message),
		)
	})
	return res, nil
}
