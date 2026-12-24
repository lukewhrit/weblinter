package accessibility

import "testing"

func TestLinkName(t *testing.T) {
	runCases(t, linkName{}, []string{
		`<a href="/">Home</a>`,
		`<a href="/"><span>Home</span></a>`,
		`<a href="/"><img src="logo.png" alt="Home"></a>`,
		`<a href="/" aria-label="Home"><svg></svg></a>`,
		`<a href="/"><svg><title>Home</title><path d=""/></svg></a>`,
		`<span id="l">Home</span><a href="/" aria-labelledby="l"></a>`,
		`<a href="/" title="Home"><i class="icon"></i></a>`,
		`<a href="/" aria-hidden="true" tabindex="-1"><img src="x.png" alt=""></a>`,
		`<a name="anchor"></a>`,
		`<a href="/"><span aria-label="Home" class="icon"></span></a>`,
	}, []diagCase{
		{`<a href="/"></a>`, 1},
		{`<a href="/">   </a>`, 1},
		{`<a href="/"><img src="logo.png"></a>`, 1},
		{`<a href="/"><img src="logo.png" alt=""></a>`, 1},
		{`<a href="/"><span aria-hidden="true">→</span></a>`, 1},
		{`<a href="/"><svg><path d=""/></svg></a><a href="/x"><i class="fa"></i></a>`, 2},
	})
}
