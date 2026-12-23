package performance

import (
	"strings"
	"testing"

	"github.com/lukewhrit/weblinter/internal/lint/linttest"
)

func TestImageDimensions(t *testing.T) {
	valid := []string{
		`<img src="a.png" width="400" height="300" alt="">`,
		`<img src="a.png" style="width: 400px; height: 300px" alt="">`,
		`<img src="a.png" width="400" style="height:300px" alt="">`,
		`<img src="a.png" style="width:100%; aspect-ratio: 4 / 3" alt="">`,
		`<img src="a.png" hidden> <div aria-hidden="true"><img src="b.png"></div>`,
		`<template><img src="a.png"></template>`,
	}
	invalid := []struct {
		html string
		msg  string
	}{
		{`<img src="a.png" alt="">`, "width and height"},
		{`<img src="a.png" width="400" alt="">`, "height"},
		{`<img src="a.png" height="300" alt="">`, "width"},
		{`<img src="a.png" style="max-width: 100%; height: auto" alt="">`, "width and height"},
		{`<img src="a.png" width="400" style="height: auto !important" alt="">`, "height"},
	}

	for _, html := range valid {
		if got := linttest.Run(t, imageDimensions{}, linttest.Page(html), nil); len(got) != 0 {
			t.Errorf("valid: %q\ngot %d diagnostics: %+v", html, len(got), got)
		}
	}
	for _, tc := range invalid {
		got := linttest.Run(t, imageDimensions{}, linttest.Page(tc.html), nil)
		if len(got) != 1 || !strings.Contains(got[0].Message, "explicit "+tc.msg+";") {
			t.Errorf("invalid: %q\nwant 1 diagnostic about %q, got %+v", tc.html, tc.msg, got)
		}
	}
}
