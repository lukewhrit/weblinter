package config_test

import (
	"testing"

	"github.com/lukewhrit/weblinter/internal/config"
	"github.com/lukewhrit/weblinter/internal/lint"
	_ "github.com/lukewhrit/weblinter/internal/rules"
)

func TestParseRules(t *testing.T) {
	got, err := config.ParseRules(map[string]any{
		"a/off":     "off",
		"a/num":     2.0,
		"a/array":   []any{"warn"},
		"a/options": []any{"error", map[string]any{"maxBytes": 10.0}},
	})
	if err != nil {
		t.Fatal(err)
	}
	checks := map[string]lint.Severity{
		"a/off": lint.SeverityOff, "a/num": lint.SeverityError,
		"a/array": lint.SeverityWarn, "a/options": lint.SeverityError,
	}
	for id, want := range checks {
		if got[id].Severity != want {
			t.Errorf("%s: severity %v, want %v", id, got[id].Severity, want)
		}
	}
	if got["a/options"].Options["maxBytes"] != 10.0 {
		t.Errorf("options not parsed: %+v", got["a/options"])
	}
}

func TestParseRulesInvalid(t *testing.T) {
	for _, v := range []any{"loud", []any{}, []any{"warn", "x"}, []any{"warn", map[string]any{}, 1.0}, true} {
		if _, err := config.ParseRules(map[string]any{"a/b": v}); err == nil {
			t.Errorf("want error for %#v", v)
		}
	}
}

func TestResolveRecommended(t *testing.T) {
	got, err := config.Resolve("recommended", map[string]any{
		"performance/page-weight": "error", // override the preset
		"seo/document-title":      "warn",  // enable a rule explicitly
	})
	if err != nil {
		t.Fatal(err)
	}
	if got["performance/page-weight"].Severity != lint.SeverityError {
		t.Errorf("explicit rule should override preset: %+v", got["performance/page-weight"])
	}
	if got["seo/document-title"].Severity != lint.SeverityWarn {
		t.Errorf("explicit rule missing: %+v", got)
	}
	// Only implemented rules come from the preset.
	for id := range got {
		r, ok := lint.Lookup(id)
		if !ok {
			t.Fatalf("unknown rule %s", id)
		}
		if !r.Meta().Implemented && id != "seo/document-title" {
			t.Errorf("preset enabled unimplemented rule %s", id)
		}
	}
}

func TestResolveUnknownPreset(t *testing.T) {
	if _, err := config.Resolve([]any{"recommended", "strict"}, nil); err == nil {
		t.Fatal("want error for unknown preset")
	}
}
