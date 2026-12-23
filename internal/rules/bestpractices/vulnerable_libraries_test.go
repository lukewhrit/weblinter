package bestpractices

import (
	"testing"
	"testing/fstest"

	"github.com/lukewhrit/weblinter/internal/lint/linttest"
)

func TestVulnerableLibraries(t *testing.T) {
	t.Skip("best-practices/vulnerable-libraries is not implemented yet; remove this line when it is")

	valid := []fstest.MapFS{
		// Sites that must produce no diagnostics.
	}
	invalid := []struct {
		site fstest.MapFS
		want int // expected number of diagnostics
	}{
		// Sites that must produce diagnostics.
	}

	for i, site := range valid {
		if got := linttest.Run(t, vulnerableLibraries{}, site, nil); len(got) != 0 {
			t.Errorf("valid[%d]: got %d diagnostics: %+v", i, len(got), got)
		}
	}
	for i, tc := range invalid {
		if got := linttest.Run(t, vulnerableLibraries{}, tc.site, nil); len(got) != tc.want {
			t.Errorf("invalid[%d]: want %d diagnostics, got %d: %+v", i, tc.want, len(got), got)
		}
	}
}
