package dom

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
)

func parse(t *testing.T, s string) *html.Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestAccessibleName(t *testing.T) {
	tests := []struct{ html, want string }{
		{`<a href="/">  Home   page </a>`, "Home page"},
		{`<a href="/" aria-label="Start">Home</a>`, "Start"},
		{`<span id="a">One</span><span id="b" hidden>Two</span><a href="/" aria-labelledby="a b" aria-label="x">y</a>`, "One Two"},
		{`<a href="/"><img alt="Logo"> <span aria-hidden="true">→</span></a>`, "Logo"},
		{`<a href="/"><svg><title>GitHub</title></svg></a>`, "GitHub"},
		{`<a href="/" title="Tip"><i></i></a>`, "Tip"},
		{`<a href="/"><script>var x</script><style>a{}</style></a>`, ""},
	}
	for _, tc := range tests {
		doc := parse(t, tc.html)
		a := First(doc, "a")
		if got := AccessibleName(a, IndexIDs(doc)); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.html, got, tc.want)
		}
	}
}

func TestPageHelpers(t *testing.T) {
	doc := parse(t, `<title> A  title </title><meta name="ROBOTS" content="noindex,follow"><meta http-equiv="refresh" content="0;url=/x">
		<body><svg><title>icon</title></svg><template><title>inert</title></template></body>`)
	if title, n := Title(doc); title != "A title" || n != 1 {
		t.Errorf("Title = %q, %d", title, n)
	}
	if !IsNoindex(doc) || !IsRedirect(doc) {
		t.Error("want noindex and redirect")
	}
	if d := Describe(First(parse(t, `<input type="email" name="e" class="x">`), "input")); d != `<input type="email" name="e">` {
		t.Errorf("Describe = %s", d)
	}
}
