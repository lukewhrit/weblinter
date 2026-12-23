// Package config turns the "extends" and "rules" sections of weblinter.json
// into resolved per-rule settings.
package config

import (
	"fmt"
	"maps"
	"sort"

	"github.com/lukewhrit/weblinter/internal/lint"
)

// PresetRecommended enables every implemented rule at its DefaultSeverity.
const PresetRecommended = "recommended"

// Resolve builds the rule configuration from the raw "extends" value (a
// string, a list of strings, or nil) and the raw "rules" map. Presets are
// applied first, in order; explicit "rules" entries override them.
func Resolve(extends any, rules map[string]any) (map[string]lint.RuleConfig, error) {
	presets, err := stringList(extends)
	if err != nil {
		return nil, fmt.Errorf("extends: %w", err)
	}

	out := map[string]lint.RuleConfig{}
	for _, p := range presets {
		switch p {
		case PresetRecommended:
			for _, r := range lint.All() {
				m := r.Meta()
				if m.Implemented && m.DefaultSeverity != lint.SeverityOff {
					out[m.ID] = lint.RuleConfig{Severity: m.DefaultSeverity}
				}
			}
		default:
			return nil, fmt.Errorf("extends: unknown preset %q (available: %s)", p, PresetRecommended)
		}
	}

	parsed, err := ParseRules(rules)
	if err != nil {
		return nil, err
	}
	maps.Copy(out, parsed)
	return out, nil
}

// ParseRules converts the raw "rules" map. Each value is either a severity
// ("warn", or 0/1/2) or, ESLint-style, an array of severity plus an options
// object: ["error", {"maxBytes": 500000}].
func ParseRules(raw map[string]any) (map[string]lint.RuleConfig, error) {
	out := make(map[string]lint.RuleConfig, len(raw))
	ids := make([]string, 0, len(raw))
	for id := range raw {
		ids = append(ids, id)
	}
	sort.Strings(ids) // report the first bad rule deterministically
	for _, id := range ids {
		rc, err := parseRule(raw[id])
		if err != nil {
			return nil, fmt.Errorf("rule %q: %w", id, err)
		}
		out[id] = rc
	}
	return out, nil
}

func parseRule(v any) (lint.RuleConfig, error) {
	switch val := v.(type) {
	case string:
		sev, err := lint.ParseSeverity(val)
		return lint.RuleConfig{Severity: sev}, err
	case float64: // JSON numbers decode as float64
		sev, err := lint.ParseSeverity(fmt.Sprint(int(val)))
		return lint.RuleConfig{Severity: sev}, err
	case int:
		sev, err := lint.ParseSeverity(fmt.Sprint(val))
		return lint.RuleConfig{Severity: sev}, err
	case []any:
		if len(val) == 0 {
			return lint.RuleConfig{}, fmt.Errorf("empty array")
		}
		rc, err := parseRule(val[0])
		if err != nil {
			return rc, err
		}
		if len(val) > 2 {
			return rc, fmt.Errorf("want [severity, options], got %d elements", len(val))
		}
		if len(val) == 2 {
			opts, ok := val[1].(map[string]any)
			if !ok {
				return rc, fmt.Errorf("options must be an object")
			}
			rc.Options = opts
		}
		return rc, nil
	}
	return lint.RuleConfig{}, fmt.Errorf("unsupported value %v (want a severity or [severity, options])", v)
}

func stringList(v any) ([]string, error) {
	switch val := v.(type) {
	case nil:
		return nil, nil
	case string:
		if val == "" {
			return nil, nil
		}
		return []string{val}, nil
	case []string:
		return val, nil
	case []any:
		out := make([]string, 0, len(val))
		for _, item := range val {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("want a string or list of strings, got item %v", item)
			}
			out = append(out, s)
		}
		return out, nil
	}
	return nil, fmt.Errorf("want a string or list of strings, got %v", v)
}
