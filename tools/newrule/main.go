// Command newrule scaffolds a new weblinter rule: the rule file, a skipped
// test, and a documentation page, and registers the category package.
//
//	go run ./tools/newrule [flags] <category>/<rule-name>
//
// Run it from the repository root. See CONTRIBUTING.md.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"text/template"
)

const module = "github.com/lukewhrit/weblinter"

var categories = map[string]string{
	"performance":    "CategoryPerformance",
	"accessibility":  "CategoryAccessibility",
	"seo":            "CategorySEO",
	"best-practices": "CategoryBestPractices",
	"quality":        "CategoryQuality",
}

var severities = map[string]string{
	"off":   "SeverityOff",
	"warn":  "SeverityWarn",
	"error": "SeverityError",
}

// initialisms are written in upper case in Go identifiers (unusedCSS, not unusedCss).
var initialisms = map[string]bool{
	"css": true, "html": true, "id": true, "js": true, "json": true,
	"http": true, "https": true, "url": true, "uri": true, "xml": true, "svg": true,
}

func title(word string) string {
	if initialisms[word] {
		return strings.ToUpper(word)
	}
	return strings.ToUpper(word[:1]) + word[1:]
}

// buildSuffixes are GOOS and GOARCH values. A file named *_<suffix>.go is
// silently excluded from other builds, so generated file names avoid them.
var buildSuffixes = map[string]bool{}

func init() {
	for _, s := range strings.Fields(`aix android darwin dragonfly freebsd hurd illumos ios js
		linux nacl netbsd openbsd plan9 solaris wasip1 windows zos
		386 amd64 amd64p32 arm arm64 arm64be armbe loong64 mips mipsle mips64 mips64le
		mips64p32 mips64p32le ppc ppc64 ppc64le riscv riscv64 s390 s390x sparc sparc64 wasm`) {
		buildSuffixes[s] = true
	}
}

var nameRE = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

type spec struct {
	ID, Category, Name   string
	Package, Type        string
	TypeExported         string
	CategoryConst        string
	Severity             string
	SeverityConst        string
	Site                 bool
	Description          string
	Check, Options       string
	Limits, Lighthouse   string
	RuleFile, TestFile   string
	DocFile, PackageFile string
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "newrule:", err)
		os.Exit(1)
	}
}

func run() error {
	var s spec
	flag.BoolVar(&s.Site, "site", false, "site rule (runs once per build) instead of a page rule")
	flag.StringVar(&s.Description, "description", "", "one-line description, no trailing period (required)")
	flag.StringVar(&s.Severity, "severity", "warn", "severity in the recommended preset: off, warn or error")
	flag.StringVar(&s.Check, "check", "", "what the rule should check, for the implementer")
	flag.StringVar(&s.Options, "options", "", "options the rule should accept")
	flag.StringVar(&s.Limits, "limits", "", "known limitations of checking this statically")
	flag.StringVar(&s.Lighthouse, "lighthouse", "", "ID of the equivalent Lighthouse audit, if any")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "usage: go run ./tools/newrule [flags] <category>/<rule-name>")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		return errors.New("expected exactly one rule ID")
	}
	if err := s.fill(flag.Arg(0)); err != nil {
		return err
	}
	if _, err := os.Stat("go.mod"); err != nil {
		return errors.New("run from the repository root (no go.mod here)")
	}
	for _, f := range []string{s.RuleFile, s.TestFile, s.DocFile} {
		if _, err := os.Stat(f); err == nil {
			return fmt.Errorf("%s already exists", f)
		}
	}

	if err := os.MkdirAll(filepath.Dir(s.RuleFile), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.DocFile), 0o755); err != nil {
		return err
	}
	if _, err := os.Stat(s.PackageFile); errors.Is(err, os.ErrNotExist) {
		if err := render(s.PackageFile, packageTmpl, s, true); err != nil {
			return err
		}
	}
	if err := render(s.RuleFile, ruleTmpl, s, true); err != nil {
		return err
	}
	if err := render(s.TestFile, testTmpl, s, true); err != nil {
		return err
	}
	if err := render(s.DocFile, docTmpl, s, false); err != nil {
		return err
	}
	if err := writeRegistry(); err != nil {
		return err
	}

	fmt.Printf("created %s\n        %s\n        %s\n", s.RuleFile, s.TestFile, s.DocFile)
	return nil
}

func (s *spec) fill(id string) error {
	cat, name, ok := strings.Cut(id, "/")
	if !ok {
		return fmt.Errorf("rule ID %q must look like <category>/<rule-name>", id)
	}
	if _, ok := categories[cat]; !ok {
		return fmt.Errorf("unknown category %q (add it to lint.Categories and this tool first)", cat)
	}
	if !nameRE.MatchString(name) {
		return fmt.Errorf("rule name %q must be lowercase kebab-case", name)
	}
	if _, ok := severities[s.Severity]; !ok {
		return fmt.Errorf("unknown severity %q", s.Severity)
	}
	if s.Description == "" {
		return errors.New("-description is required")
	}

	s.ID, s.Category, s.Name = id, cat, name
	s.Package = strings.ReplaceAll(cat, "-", "")
	s.CategoryConst = categories[cat]
	s.SeverityConst = severities[s.Severity]
	s.Description = strings.TrimSuffix(strings.TrimSpace(s.Description), ".")

	parts := strings.Split(name, "-")
	exported := make([]string, len(parts))
	for i, p := range parts {
		exported[i] = title(p)
		if i > 0 {
			parts[i] = exported[i]
		}
	}
	s.Type = strings.Join(parts, "")
	s.TypeExported = strings.Join(exported, "")

	file := strings.ReplaceAll(name, "-", "_")
	if i := strings.LastIndex(file, "_"); i >= 0 && buildSuffixes[file[i+1:]] {
		// e.g. unminified_js.go would only build for GOOS=js.
		file += "_rule"
	}
	dir := filepath.Join("internal", "rules", s.Package)
	s.RuleFile = filepath.Join(dir, file+".go")
	s.TestFile = filepath.Join(dir, file+"_test.go")
	s.PackageFile = filepath.Join(dir, "doc.go")
	s.DocFile = filepath.Join("docs", "rules", cat, name+".md")
	return nil
}

func render(path string, t *template.Template, s spec, gofmt bool) error {
	var buf bytes.Buffer
	if err := t.Execute(&buf, s); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	out := buf.Bytes()
	if gofmt {
		var err error
		if out, err = format.Source(out); err != nil {
			return fmt.Errorf("%s: generated code does not parse: %w", path, err)
		}
	}
	return os.WriteFile(path, out, 0o644)
}

// writeRegistry regenerates internal/rules/rules.go so that it imports
// every category package that exists.
func writeRegistry() error {
	entries, err := os.ReadDir(filepath.Join("internal", "rules"))
	if err != nil {
		return err
	}
	var pkgs []string
	for _, e := range entries {
		if e.IsDir() {
			pkgs = append(pkgs, e.Name())
		}
	}
	sort.Strings(pkgs)
	var buf bytes.Buffer
	if err := registryTmpl.Execute(&buf, map[string]any{"Module": module, "Packages": pkgs}); err != nil {
		return err
	}
	out, err := format.Source(buf.Bytes())
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join("internal", "rules", "rules.go"), out, 0o644)
}

// wrap formats text as a Go comment paragraph: the first line starts with
// prefix, continuation lines with "// ".
func wrap(prefix, text string) string {
	const width, cont = 78, "// "
	var lines []string
	line, empty := prefix, true
	for word := range strings.FieldsSeq(text) {
		if !empty && len(line)+1+len(word) > width {
			lines = append(lines, line)
			line, empty = cont, true
		}
		if empty {
			line += word
			empty = false
		} else {
			line += " " + word
		}
	}
	return strings.Join(append(lines, line), "\n")
}

var funcs = template.FuncMap{"wrap": wrap, "quote": func(s string) string { return fmt.Sprintf("%q", s) }}

var packageTmpl = template.Must(template.New("package").Funcs(funcs).Parse(
	`// Package {{.Package}} holds the {{.Category}}/* rules.
package {{.Package}}
`))

var ruleTmpl = template.Must(template.New("rule").Funcs(funcs).Parse(`package {{.Package}}

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register({{.Type}}{}) }

// {{.Type}} implements {{.ID}}: {{.Description}}.
{{- if .Check}}
//
{{wrap "// What to check: " .Check}}
{{- end}}
{{- if .Options}}
//
{{wrap "// Options: " .Options}}
{{- end}}
{{- if .Limits}}
//
{{wrap "// Known limitations: " .Limits}}
{{- end}}
//
// TODO: implement {{if .Site}}CheckSite{{else}}Check{{end}}, fill in the test cases and
// docs/rules/{{.ID}}.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type {{.Type}} struct{}

func ({{.Type}}) Meta() lint.Meta {
	return lint.Meta{
		ID:              "{{.ID}}",
		Category:        lint.{{.CategoryConst}},
		Description:     {{quote .Description}},
		DocsURL:         lint.DocsURL("{{.ID}}"),
		DefaultSeverity: lint.{{.SeverityConst}},
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}
{{if .Site}}
func ({{.Type}}) CheckSite(_ context.Context, _ *lint.SiteContext) error {
	// rc.Site.Pages holds every parsed page; read other files (CSS, robots.txt)
	// with fs.ReadFile(rc.Site.FS, path). Report with
	// rc.Report(lint.Diagnostic{File: path, Message: "..."}).
	return lint.ErrNotImplemented
}
{{else}}
func ({{.Type}}) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
{{end}}`))

var testTmpl = template.Must(template.New("test").Funcs(funcs).Parse(`package {{.Package}}

import (
	"testing"
{{- if .Site}}
	"testing/fstest"
{{- end}}

	"github.com/lukewhrit/weblinter/internal/lint/linttest"
)

func Test{{.TypeExported}}(t *testing.T) {
	t.Skip("{{.ID}} is not implemented yet; remove this line when it is")
{{if .Site}}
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
		if got := linttest.Run(t, {{.Type}}{}, site, nil); len(got) != 0 {
			t.Errorf("valid[%d]: got %d diagnostics: %+v", i, len(got), got)
		}
	}
	for i, tc := range invalid {
		if got := linttest.Run(t, {{.Type}}{}, tc.site, nil); len(got) != tc.want {
			t.Errorf("invalid[%d]: want %d diagnostics, got %d: %+v", i, tc.want, len(got), got)
		}
	}
{{else}}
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
		if got := linttest.Run(t, {{.Type}}{}, linttest.Page(html), nil); len(got) != 0 {
			t.Errorf("valid: %q\ngot %d diagnostics: %+v", html, len(got), got)
		}
	}
	for _, tc := range invalid {
		if got := linttest.Run(t, {{.Type}}{}, linttest.Page(tc.html), nil); len(got) != tc.want {
			t.Errorf("invalid: %q\nwant %d diagnostics, got %d: %+v", tc.html, tc.want, len(got), got)
		}
	}
{{end -}}
}
`))

var docTmpl = template.Must(template.New("doc").Funcs(funcs).Parse(`# {{.ID}}

> **Status:** not implemented yet. Remove this line when the rule ships.

{{.Description}}.

- **Category:** {{.Category}}
- **Recommended:** ` + "`{{.Severity}}`" + `
- **Scope:** {{if .Site}}site (runs once per build){{else}}page (runs on every HTML file){{end}}
{{- if .Lighthouse}}
- **Lighthouse audit:** ` + "`{{.Lighthouse}}`" + `
{{- end}}

## Rule details

<!-- TODO: explain, for users, what this rule flags and why it matters.
Implementation notes are in the doc comment in {{.RuleFile}}. -->

## Options

{{if .Options}}{{.Options}}{{else}}This rule has no options.{{end}}

` + "```json" + `
{
  "rules": {
    "{{.ID}}": "{{if eq .Severity "off"}}warn{{else}}{{.Severity}}{{end}}"
  }
}
` + "```" + `

## Examples

Incorrect:

` + "```html" + `
<!-- TODO -->
` + "```" + `

Correct:

` + "```html" + `
<!-- TODO -->
` + "```" + `
{{if .Limits}}
## Known limitations

{{.Limits}}
{{end}}
## When not to use it

<!-- TODO -->
`))

var registryTmpl = template.Must(template.New("registry").Parse(`// Code generated by tools/newrule; DO NOT EDIT.

// Package rules links every built-in rule package into the binary. Import it
// for side effects: each category package registers its rules in init().
package rules

import (
{{- range .Packages}}
	_ "{{$.Module}}/internal/rules/{{.}}"
{{- end}}
)
`))
