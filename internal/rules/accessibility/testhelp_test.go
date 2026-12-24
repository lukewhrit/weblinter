package accessibility

import (
	"testing"

	"github.com/lukewhrit/weblinter/internal/lint"
	"github.com/lukewhrit/weblinter/internal/lint/linttest"
)

// diagCase is a page and the number of diagnostics it must produce.
type diagCase struct {
	html string
	want int
}

// runCases runs rule on each page: valid pages must be clean, invalid ones
// must produce exactly want diagnostics.
func runCases(t *testing.T, rule lint.Rule, valid []string, invalid []diagCase) {
	t.Helper()
	for i, h := range valid {
		if got := linttest.Run(t, rule, linttest.Page(h), nil); len(got) != 0 {
			t.Errorf("valid[%d] %s: got %+v", i, h, got)
		}
	}
	for i, tc := range invalid {
		if got := linttest.Run(t, rule, linttest.Page(tc.html), nil); len(got) != tc.want {
			t.Errorf("invalid[%d] %s: want %d diagnostics, got %+v", i, tc.html, tc.want, got)
		}
	}
}
