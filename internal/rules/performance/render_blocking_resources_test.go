package performance

import (
	"testing"

	"github.com/lukewhrit/weblinter/internal/lint/linttest"
)

func TestRenderBlockingResources(t *testing.T) {
	t.Skip("performance/render-blocking-resources is not implemented yet; remove this line when it is")

	valid := []string{
		// HTML that must produce no diagnostics.
	}
	invalid := []struct {
		html string
		want int // expected number of diagnostics
	}{
		// HTML that must produce diagnostics.
	}

	for _, html := range valid {
		if got := linttest.Run(t, renderBlockingResources{}, linttest.Page(html), nil); len(got) != 0 {
			t.Errorf("valid: %q\ngot %d diagnostics: %+v", html, len(got), got)
		}
	}
	for _, tc := range invalid {
		if got := linttest.Run(t, renderBlockingResources{}, linttest.Page(tc.html), nil); len(got) != tc.want {
			t.Errorf("invalid: %q\nwant %d diagnostics, got %d: %+v", tc.html, tc.want, len(got), got)
		}
	}
}
