// Package lint defines the core linter types: rules, diagnostics, the rule
// registry and the runner that executes enabled rules against a built site.
package lint

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/lukewhrit/weblinter/internal/site"
)

// ErrNotImplemented is returned by rule templates that have not been written
// yet. The runner reports such rules as skipped; they never fail a run.
var ErrNotImplemented = errors.New("not implemented")

// Category groups rules; it is also the prefix of a rule ID ("performance/page-weight").
type Category string

const (
	CategoryPerformance   Category = "performance"
	CategoryAccessibility Category = "accessibility"
	CategorySEO           Category = "seo"
	CategoryBestPractices Category = "best-practices"
	CategoryQuality       Category = "quality"
)

// Categories lists every category in display order.
var Categories = []Category{
	CategoryPerformance, CategoryAccessibility, CategorySEO, CategoryBestPractices, CategoryQuality,
}

// Requirement is what a rule needs in order to run.
type Requirement string

const (
	// RequiresStatic rules inspect build output on disk only.
	RequiresStatic Requirement = "static"
	// RequiresBrowser rules need a page loaded in a headless browser.
	// Reserved for the runtime milestone; no such rules exist yet.
	RequiresBrowser Requirement = "browser"
)

// Meta describes a rule.
type Meta struct {
	// ID is the fully qualified rule name, e.g. "performance/page-weight".
	ID          string
	Category    Category
	Description string
	// DocsURL links to the rule's documentation page; use DocsURL(id).
	DocsURL string
	// DefaultSeverity is the severity under `"extends": "recommended"`.
	// SeverityOff keeps the rule out of the preset.
	DefaultSeverity Severity
	Requires        Requirement
	// Implemented is false for rule templates. Unimplemented rules are left
	// out of presets and shown as "todo" by `weblinter rules`.
	Implemented bool
}

// DocsURL returns the documentation URL for a rule ID.
func DocsURL(id string) string {
	return "https://github.com/lukewhrit/weblinter/blob/main/docs/rules/" + id + ".md"
}

// Rule is the common interface of all rules. Every rule also implements
// exactly one of PageRule or SiteRule.
type Rule interface {
	Meta() Meta
}

// PageRule checks one HTML page at a time. Check is called once per page,
// possibly concurrently, and must not mutate the site or page.
type PageRule interface {
	Rule
	Check(ctx context.Context, rc *PageContext) error
}

// SiteRule checks the site as a whole (robots.txt, cross-page duplicates,
// CSS shared by many pages). CheckSite is called once per run.
type SiteRule interface {
	Rule
	CheckSite(ctx context.Context, rc *SiteContext) error
}

// env is shared by PageContext and SiteContext.
type env struct {
	// Options are the rule's options from the config. Prefer the Option*
	// helpers: they ignore key case (the config loader lowercases keys).
	Options map[string]any

	ruleID   string
	severity Severity
	report   func(Diagnostic)
}

func (e *env) emit(d Diagnostic) {
	d.RuleID = e.ruleID
	d.Severity = e.severity
	e.report(d)
}

// Option returns a raw option value, matching the key case-insensitively.
func (e *env) Option(key string) (any, bool) {
	for k, v := range e.Options {
		if strings.EqualFold(k, key) {
			return v, true
		}
	}
	return nil, false
}

// OptionNumber returns a numeric option, or def if unset.
func (e *env) OptionNumber(key string, def float64) (float64, error) {
	v, ok := e.Option(key)
	if !ok {
		return def, nil
	}
	f, ok := v.(float64) // JSON numbers decode as float64
	if !ok {
		return def, fmt.Errorf("option %s must be a number, got %v", key, v)
	}
	return f, nil
}

// OptionBool returns a boolean option, or def if unset.
func (e *env) OptionBool(key string, def bool) (bool, error) {
	v, ok := e.Option(key)
	if !ok {
		return def, nil
	}
	b, ok := v.(bool)
	if !ok {
		return def, fmt.Errorf("option %s must be true or false, got %v", key, v)
	}
	return b, nil
}

// OptionString returns a string option, or def if unset.
func (e *env) OptionString(key, def string) (string, error) {
	v, ok := e.Option(key)
	if !ok {
		return def, nil
	}
	s, ok := v.(string)
	if !ok {
		return def, fmt.Errorf("option %s must be a string, got %v", key, v)
	}
	return s, nil
}

// OptionStrings returns a list-of-strings option, or nil if unset.
func (e *env) OptionStrings(key string) ([]string, error) {
	v, ok := e.Option(key)
	if !ok {
		return nil, nil
	}
	list, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("option %s must be a list of strings, got %v", key, v)
	}
	out := make([]string, 0, len(list))
	for _, item := range list {
		s, ok := item.(string)
		if !ok {
			return nil, fmt.Errorf("option %s must be a list of strings, got item %v", key, item)
		}
		out = append(out, s)
	}
	return out, nil
}

// PageContext is handed to a PageRule for each page.
type PageContext struct {
	env
	Site *site.Site
	Page *site.Page
}

// Report records a problem on the current page. File defaults to the page's path.
func (c *PageContext) Report(d Diagnostic) {
	if d.File == "" {
		d.File = c.Page.Path
	}
	c.emit(d)
}

// SiteContext is handed to a SiteRule once per run.
type SiteContext struct {
	env
	Site *site.Site
}

// Report records a problem. Set File to the page or asset the problem is in;
// leave it empty for site-level problems (e.g. a missing robots.txt).
func (c *SiteContext) Report(d Diagnostic) {
	c.emit(d)
}

// Diagnostic is a single problem found by a rule.
type Diagnostic struct {
	RuleID   string   `json:"ruleId"`
	Severity Severity `json:"severity"`
	// File is relative to the site root; empty for site-level problems.
	File string `json:"file,omitempty"`
	// Line is 1-based; 0 means unknown.
	Line    int    `json:"line,omitempty"`
	Message string `json:"message"`
	// Location is optional: an asset path, CSS selector or similar hint.
	Location string `json:"location,omitempty"`
}
