package performance

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/lukewhrit/weblinter/internal/lint/linttest"
)

func TestPageWeight(t *testing.T) {
	big := fstest.MapFS{
		// Same stylesheet twice: counted once.
		"index.html": {Data: []byte(`<link rel=stylesheet href=a.css><link rel=stylesheet href=a.css>`)},
		"a.css":      {Data: make([]byte, 500)},
	}
	// Lowercase key, as the config loader delivers it.
	opts := map[string]any{"maxbytes": 400.0}

	t.Run("under budget", func(t *testing.T) {
		if got := linttest.Run(t, pageWeight{}, linttest.Page(`<p>hi</p>`), opts); len(got) != 0 {
			t.Errorf("want no diagnostics, got %+v", got)
		}
	})

	t.Run("over budget", func(t *testing.T) {
		got := linttest.Run(t, pageWeight{}, big, opts)
		if len(got) != 1 {
			t.Fatalf("want 1 diagnostic, got %+v", got)
		}
		if got[0].File != "index.html" || !strings.Contains(got[0].Message, "1 local assets") {
			t.Errorf("unexpected diagnostic %+v", got[0])
		}
	})

	t.Run("default budget", func(t *testing.T) {
		if got := linttest.Run(t, pageWeight{}, big, nil); len(got) != 0 {
			t.Errorf("want no diagnostics under the 1 MiB default, got %+v", got)
		}
	})

	t.Run("invalid option", func(t *testing.T) {
		if err := linttest.RunErr(t, pageWeight{}, big, map[string]any{"maxBytes": "big"}); err == nil {
			t.Error("want an error for a non-numeric maxBytes")
		}
	})
}
