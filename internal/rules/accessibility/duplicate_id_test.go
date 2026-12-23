package accessibility

import (
	"strings"
	"testing"

	"github.com/lukewhrit/weblinter/internal/lint/linttest"
)

func TestDuplicateID(t *testing.T) {
	runCases(t, duplicateID{}, []string{
		`<div id="a"></div><div id="b"></div>`,
		`<div id="a"></div><template><div id="a"></div></template>`,
		`<div id=""></div><div id=""></div>`,
	}, []diagCase{
		{`<div id="a"></div><p id="a"></p>`, 1},
		{`<div id="a"></div><p id="a"></p><span id="a"></span>`, 1},
		{`<div id="a"></div><p id="a"></p><i id="b"></i><b id="b"></b>`, 2},
	})

	got := linttest.Run(t, duplicateID{}, linttest.Page(
		`<label for="e">Email</label><input id="e"><span id="e"></span>`), nil)
	if len(got) != 1 || !strings.Contains(got[0].Message, "2 elements") || !strings.Contains(got[0].Message, "label for") {
		t.Errorf("unexpected diagnostics %+v", got)
	}
}
