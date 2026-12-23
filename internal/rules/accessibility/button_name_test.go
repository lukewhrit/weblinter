package accessibility

import "testing"

func TestButtonName(t *testing.T) {
	runCases(t, buttonName{}, []string{
		`<button>Save</button>`,
		`<button aria-label="Close"><svg></svg></button>`,
		`<button><img src="x.png" alt="Close"></button>`,
		`<span id="t">Menu</span><button aria-labelledby="t"></button>`,
		`<button title="Close"></button>`,
		`<div role="button" tabindex="0">Open</div>`,
		`<input type="button" value="Go"> <input type="submit"> <input type="reset">`,
		`<input type="button" aria-label="Go">`,
		`<button hidden></button> <div aria-hidden="true"><button></button></div>`,
		`<input type="text">`,
	}, []diagCase{
		{`<button></button>`, 1},
		{`<button><svg><path d=""/></svg></button>`, 1},
		{`<button><span aria-hidden="true">×</span></button>`, 1},
		{`<div role="button"></div>`, 1},
		{`<input type="button"> <input type="button" value="  ">`, 2},
	})
}
