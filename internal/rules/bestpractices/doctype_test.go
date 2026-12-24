package bestpractices

import (
	"testing"

	"github.com/lukewhrit/weblinter/internal/lint/linttest"
)

func TestDoctype(t *testing.T) {
	valid := []string{
		`<!DOCTYPE html><html></html>`,
		`<!doctype html><title>x</title>`,
		`<!-- built by a generator --><!DOCTYPE html><title>x</title>`,
		`<!DOCTYPE html SYSTEM "about:legacy-compat"><title>x</title>`,
	}
	invalid := []string{
		`<html><title>no doctype</title></html>`,
		`<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd"><title>x</title>`,
		`<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd"><title>x</title>`,
		`<!DOCTYPE svg><title>x</title>`,
	}

	for _, html := range valid {
		if got := linttest.Run(t, doctype{}, linttest.Page(html), nil); len(got) != 0 {
			t.Errorf("valid: %q\ngot %d diagnostics: %+v", html, len(got), got)
		}
	}
	for _, html := range invalid {
		if got := linttest.Run(t, doctype{}, linttest.Page(html), nil); len(got) != 1 {
			t.Errorf("invalid: %q\nwant 1 diagnostic, got %d: %+v", html, len(got), got)
		}
	}
}
